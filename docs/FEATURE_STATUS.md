# Sentry v0.2.1 feature status

| Module | Working local implementation | Still required for production |
|---|---|---|
| Smart Vault | Encrypted CRUD/search/favorites, login/note/Wi-Fi/developer types | Attachments, separate key hierarchies, complete item types |
| Authentication | Master passphrase, auto-lock, background lock | Real passkeys, biometrics, account authentication, hardware keys |
| Security | Length/reuse findings; random generator | Breach monitoring, verified domains, real autofill, 2FA checks |
| Digital identity | Group by saved email, saved login-method metadata | Alias service, account linking, actual passkey operations |
| Secure sharing | Separate passphrase encrypted item file export/import | Recipient key exchange, family vault, verified permissions, expiry/revocation |
| Devices & Activity | Current browser, in-memory session events | Device enrollment, cross-device auth, real revoke, durable audit log |
| Developer Vault | Encrypted developer records on same vault | Project-specific access controls, CLI integration, independently protected secrets |
| Recovery & Data | Local encrypted backup/restore, local ciphertext sync | Secure recovery protocol, migration tools, offline native secure storage |
| Blockchain & Trust | Randomized commitment and local verify; local ECDSA identity | On-chain anchoring, wallet authentication, DID, contract/chain auditing |
| Settings | Simple/advanced mode, persistent inactivity timeout | Localized interface, native security controls |
| Backend | Go HTTP API; opaque file storage | PostgreSQL adapter, user auth, quotas, account deletion, TLS |
| Native clients | Bundled responsive app, Tauri/Capacitor configuration | Native builds, OS keystores and secure device integration |
| Browser extension | MV3 local vault bundle, no site permissions | Secure autofill, native and browser integration tests |
| Deployment | Local Docker config | Built/tested infrastructure and independent security review |

No preview controls, demo records or fake success workflows in the runtime. Incomplete functionality is documented here rather than presented as working controls. Passkey login method is metadata, not passkey storage. Core working local features do not make this a production-ready password manager.
