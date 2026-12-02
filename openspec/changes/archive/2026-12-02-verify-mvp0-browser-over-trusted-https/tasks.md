# Tasks

## 1. Scoped browser fixture

- [x] 1.1 Verify a native trust mechanism scoped to the disposable installed Chromium environment, or an already trusted approved loopback certificate. If neither is available, record the blocker before proceeding; do not install tools or modify system trust.
- [x] 1.2 Extend the opt-in paired test with distinct loopback HTTPS page and REST listeners, exact origin configuration and matching SANs. Reuse the registered producer and verified disposable PostgreSQL schema; block unverified targets. Keep credentials and certificate keys ephemeral and private, and clean up owned listeners, children and profile.

## 2. Browser evidence

- [x] 2.1 Verify browser-direct `GET /api/v1/users` parity for two non-2 identities with equal grants, readable 403 for Member, and readable 403 on the same previously valid bearer after final grant removal while `Me` remains usable. Verify allowed preflight and denial to an unlisted HTTPS origin without bypass or proxy.
- [x] 2.2 Run REST paired regression, relevant Go checks, strict OpenSpec and diff review. Record actual Chromium version, native trust scope and sanitized request results separately from HTTP fixture evidence; update MVP 0 ledger and checklist only for verified scenarios. Stop at review without starting frontend or deployment work.
