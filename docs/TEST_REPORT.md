# v0.2.1 verification report

Executed in the development environment:

- `npm test`: **6/6 passed** (authenticated encryption, wrong passphrase, ciphertext tamper, backward compatibility, encrypted CRUD, model grouping/filters/findings, encrypted transfer and backup restore, password generator and settings).
- `(cd backend && go test ./...)`: **passed**.
- `npm run test:integration`: **passed** using a real loopback Go HTTP server and Node Web Crypto client; unauthorized access, persistence and revision conflict tests passed.
- `tests/ui_render_check.py`: **66 page/viewport checks** (11 screens × six viewports: 1440×960, 390×844, 320×700, 430×932, 667×375, 320×480). **60 dialog geometry/focus checks** (all ten dialog types × six viewports): Add item, Review password, Edit item, Password generator, Restore backup, Import proof, Import encrypted file, Add secret, Share encrypted file, Delete item. Mobile geometry checks require an 8px gap above navigation; desktop checks require centered dialog. Backdrop clipping, modal focus, restoration of focus after nested edit, short-viewport form scrolling, search, reveal and locking verified. No JavaScript page errors or page horizontal overflow during these checks. Visual review of the 390px mobile screenshot confirms navigation is undimmed and visible.
- `npm run bundle`: **passed**; generated Tauri, Capacitor and extension assets from the updated canonical source.

UI checks render the exact application code in an isolated Chromium context, using fictional in-memory test fixtures, not live credentials. They are separate from secure-context crypto/API integration tests. Real device, virtual-keyboard, native SDK, extension installation, Docker, PostgreSQL and Solidity compilation/deployment tests have not been performed. Independent security review remains a release blocker.
