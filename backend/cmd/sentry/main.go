// Sentry development lab. Local single-device encrypted-snapshot service, not a production identity service.
package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type KDF struct {
	Name       string `json:"name"`
	Iterations int    `json:"iterations"`
	Salt       string `json:"salt"`
}
type Envelope struct {
	Version    int    `json:"version"`
	ID         string `json:"id"`
	Revision   int64  `json:"revision"`
	KDF        KDF    `json:"kdf"`
	IV         string `json:"iv"`
	Ciphertext string `json:"ciphertext"`
}
type Update struct {
	ExpectedRevision *int64   `json:"expectedRevision"`
	Envelope         Envelope `json:"envelope"`
}
type Record struct {
	TokenHash string   `json:"tokenHash"`
	Envelope  Envelope `json:"envelope"`
}
type Store struct {
	Dir string
	mu  sync.Mutex
}

var errConflict = errors.New("revision conflict")
var errDenied = errors.New("not found or unauthorized")

func exactB64(s string, min, max int) bool {
	if len(s) > 2*max+4 {
		return false
	}
	b, e := base64.RawURLEncoding.Strict().DecodeString(s)
	return e == nil && len(b) >= min && len(b) <= max && base64.RawURLEncoding.EncodeToString(b) == s
}
func validEnvelope(e Envelope) bool {
	return e.Version == 1 && e.Revision >= 1 && e.Revision <= 1e9 && exactB64(e.ID, 18, 18) && e.KDF.Name == "PBKDF2-SHA256" && e.KDF.Iterations == 600000 && exactB64(e.KDF.Salt, 16, 16) && exactB64(e.IV, 12, 12) && exactB64(e.Ciphertext, 16, 1500000)
}
func tokenHash(t string) string { h := sha256.Sum256([]byte(t)); return hex.EncodeToString(h[:]) }
func authorized(r Record, t string) bool {
	return subtle.ConstantTimeCompare([]byte(r.TokenHash), []byte(tokenHash(t))) == 1
}
func (s *Store) read(id string) (Record, error) {
	var r Record
	b, e := os.ReadFile(filepath.Join(s.Dir, id+".json"))
	if e != nil {
		return r, e
	}
	e = json.Unmarshal(b, &r)
	return r, e
}
func (s *Store) get(id, t string) (Envelope, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, e := s.read(id)
	if e != nil || !authorized(r, t) {
		return Envelope{}, errDenied
	}
	return r.Envelope, nil
}
func (s *Store) put(id, t string, u Update) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, e := s.read(id)
	if e == nil {
		if !authorized(old, t) {
			return errDenied
		}
		if old.Envelope.Revision != *u.ExpectedRevision || u.Envelope.Revision <= old.Envelope.Revision {
			return errConflict
		}
	} else if os.IsNotExist(e) {
		if *u.ExpectedRevision != 0 {
			return errConflict
		}
	} else {
		return e
	}
	b, e := json.Marshal(Record{tokenHash(t), u.Envelope})
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(s.Dir, ".vault-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, e = f.Write(b); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), filepath.Join(s.Dir, id+".json"))
}
func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
func problem(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}
func localHost(host string) bool {
	h, _, e := net.SplitHostPort(host)
	if e != nil {
		h = host
	}
	return h == "localhost" || h == "127.0.0.1" || h == "::1" || h == "[::1]"
}
func handler(s *Store, web http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]string{"status": "ok", "mode": "local"})
	})
	mux.HandleFunc("/api/v1/vaults/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !exactB64(id, 18, 18) {
			problem(w, 400, "invalid vault ID")
			return
		}
		auth := r.Header.Get("Authorization")
		t := strings.TrimPrefix(auth, "Bearer ")
		if !strings.HasPrefix(auth, "Bearer ") || !exactB64(t, 32, 32) {
			problem(w, 401, "access token required")
			return
		}
		switch r.Method {
		case http.MethodGet:
			v, e := s.get(id, t)
			if e != nil {
				problem(w, 404, "vault unavailable")
				return
			}
			respond(w, 200, v)
		case http.MethodPut:
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				problem(w, 415, "JSON required")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 2200000)
			d := json.NewDecoder(r.Body)
			d.DisallowUnknownFields()
			var u Update
			if e := d.Decode(&u); e != nil || u.ExpectedRevision == nil || *u.ExpectedRevision < 0 || u.Envelope.Revision <= *u.ExpectedRevision || !validEnvelope(u.Envelope) || u.Envelope.ID != id {
				problem(w, 400, "invalid encrypted envelope")
				return
			}
			if e := d.Decode(new(any)); e != io.EOF {
				problem(w, 400, "invalid request")
				return
			}
			e := s.put(id, t, u)
			switch {
			case errors.Is(e, errDenied):
				problem(w, 404, "vault unavailable")
			case errors.Is(e, errConflict):
				problem(w, 409, "revision conflict")
			case e != nil:
				problem(w, 500, "storage unavailable")
			default:
				respond(w, 200, map[string]int64{"revision": u.Envelope.Revision})
			}
		default:
			w.Header().Set("Allow", "GET, PUT")
			problem(w, 405, "method not allowed")
		}
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { problem(w, 404, "unknown route") })
	mux.Handle("/", web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		if !localHost(r.Host) {
			problem(w, 403, "local host required")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host && origin != "https://"+r.Host {
			problem(w, 403, "origin rejected")
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "local listen address")
	web := flag.String("web", "../apps/web", "web directory")
	data := flag.String("data", "./data", "encrypted storage directory")
	flag.Parse()
	if !localHost(*addr) && os.Getenv("SENTRY_CONTAINER_LAB") != "1" {
		log.Fatal("non-loopback binding refused")
	}
	if _, e := os.Stat(filepath.Join(*web, "index.html")); e != nil {
		log.Fatal("web assets unavailable")
	}
	if e := os.MkdirAll(*data, 0700); e != nil {
		log.Fatal(e)
	}
	srv := &http.Server{Addr: *addr, Handler: handler(&Store{Dir: *data}, http.FileServer(http.Dir(*web))), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	fmt.Printf("Sentry: http://localhost:%s\n", strings.Split(*addr, ":")[len(strings.Split(*addr, ":"))-1])
	log.Fatal(srv.ListenAndServe())
}
