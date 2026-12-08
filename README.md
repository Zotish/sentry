# Sentry

Privacy-first credential and digital identity manager — local development release **v0.2.1**.

A single responsive application serves desktop and mobile layouts. The product UI has no preview toolbar, Lab badge, Page flows, preloaded demo accounts or simulated success actions.

> **Development use only.** This is a functional local application, not an independently audited password manager. Use fictional credentials. Keep the backend on localhost; do not expose it to the Internet or local network. See [SECURITY.md](SECURITY.md).

## 1. Requirements

| Tool | Version / use |
| --- | --- |
| Node.js | 22+ |
| Go | 1.23+ |
| Git | Source control |
| Chrome or Safari | Current desktop/mobile browser |
| Python 3.10+ | Optional UI regression tests |
| Docker Desktop | Optional local container testing |

Check your tools in Terminal:

```sh
node --version
npm --version
go version
git --version
```

Open the extracted `Sentry_Project_v0.2.1` directory in VS Code. All commands below start from the project root unless stated otherwise. The core web/Go project has no npm runtime dependencies, so `npm install` is not required for this part.

## 2. Run the application locally

```sh
npm start
```

Open **http://localhost:8080** in your browser. The Go API and web UI are served together. On first launch, create a vault with an invented test passphrase (at least 12 characters). Existing test vaults in the same browser profile/origin show an unlock screen instead. The application starts with an empty vault.

Use `Ctrl+C` in Terminal to stop the server. Do not open `apps/web/index.html` directly: its modules and API need an appropriate browser context. Do not weaken browser security restrictions. Use browser DevTools responsive viewport to see the mobile layout; there is no product-level preview switch.

## 3. Verify the core implementation

```sh
npm test
(cd backend && go test ./...)
npm run test:integration
```

The first command tests the client model and cryptography; the second tests the Go service. Integration testing creates an isolated temporary server and fictional encrypted records, then removes the temporary data. GitHub Actions runs these three checks on pushes and pull requests.

Optional Chromium UI regression test:

```sh
python3 -m venv .venv
source .venv/bin/activate
python -m pip install playwright
python -m playwright install chromium
python tests/ui_render_check.py
```

This UI test renders the same shipped CSS and JavaScript with test-only in-memory fixtures. It checks six viewports, page navigation, all ten dialog types, focus restoration and scrolling. It does not establish full browser cryptographic, device, or native-app security. Screenshots default to `/tmp/sentry-ui-checks`; set `SENTRY_UI_OUTPUT` to another directory if desired. `CHROMIUM_PATH` can point to an existing compatible Chromium executable.

## 4. Walk through the app

1. Create a fictional local vault.
2. Add a fictional login or note. Search, edit, favorite and delete an item.
3. Add two test logins using the same invented secret to check Security Center and Identity Map.
4. Review a password finding. Select **Edit saved item** to edit the local record; Sentry does not change the password on an external service. Findings are recalculated from saved records, not marked resolved artificially.
5. In Settings, enable Advanced mode for Developer Vault and Trust Center. Create and verify a local encrypted-snapshot proof. No blockchain connection or real wallet is required.
6. Export an encrypted test backup. Test restoring it only after retaining a copy of the current backup. Restore replaces the local vault and resets sync credentials.
7. Under Recovery & Data, test local-server ciphertext sync. Server state is not a multi-user or multi-device account service.
8. Lock the vault and unlock with the original fictional passphrase.

On mobile, every modal sheet sits 8px above the bottom navigation and accounts for the device's safe area. The bottom menu stays visible and undimmed. For long forms, the sheet scrolls internally. The menu is intentionally inactive while the modal is open, preserving modal focus and preventing accidental navigation. Close or cancel the sheet to navigate again. Desktop dialogs remain centered.

See [mobile review screenshot](docs/previews/mobile-review.png) and [desktop review screenshot](docs/previews/desktop-review.png). The screenshots contain fictional test fixtures only; no fixture is included in the runtime application.

## 5. Push to GitHub (first time)

### A. Create the empty private repository

1. Sign in to your GitHub account and open <https://github.com/new>.
2. Choose your personal account as owner, enter the repository name `sentry` (or a different available name), and select **Private**.
3. Do not add a README, `.gitignore`, or license on GitHub; this project already contains its files. Create the empty repository.
4. Copy its HTTPS clone URL. Do not include a password or access token in that URL.

### B. Existing repository (including one with a README commit)

Use a **fresh clone** to preserve existing Git history. For the current repository, extract `Sentry_v0.2.1_GitHub_Source.zip` in Downloads, then run:

```sh
cd ~/Downloads
git clone https://github.com/Zotish/sentry.git sentry
rsync -a --exclude='.git/' Sentry_Project_v0.2.1/ sentry/
cd sentry
git status --short --ignored
git add .
git diff --cached --stat
git diff --cached --name-only
```

Use a newly extracted source folder, not a working directory containing vault data. Stop if the clone fails or the destination already exists; do not copy into an unknown repository. Review the staged file list and contents for secrets. Keep all private exports outside the checkout. `.gitignore` only protects untracked files that match its rules; it cannot detect all secrets or remove previously committed ones. A public repository exposes its source to everyone. Consider changing visibility to Private before publishing.

```sh
git commit -m "Add Sentry v0.2.1 application source"
git push -u origin main
```

No force push is needed. If authentication is required, sign in through the supported GitHub credential flow. Never put tokens in commands or repository files. If the remote changed in the meantime, inspect and integrate its changes before pushing.

### B2. Completely empty repository (alternative)


From the extracted project root, which is not already a Git checkout:

```sh
git init -b main
git add .
git status --short
git diff --cached --stat
```

Review the staged files before committing. Do not commit `.env` files, keys, browser storage, real backups, private proof files or the backend data directory. The provided `.gitignore` excludes known local/generated paths; it is not a substitute for reviewing the staged changes. Keep exported vaults outside the repository.

```sh
git commit -m "Initialize Sentry v0.2.1 local application"
git remote add origin https://github.com/YOUR_USERNAME/sentry.git
git push -u origin main
```

Replace `YOUR_USERNAME` and the repository name with the exact values from step A. Authenticate through GitHub's supported credential flow (for example, GitHub CLI login or the configured credential manager). Never paste secrets into the README, command URL, source files, or chat. If Git requests an author name/email, configure your Git identity locally with a GitHub-verified email or GitHub-provided no-reply address. If `origin` already exists, check `git remote -v` and stop if it points to a different repository. Do not force-push or overwrite an existing repository's history.

After the push, open your repository in GitHub. Confirm that `README.md`, `apps/`, `backend/`, `database/`, `blockchain/`, `tests/`, and `.github/workflows/` are present. Open the Actions tab to check the CI result. The generated native/extension assets are intentionally git-ignored and can be regenerated with `npm run bundle`.

### C. Subsequent development updates

```sh
git switch -c feature/my-change
# Edit source, then run the tests from section 3.
git add <changed-files>
git diff --cached --stat
git commit -m "Describe the change"
git push -u origin feature/my-change
```

Open a pull request into `main`, review the changes and wait for CI before merging. For someone cloning the repository, use `git clone <your-repository-URL>`, enter the cloned directory, then follow sections 1–3. No public hosting is implied by pushing to GitHub.

## 6. Repository map

```text
apps/
  web/                   Single responsive source application
    assets/              UI, model, cryptography, icon modules and CSS
  desktop/               Tauri native scaffold
  mobile/                Capacitor native scaffold
  browser-extension/     Manifest V3 scaffold
backend/                 Go HTTP API and encrypted file store
blockchain/              Optional Solidity registry source and tests
database/                Target PostgreSQL schema and ERD (not applied)
docs/                    Architecture, API, test report and roadmap
scripts/                 Platform bundling and integration testing
tests/                   Core and UI regression tests
.github/workflows/       Core continuous integration
```

Modify `apps/web/` rather than generated platform copies. `npm run bundle` regenerates `apps/desktop/dist`, `apps/mobile/www`, and `apps/browser-extension/dist` from the canonical web source. Keep generated assets out of Git; the GitHub source ZIP excludes them; run the bundle command to regenerate them.

## 7. Optional platform/deployment development

These are scaffold workflows, not validated production build instructions. Native SDKs, Docker, PostgreSQL and Solidity deployment were not verified in the current environment. Use only fictional records, and review each dependency and configuration before proceeding.

**Desktop (Tauri):** install the appropriate Rust toolchain and macOS Xcode command-line prerequisites separately. From the root run `npm run bundle`, then:

```sh
cd apps/desktop
npm install
npm run tauri -- dev
```

The current Tauri bundle configuration disables production packaging; secure native storage and distribution work are pending.

**Mobile (Capacitor):** install the appropriate Xcode/iOS SDK or Android Studio/JDK/Android SDK. From the root run `npm run bundle`, then `cd apps/mobile` and `npm install`. For a new iOS platform directory use `npx cap add ios`, `npx cap sync ios`, `npx cap open ios`; Android uses the corresponding `android` commands. For already added platforms, skip `cap add`. Build locally in the IDE. OS keychain and autofill are not yet implemented or audited.

**Browser extension:** run `npm run bundle`; in a development browser's extension manager enable developer mode, select Load unpacked, and choose `apps/browser-extension/dist`. The manifest has no website access or autofill permissions. Do not use the extension for real credentials. Each platform has its own storage and no automatic cross-device synchronization.

**Docker (local only):** with Docker Desktop running, from the project root use `docker compose up --build`. Visit `http://localhost:8080`. The supplied Compose configuration maps the port to loopback only. Stop with `docker compose down`; the named data volume is retained. Do not expose the service publicly or delete the volume unintentionally.

**Database and optional blockchain:** the PostgreSQL schema in `database/001_initial.sql` is a target schema, not the current file-store backend. Do not apply it expecting working production integration. Solidity registry/test source is in `blockchain/`; with Foundry installed, `cd blockchain && forge test` is an optional local compilation/test step. No deployment, real wallet, or transaction is required. Credentials and identifiable data must remain off-chain.

## 8. Implemented local functionality

- Encrypted record CRUD, search, favorites, masking/reveal and encrypted developer records in one vault.
- Saved-account identity grouping, local password length/reuse findings, cryptographic random generator, passphrase authentication, inactivity/background lock and persistent interface preferences.
- Passphrase-encrypted file sharing/import, encrypted backup/restore, current browser activity and local server ciphertext sync with revision checks. No real recipient verification, network sharing, expiry, revocation or remote device management.
- Local randomized integrity commitments and verification, ephemeral ECDSA signing identity and private proof export/import. No live chain, wallet authentication, DID service or public blockchain transactions.

## 9. Upgrade and troubleshooting

Keep the older project folder and export a fictional encrypted backup before upgrading. v0.2.1 retains the v0.2 storage keys, authenticated envelope and server storage format. Existing test data is visible only in the same browser profile and origin (including port); it is not stored in the source repository. Run from the updated folder, and stop the previous server before starting the new one. Server-side data is relative to `backend/data/`; retain the old encrypted test backup rather than unintentionally mixing data directories. Do not commit or publish old encrypted files.

If port 8080 is already occupied, stop the previous local Sentry server. Alternatively run `(cd backend && go run ./cmd/sentry -web ../apps/web -addr 127.0.0.1:8081)` and open `http://localhost:8081`; the new origin has separate browser storage. If an older UI appears, check the running server directory, stop the old process, and reload the correct local address. There should be no preview toolbar or Lab badge. If cryptography is unavailable, use a supported browser at the local server address, not a raw HTML file.

## 10. Documentation and next development steps

- [Bangla setup and GitHub guide](docs/SETUP_BN.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Feature status](docs/FEATURE_STATUS.md)
- [Test report](docs/TEST_REPORT.md)
- [OpenAPI specification](docs/openapi.yaml)
- [Target database ERD](database/ERD.png)
- [Security and release blockers](SECURITY.md)

Next: production threat model and key-management review; database integration and authenticated account/device isolation; native keystores/passkeys/autofill; independently reviewed sharing and recovery; optional privacy-preserving on-chain integrity anchoring; full platform E2E testing and independent security audit; controlled staging and operational release review. Do not treat this development release as production-ready or import real credentials before these blockers are addressed.
