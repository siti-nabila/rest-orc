# Verification evidence

## 2026-12-01 — REST tasks 1.1, 1.2 and 2.1 complete

- Production wiring and HTTP fixtures: ListUsers GET/HEAD require one verified, unrestricted Me and exact `iam.user.read=true`. Equivalent grants yield the same ListUsers outcome across role identities. Restricted, missing or false grants stop before ListUsers, including role `2`; downstream denial remains final. Allowed preflight dispatches no RPC.
- Unsupported methods on registered Users paths return `405` / `MNA` and Fiber's `Allow` without Me or a business RPC. Unregistered paths return `404`. Other features retain existing method handling.
- `rtk proxy go test ./...`: PASS (50 packages with tests). `rtk proxy go test -race ./test/app ./test/auth ./test/features/users/... ./test/integration/...`: PASS (17 packages with tests). Strict OpenSpec and `git diff --check`: PASS.

## Task 1.3 — fixture and paired producer evidence

- `rtk proxy go test ./test/integration/roles -run '^TestRoleCreation$/^.*$/custom_IAM' -count=1 -v`: both custom IAM cases PASS. REST forwards the normalized `iam.custom_operator`, `iam.user.create` and `iam.user.read` through the existing create route. A synthetic producer `PERMISSION_DENIED` maps to safe HTTP 403 without exposing the producer message.
- `rtk proxy go test ./test/integration/roles -count=1` and the same command with `-race`: PASS.
- Paired `TestMVP0IAM` via `TestPostgresIAMREST`: PASS. Loopback HTTP reached the assembled REST app and registered producer over trusted gRPC TLS on a disposable PostgreSQL schema. Verified non-admin GET/HEAD parity, Member denial, custom IAM create/update/clear/disable, held-only assignment and revoke, replay/key conflict, stale-version denial, and access loss after mapping removal on the same bearer. CreateUser ignored extra privilege fields and returned a restricted pending account with only Member. Seven successful audits matched filtered action/target counts.
- Final `go test ./...`: PASS (51 packages reported `ok`, including the opt-in package with its paired case skipped); `go vet ./...`, `go build ./...`, and targeted `-race` across app/auth/users/integration: PASS. `TestMVP0IAM` separately passed in both serial producer runs (normal and producer `-race`); the child itself used ordinary `go test`.
- Initial task 2.2 blockers (resolved below): filtered runtime audit reads pass; unfiltered seeded audit returns safe `503/DU`. Browser-direct HTTPS was not run: the loopback certificate was untrusted. No TLS/CORS bypass, trust change, live verification or deployment. See [producer evidence](../../../../../grpc-auth/openspec/changes/archive/2026-12-02-refactor-permission-based-authorization/evidence.md).

## 2026-12-02 — Final scoped MVP 0 verification

### Go fixtures and paired REST

- Go 1.26.2 (`darwin/arm64`): `go test ./...` PASS (51 packages reported `ok`; the paired test requires explicit opt-in). `go test -race ./test/app ./test/auth ./test/integration/audit ./test/integration/mvp0 ./test/integration/users`, `go vet ./...`, `go build ./...`, and `gofmt -l` on touched Go files passed. The race command did not opt in to the paired test; builds used sibling `go.work`.
- `go test ./test/integration/mvp0 -run '^TestMVP0IAM$' -count=1 -v`, driven by `TestPostgresIAMREST` in the isolated producer: PASS in loopback HTTP mode and in both final producer suites with browser mode enabled. Both modes use gRPC TLS. The paired Auditor read unfiltered `200/SS` with eight seed events (five fresh, three synthetic legacy), cursor pagination and no storage-only fields. Member received `403/FB`; seven filtered runtime success audit counts and prior REST regressions passed.

- OpenSpec 1.13.2: `openspec validate <change> --strict` passed for `verify-mvp0-browser-over-trusted-https` and `refactor-permission-based-authorization`; `git diff --check` passed. The browser follow-up changes only the test harness, not runtime TLS/CORS policy.

### Browser-direct HTTPS (not a Go client result)

- [Browser follow-up](../2026-12-02-verify-mvp0-browser-over-trusted-https/tasks.md): Chromium 159.0.8154.6 on macOS, Node v24.21.0, installed Playwright. Disposable browser profiles used native trust of an existing approved `localhost` SAN certificate via the default Keychain. REST and both pages used distinct HTTPS loopback ports; only the allowed page origin was configured. No proxy, interception, certificate bypass, trust changes or installs. Synthetic bearer input traveled over stdin; TLS key remained in its existing private file. Owned listeners and browser processes were closed. `node --check test/integration/mvp0/browser.cjs` passed.
- Native `OPTIONS` preflight returned `204` with the exact allowed origin. Direct GET for two different non-2 identities with equal grants returned `200/SS` and identical list data. Member without read got a browser-readable `403/FB`. After removal of the final read grant, the same previously successful bearer got readable `403/FB`; `/me` still returned `200/SS` without a true `iam.user.read`. The unlisted HTTPS page loaded but Chromium blocked its cross-origin fetch from reading the protected endpoint.
- The browser ran in both serial PostgreSQL 16.13 suites (normal and producer `-race`). This does not qualify frontend UI, production certificates/DNS, real accounts or mixed-version deployment.
