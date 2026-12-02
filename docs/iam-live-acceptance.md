# Local live IAM system acceptance

This guide tests running local REST → grpc-auth → the existing local database selected by normal `grpc-auth/env.yaml`. On 12 November 2026 the user selected **application `iam` and permission `iam.user.read`**. These are IAM catalog identifiers; no separate application service is involved. The collection checks account/profile/session behavior, catalog reads, positive operator and negative subject permission evaluation, and exact system-protection denials. It never modifies an existing role or grants administrative permission to a subject.

The [API reference](iam-rest-api.md) and existing main specs define expected behavior. See [live evidence](iam-live-acceptance-evidence.md) and [readiness gates](iam-rest-readiness.md). These are explicit live scenarios that create persistent data, separate from deterministic default Go tests.

## Files and prerequisites

- [Collection](../test/acceptance/postman/iam-local.postman_collection.json): 91 visible requests in LIVE-00…LIVE-09.
- [Blank environment](../test/acceptance/postman/iam-local.postman_environment.json): import this template with public IAM selectors and empty private values, then enter private local values.
- [Loopback HTTPS helper](../cmd/local/main.go): optional local TLS termination using only Go's standard library.
- [Offline checks](../test/integration/iam_acceptance_artifacts/runner_test.go): validate artifacts without live network/database access.

Both services must use compatible source/SDK versions. Run grpc-auth from its own repository root so its normal `env.yaml` selects the intended existing local database. Do not copy an example over that file, select `env-test.yaml`, rerun migration/seed, or reset the database. REST has no database connection of its own. Keep target credentials private and identify the target in evidence by an alias only. The current session backend also requires `public.sessions.auth_version`; its existing prerequisite is `grpc-auth/docs/sql/session-lifecycle/01_session_generation.sql`. Inspect the schema first and obtain explicit migration approval before applying it. On 12 November 2026 that exact prerequisite was approved and applied to this local target (zero rows backfilled), after which the bounded Login-only check passed.

An existing unrestricted ACTIVE operator needs all 16 exact IAM permissions listed in the collection's `required_permissions` variable, plus legacy numeric role 2 for ListUsers. User permission and service caller authority are independent: the server-owned caller credential needs the 36 business RPC grants in the operation matrix and the selected namespaces. Public Postman requests never carry that service token. A missing admin, catalog, grant or schema is BLOCKED, not permission to seed or broaden authority automatically.

The locally registered admin candidate is a provisioning step, not an acceptance PASS. If it is PENDING, complete the separately reviewed local activation/assignment before operator Login. Manual SQL provisioning does not prove API activation, authorization, audit or outbox behavior.

## Start or reuse local services

In grpc-auth's repository, use the normal configured source build/run procedure. The inspected current workspace supplies compatible local contracts; a standalone `GOWORK=off` backend attempt failed on missing `profilev1.Profile.CountryCode`, so do not use an old prebuilt binary or upgrade dependencies silently.

```sh
cd /path/to/grpc-auth
go run -mod=readonly ./cmd/main.go
```

In rest-orc, load private environment values into the shell (the app does not auto-load `.env`):

```sh
cd /path/to/rest-orc
set -a
. ./.env
set +a
GOWORK=off go run ./cmd/api
```

Verify required configuration against [.env.example](../.env.example). gRPC requires verified TLS1.3+, the correct CA/hostname and an existing registered service token. Login/cookie lifecycle requires an exact HTTPS Origin and a distinct CSRF secret. Never use plaintext gRPC, `InsecureSkipVerify`, or disabled client certificate verification to make acceptance pass.

For client-facing HTTPS, reuse an operator-provided trusted local proxy, or use the included helper with an existing trusted localhost certificate/key:

```sh
go run ./cmd/local \
  --cert /private/path/localhost-cert.pem \
  --key /private/path/localhost-key.pem \
  --port 8443 --upstream-port 8080
```

For the observed Postman desktop runtime, the existing Ed25519 server certificate caused a native-client handshake failure. A separate proxy using the existing RSA certificate/key on port 8444 succeeded after explicit CA trust in Postman. This did not modify grpc-auth TLS or macOS trust. Set base_url to the proxy that is actually verified; origin remains the exact value configured in REST (it can differ from the proxy port).

The helper binds only 127.0.0.1, forwards only to local REST, preserves repeated Set-Cookie headers, uses TLS1.3 minimum and logs no URLs/headers/bodies. It does not forward client-IP claims or establish trusted proxy/IP policy. It is a local acceptance tool, not production hosting. The client must trust the issuing CA and verify hostname `localhost`; certificate trust failure remains a prerequisite failure. `/livez` proves only REST liveness, not RPC or database readiness.

Go clients require the certificate to include `localhost` in a Subject Alternative Name (SAN). The existing local RSA certificate used by the earlier Postman run contains only a legacy Common Name; clients with stricter SAN validation reject it. The helper does not change certificate trust or bypass hostname checks. Provision and trust a SAN certificate separately when a Go client needs to call this endpoint.

## Configure Postman without sharing secrets

Import the collection and **blank** environment through Import → files. Select the acceptance environment rather than an unrelated existing environment. Keep SSL certificate verification enabled and redirects disabled. Never import a populated private environment into a Cloud workspace: observed Postman desktop imports can mark initial values **shared**, including masked passwords. Populate local values after importing the blank template. A local value offers the **Share** action; a shared value offers **Unshare**. Do not click Share for credentials or runtime state. UI masking is not export sanitization. See [Postman variable documentation](https://learning.postman.com/docs/use/send-requests/variables/define-variables/).

| Input | Local value / purpose |
| --- | --- |
| base_url | Exact loopback HTTPS origin, e.g. `https://localhost:8443`; no trailing slash/path. |
| origin | Exact HTTPS origin already allowed by REST browser policy. |
| execution_mode | `manual` for ordinary independent Send; `acceptance` for ordered acceptance Send; `runner` for an automated ordered run. |
| access_token | Private access token from a real Login response, used as bearer in ordinary manual mode. No automatic capture, refresh or actor selection. |
| admin_email / admin_password | Existing ACTIVE unrestricted admin credential; local only. |
| subject_password / new_subject_password | Distinct private 6–50 byte printable ASCII passwords for newly created subjects. No spaces; no real-user credentials. |
| application_code / permission_code | Fixed public selectors `iam` / `iam.user.read`; verify both exist in the selected catalog pages. |
| application_page / permission_page | Actual catalog page containing the selected definition; default 1, limit 100. Inspect existing catalogs first if needed. No first-result guess or automatic pagination loop. |
| run_id | Blank to generate once, or a fresh 8–16 lowercase-alphanumeric identifier. New run means new data. |
| manual_state | Initially blank, marked sensitive/local only; contains private actor tokens and command history during `acceptance` mode. Ordinary `manual` Send ignores it. Never Share/export it. |

Add only the selected local host to the cookie-script domain allowlist if Postman requires it for scoped auth-cookie clearing. Operator Login/bearer requests disable the jar; subject Login/cookie requests use it serially. Subject transitions clear only `__Secure-refresh` and `__Secure-csrf` for `/api/v1/auth`. The collection never saves raw refresh credentials in variables. This is API-client cookie transport; browser HttpOnly/SameSite/CORS behavior is a separate gate. [Postman cookie limitations](https://learning.postman.com/docs/use/send-requests/response-data/cookies/) and [cookie script access](https://learning.postman.com/docs/tests-and-scripts/write-scripts/postman-sandbox-reference/pm-cookies/).

## Run requests visibly

For ordinary manual use, select `execution_mode=manual`. You can Send Login directly without Initialize, even if an old `manual_state` is halted. Only the configured private `access_token` is mapped to the bearer placeholder; headers, request body, IDs, Versions, idempotency keys and other referenced variables remain your explicit inputs. Copy an access token from the real Login response into the local secret `access_token` when testing protected requests. Manual mode does not generate test fixtures, clear cookies, run acceptance assertions, schedule another request, capture tokens or write acceptance state. The backend's actual success or error response is displayed. Existing request cookie/TLS/redirect settings still apply. A manual response is not an acceptance PASS, and manually sending a mutation performs a real write on the selected backend.

For ordered acceptance via Send, select `execution_mode=acceptance`, clear `manual_state` for a new run, and follow the exact table order below from LIVE-00.01. This replaces the old meaning of `manual`; existing `execution_mode=manual` environments now use ordinary independent Send. After a stopped run, import the latest nonsecret collection before starting fresh; do not rerun a stale workspace copy. Each response updates private local state for the next Send; do not copy IDs or bearer values from another actor or run. Do not re-send a dispatched command after a failure. The pre-request guard blocks skipped prerequisites, unknown targets, changed selectors and already-attempted commands. An unexpected response halts the run and clears affected captures. Review the safe failure reason and persisted effects before starting a new run with a new ID.

For Collection Runner, select all folders in displayed order, one iteration, `execution_mode=runner`, and a **3000 ms request delay**, with response saving and cookie export disabled. These finite sequential scenarios use multiple subject Logins and admin mutations. The inspected backend policies include LoginAccount 5/minute (burst 3), AdminMutation 30/minute (burst 5), and ProtectedRead 120/minute (burst 20); normal environment has no quota overrides. Recheck source/config for another version. When manually sending sustained Logins for one account, allow at least 12 seconds between them. Pacing is before new requests; there is no automatic retry after 429/conflict/timeout. Existing activity can still consume quotas; stop and record safe Retry-After if throttled.

Assertions alone do not stop a runner. The collection persists a halted flag and terminates Runner progression; pre-request guards also skip ineligible standalone sends. Skipped requests are NOT_RUN/BLOCKED, never PASS. [Postman workflow controls](https://learning.postman.com/docs/tests-and-scripts/write-scripts/postman-sandbox-reference/pm-execution/).

In `acceptance` or `runner` mode, if Send produces no response, open the Postman Console. A failed pre-request guard prints `Acceptance stopped: <reason>` before skipping HTTP dispatch; it never prints credentials, runtime state or response bodies. The private state's first failure is retained across later blocked sends. A previous 200 response displayed on the tab does not establish that the latest Send ran or passed its assertions. These guards do not run in ordinary `manual` mode.

Optional local CLI, verified with installed Postman CLI 1.75.0 for a liveness item (full-run compatibility remains separately observed):

```sh
postman collection run test/acceptance/postman/iam-local.postman_collection.json \
  -e /private/path/iam-local.private.postman_environment.json \
  --no-report-events --ignore-redirects --iteration-count 1 \
  --delay-request 3000 --timeout-request 10000 --timeout-script 5000 \
  --ssl-extra-ca-certs /private/path/issuer-ca.pem --bail
```

The private CLI environment must use runner mode. Pass paths, not passwords/token command-line arguments; keep private output outside tracked files and sanitize reports before delivery. Do not log in to publish this local run, use cloud collection IDs, or disable TLS verification. Default `go test ./...` never invokes this live CLI.

## State, ownership and interpretation

Only subjects and sessions created in the current manifest can be mutated. The existing operator's profile/password/status/roles and other sessions remain unchanged. The run creates two user records, sessions and normal backend history/audit/outbox/idempotency records in the normal local database. No role is created: IAM custom-role creation must return **409 / SAP**, and owned-user IAM application grant/revoke must return **409 / AASP**. The existing `iam.member` role is discovered by exact catalog identity, captured as a read-only reference, and used only for role detail and the protected application-grant probe. There is no existing-role mutation or user-role grant/revoke request. No cleanup, migration, seed, direct SQL or baseline restoration is automated.

Versions stay exact decimal strings. Capture current target Versions from actual responses; never increment them, use the operator's Version for a target, or convert large IDs/Versions through floating-point Numbers. Large integer response tokens are preserved before parsing. The same key is reused only for the explicit immutable replay/conflict pair. Expected 409 cases are not auto-refetched or retried. Permission/evaluation results are checked fresh after access/role changes; HTTP 200 allowed=false is distinct from a failed request.

Account phases: public registration starts PENDING, then the operator activates the owned subject. The admin-created account additionally requires a password change. Exact idempotency replay, changed-input conflict and a new-key stale-Version rejection use the owned subject's administrative profile update. They reuse the original Version deliberately; a fresh GetUser follows. IAM evaluation does not require business-application access: the operator must be ALLOWED for `iam.user.read`, while the ordinary subject must return PERMISSION_MISSING before and after rejected access changes. Effective-permission reads must not show administrative IAM permission for the subject. Audit queries correlate the operator's successful USER_PROFILE_UPDATED action on the owned subject, using target_type=user.

Me and self-profile PATCH cache assertions follow their own me-profile/my-profile-update contracts, which do not require Cache-Control: no-store. Lifecycle, target-user profile and catalog requests retain their explicit no-store assertions; no blanket cache requirement is inferred across routes.

Privacy assertions inspect parsed JSON recursively. HTTP 400 may include password/current_password/new_password keys directly under errors, with arrays of validation messages; these are field labels. Actual private fields elsewhere, refresh/service/hash secrets even under errors, and known credential values echoed in those validation messages fail the assertion.

Public errors use exact expected HTTP/public codes; unrelated 4xx are failures. Liveness, local rejection, RPC-backed observations and database/concurrency internals are separate evidence levels. Do not claim exact RPC counts, shared connection reuse, outbox atomicity, full retention/key rotation, browser correctness or deployment readiness from HTTP assertions. No old-refresh backend reuse or deliberate outage/load probe is induced by the default run.

When an agent controls the Postman GUI, the user must perform LIVE-03.06 (password change) themselves. Run through LIVE-03.05 first, then hand off the password entry and submission. For the user's explicitly authorized CLI-only continuation, LIVE-03.06 runs through CLI using private inputs and targets only the restricted account created by that run. Never change the operator's password. System-protection probes expect rejection; they do not authorize successful administrative grants.

## Scenario sequence

Each row is one visible collection item. Run them in order; a folder is not an independent restart boundary. Keys/Versions listed below come from per-target private state and the immutable command journal.

| Step | Operation | Actor | Expected HTTP/code | Action |
| --- | --- | --- | --- | --- |
| LIVE-00.01 | liveness | public | 200 / SS | Initialize run and liveness |
| LIVE-00.02 | login | public | 200 / SS | Operator Login |
| LIVE-00.03 | me | operator | 200 / SS | Verify operator authority |
| LIVE-01.01 | users | operator | 200 / SS | Legacy admin user list |
| LIVE-01.02 | applications | operator | 200 / SS | Read selected application catalog page |
| LIVE-01.03 | application-options | operator | 200 / SS | Application options page |
| LIVE-01.04 | permissions | operator | 200 / SS | Read selected permission catalog page |
| LIVE-01.05 | permission-options | operator | 200 / SS | Permission options page |
| LIVE-01.06 | roles | operator | 200 / SS | IAM system role catalog |
| LIVE-01.07 | role-options | operator | 200 / SS | IAM system role options |
| LIVE-02.01 | register | public | 200 / SS | Register owned subject |
| LIVE-02.02 | login | public | 401 / LF | PENDING Login denied |
| LIVE-02.03 | user | operator | 200 / SS | Read current subject Version |
| LIVE-02.04 | user-status | operator | 200 / SS | Activate owned subject |
| LIVE-02.05 | login | public | 200 / SS | Subject Login |
| LIVE-02.06 | me | subject | 200 / SS | subject Me |
| LIVE-02.07 | my-profile | subject | 200 / SS | Update own profile |
| LIVE-02.08 | me | subject | 200 / SS | subject Me |
| LIVE-02.09 | user | operator | 200 / SS | Read current subject Version |
| LIVE-02.10 | user-profile | operator | 200 / SS | Operator updates owned profile |
| LIVE-02.10a | user-profile | operator | 200 / SS | Replay identical profile command |
| LIVE-02.10b | user-profile | operator | 409 / IC | Changed profile with same key conflicts |
| LIVE-02.10c | user-profile | operator | 409 / VC | Reject stale user Version |
| LIVE-02.11 | user | operator | 200 / SS | Read current subject Version |
| LIVE-03.01 | user-create | operator | 200 / SS | Create owned restricted account |
| LIVE-03.02 | user-status | operator | 200 / SS | Activate restricted account |
| LIVE-03.03 | login | public | 200 / SS | Subject Login |
| LIVE-03.04 | me | restricted | 200 / SS | Restricted Me |
| LIVE-03.05 | roles | restricted | 403 / FB | Restricted management denied |
| LIVE-03.06 | password | restricted | 200 / SS | Restricted user changes password |
| LIVE-03.07 | me | restricted | 401 / SI | restricted Me |
| LIVE-03.08 | login | public | 200 / SS | Subject Login |
| LIVE-03.09 | me | restricted | 200 / SS | restricted Me |
| LIVE-04.01 | role-create | operator | 409 / SAP | Custom role in IAM is protected |
| LIVE-04.04 | role | operator | 200 / SS | Read IAM member role without mutation |
| LIVE-05.01 | login | public | 200 / SS | Subject Login |
| LIVE-05.02 | me | subject | 200 / SS | subject Me |
| LIVE-05.03 | user | operator | 200 / SS | Read current subject Version |
| LIVE-05.04 | access-evaluation | subject | 200 / SS | Evaluate IAM permission denied |
| LIVE-05.05 | user-roles | operator | 200 / SS | Read owned IAM assignments |
| LIVE-05.06 | user-application-grant | operator | 409 / AASP | Granting IAM application access is protected |
| LIVE-05.11 | user | operator | 200 / SS | Verify user Version after denied grant |
| LIVE-05.12 | user-applications | operator | 200 / SS | Read owned IAM access history |
| LIVE-05.13 | my-effective | subject | 200 / SS | Describe own effective permissions |
| LIVE-05.14 | user-effective | operator | 200 / SS | Describe owned target effective permissions |
| LIVE-05.15 | access-evaluation | operator | 200 / SS | Evaluate operator IAM permission allowed |
| LIVE-05.22 | user-application-revoke | operator | 409 / AASP | Revoking IAM application access is protected |
| LIVE-05.23 | access-evaluation | subject | 200 / SS | Evaluate IAM permission denied |
| LIVE-05.24 | user-applications | operator | 200 / SS | Read unchanged IAM access history |
| LIVE-06.01 | login | public | 200 / SS | Subject Login |
| LIVE-06.02 | me | subject | 200 / SS | subject Me |
| LIVE-06.03 | my-sessions | subject | 200 / SS | List own sessions |
| LIVE-06.04 | my-session-revoke | subject | 200 / SS | Revoke own current session |
| LIVE-06.05 | me | subject | 401 / SI | subject Me |
| LIVE-06.06 | login | public | 200 / SS | Subject Login |
| LIVE-06.07 | me | subject | 200 / SS | subject Me |
| LIVE-06.08 | my-sessions-revoke-all | subject | 200 / SS | Revoke all own sessions |
| LIVE-06.09 | me | subject | 401 / SI | subject Me |
| LIVE-06.10 | login | public | 200 / SS | Subject Login |
| LIVE-06.11 | me | subject | 200 / SS | subject Me |
| LIVE-06.12 | user-sessions | operator | 200 / SS | Operator lists owned target sessions |
| LIVE-06.13 | user-session-revoke | operator | 200 / SS | Operator revokes owned target session |
| LIVE-06.14 | me | subject | 401 / SI | subject Me |
| LIVE-06.15 | login | public | 200 / SS | Subject Login |
| LIVE-06.16 | me | subject | 200 / SS | subject Me |
| LIVE-06.17 | user | operator | 200 / SS | Read current subject Version |
| LIVE-06.18 | user-sessions-revoke-all | operator | 200 / SS | Operator revokes all owned target sessions |
| LIVE-06.19 | me | subject | 401 / SI | subject Me |
| LIVE-07.01 | login | public | 200 / SS | Subject Login |
| LIVE-07.02 | me | subject | 200 / SS | subject Me |
| LIVE-07.03 | csrf | public | 200 / SS | Bootstrap bound CSRF |
| LIVE-07.04 | refresh | public | 403 / FB | Missing CSRF header denied |
| LIVE-07.05 | refresh | public | 403 / FB | Incorrect CSRF header denied |
| LIVE-07.06 | refresh | public | 200 / SS | Refresh rotates session proof |
| LIVE-07.07 | me | subject | 200 / SS | subject Me |
| LIVE-07.08 | refresh | public | 403 / FB | Old CSRF with new refresh denied |
| LIVE-07.09 | logout | public | 200 / SS | Cookie Logout |
| LIVE-07.10 | me | subject | 401 / SI | subject Me |
| LIVE-07.11 | login | public | 200 / SS | Subject Login |
| LIVE-07.12 | me | subject | 200 / SS | subject Me |
| LIVE-07.13 | logout | subject | 200 / SS | Bearer Logout |
| LIVE-07.14 | me | subject | 401 / SI | subject Me |
| LIVE-08.01 | me | public | 401 / UA | Missing bearer denied |
| LIVE-08.02 | me | malformed | 401 / SI | Malformed bearer denied |
| LIVE-08.03 | login | public | 403 / FB | Unlisted Origin denied |
| LIVE-08.04 | register | public | 400 / BR | Malformed JSON denied |
| LIVE-08.05 | register | public | 400 / BR | Invalid fields denied |
| LIVE-08.06 | login | public | 200 / SS | Subject Login |
| LIVE-08.07 | me | subject | 200 / SS | subject Me |
| LIVE-08.08 | roles | subject | 403 / FB | Missing exact user permission denied |
| LIVE-09.01 | audit | operator | 200 / SS | Correlate owned profile update audit |

## Coverage matrix

This IAM-only profile dispatches **35 of 40 primary operations**; `/livez` is separate. Five operations are deliberately OUT_OF_SCOPE: role information/status/permission mutations and user-role grant/revoke. Their positive business-application journeys require a different profile. System-protection denials do not prove those positive journeys, role replay, permission restoration or false/true/false business-access transitions. HEAD/OPTIONS and real-browser enforcement remain separate checks.

| Operation | Method / path | Collection step(s) / scope | Spec / source / existing scenarios |
| --- | --- | --- | --- |
| register | `POST /api/v1/users/create` | LIVE-02.01, LIVE-08.04, LIVE-08.05 | [spec](../openspec/specs/auth-session-lifecycle/spec.md) / [source](../internal/features/auth/handler/auth_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/http.go) |
| login | `POST /api/v1/users/login` | LIVE-00.02, LIVE-02.02, LIVE-02.05, LIVE-03.03, LIVE-03.08, LIVE-05.01, LIVE-06.01, LIVE-06.06, LIVE-06.10, LIVE-06.15, LIVE-07.01, LIVE-07.11, LIVE-08.03, LIVE-08.06 | [spec](../openspec/specs/auth-session-lifecycle/spec.md) / [source](../internal/features/auth/handler/auth_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/http.go) |
| me | `GET /api/v1/me` | LIVE-00.03, LIVE-02.06, LIVE-02.08, LIVE-03.04, LIVE-03.07, LIVE-03.09, LIVE-05.02, LIVE-06.02, LIVE-06.05, LIVE-06.07, LIVE-06.09, LIVE-06.11, LIVE-06.14, LIVE-06.16, LIVE-06.19, LIVE-07.02, LIVE-07.07, LIVE-07.10, LIVE-07.12, LIVE-07.14, LIVE-08.01, LIVE-08.02, LIVE-08.07 | [spec](../openspec/specs/me-profile/spec.md) / [source](../internal/features/auth/handler/auth_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/me.go) |
| password | `POST /api/v1/me/password` | LIVE-03.06 | [spec](../openspec/specs/my-password-change/spec.md) / [source](../internal/features/auth/handler/auth_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/password.go) |
| refresh | `POST /api/v1/auth/refresh` | LIVE-07.04, LIVE-07.05, LIVE-07.06, LIVE-07.08 | [spec](../openspec/specs/auth-session-lifecycle/spec.md) / [source](../internal/features/auth/handler/session_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/session.go) |
| logout | `POST /api/v1/auth/logout` | LIVE-07.09, LIVE-07.13 | [spec](../openspec/specs/auth-session-lifecycle/spec.md) / [source](../internal/features/auth/handler/session_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/session.go) |
| csrf | `GET /api/v1/auth/csrf` | LIVE-07.03 | [spec](../openspec/specs/auth-session-lifecycle/spec.md) / [source](../internal/features/auth/handler/session_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/session.go) |
| my-sessions | `GET /api/v1/me/sessions` | LIVE-06.03 | [spec](../openspec/specs/my-session-management/spec.md) / [source](../internal/features/auth/handler/my_sessions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/my_sessions.go) |
| my-session-revoke | `DELETE /api/v1/me/sessions/:session_id` | LIVE-06.04 | [spec](../openspec/specs/my-session-management/spec.md) / [source](../internal/features/auth/handler/my_sessions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/my_sessions.go) |
| my-sessions-revoke-all | `POST /api/v1/me/sessions/revoke-all` | LIVE-06.08 | [spec](../openspec/specs/my-session-management/spec.md) / [source](../internal/features/auth/handler/my_sessions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/my_sessions.go) |
| my-profile | `PATCH /api/v1/me/profile` | LIVE-02.07 | [spec](../openspec/specs/my-profile-update/spec.md) / [source](../internal/features/users/handler/users_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/profile.go) |
| users | `GET /api/v1/users` | LIVE-01.01 | [spec](../openspec/specs/auth-service-credentials/spec.md) / [source](../internal/features/users/handler/users_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/http.go) |
| user | `GET /api/v1/users/:user_id` | LIVE-02.03, LIVE-02.09, LIVE-02.11, LIVE-05.03, LIVE-05.11, LIVE-06.17 | [spec](../openspec/specs/user-detail/spec.md) / [source](../internal/features/users/handler/user_detail_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_detail.go) |
| user-create | `POST /api/v1/users` | LIVE-03.01 | [spec](../openspec/specs/admin-user-creation/spec.md) / [source](../internal/features/users/handler/user_creation_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_creation.go) |
| user-profile | `PATCH /api/v1/users/:user_id/profile` | LIVE-02.10, LIVE-02.10a, LIVE-02.10b, LIVE-02.10c | [spec](../openspec/specs/user-profile-update/spec.md) / [source](../internal/features/users/handler/user_profile_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_profile.go) |
| user-status | `PATCH /api/v1/users/:user_id/status` | LIVE-02.04, LIVE-03.02 | [spec](../openspec/specs/user-status-management/spec.md) / [source](../internal/features/users/handler/user_status_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_status.go) |
| user-sessions | `GET /api/v1/users/:user_id/sessions` | LIVE-06.12 | [spec](../openspec/specs/admin-session-management/spec.md) / [source](../internal/features/users/handler/admin_sessions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/admin_sessions.go) |
| user-session-revoke | `DELETE /api/v1/users/:user_id/sessions/:session_id` | LIVE-06.13 | [spec](../openspec/specs/admin-session-management/spec.md) / [source](../internal/features/users/handler/admin_sessions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/admin_sessions.go) |
| user-sessions-revoke-all | `POST /api/v1/users/:user_id/sessions/revoke-all` | LIVE-06.18 | [spec](../openspec/specs/admin-session-management/spec.md) / [source](../internal/features/users/handler/admin_sessions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/admin_sessions.go) |
| user-roles | `GET /api/v1/users/:user_id/roles` | LIVE-05.05 | [spec](../openspec/specs/user-role-management/spec.md) / [source](../internal/features/users/handler/user_roles_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_roles.go) |
| user-roles-grant | `POST /api/v1/users/:user_id/roles/grant` | OUT_OF_SCOPE (user-selected IAM profile) | [spec](../openspec/specs/user-role-management/spec.md) / [source](../internal/features/users/handler/user_roles_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_roles.go) |
| user-roles-revoke | `POST /api/v1/users/:user_id/roles/revoke` | OUT_OF_SCOPE (user-selected IAM profile) | [spec](../openspec/specs/user-role-management/spec.md) / [source](../internal/features/users/handler/user_roles_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_roles.go) |
| user-applications | `GET /api/v1/users/:user_id/applications` | LIVE-05.12, LIVE-05.24 | [spec](../openspec/specs/user-application-access/spec.md) / [source](../internal/features/users/handler/user_application_access_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_application_access.go) |
| user-application-grant | `POST /api/v1/users/:user_id/applications/:application_code/grant` | LIVE-05.06 | [spec](../openspec/specs/user-application-access/spec.md) / [source](../internal/features/users/handler/user_application_access_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_application_access.go) |
| user-application-revoke | `POST /api/v1/users/:user_id/applications/:application_code/revoke` | LIVE-05.22 | [spec](../openspec/specs/user-application-access/spec.md) / [source](../internal/features/users/handler/user_application_access_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/user_application_access.go) |
| roles | `GET /api/v1/roles` | LIVE-01.06, LIVE-03.05, LIVE-08.08 | [spec](../openspec/specs/role-catalog/spec.md) / [source](../internal/features/roles/handler/roles_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/role_catalog.go) |
| role-options | `GET /api/v1/roles/options` | LIVE-01.07 | [spec](../openspec/specs/role-catalog/spec.md) / [source](../internal/features/roles/handler/roles_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/role_catalog.go) |
| role | `GET /api/v1/roles/:role_id` | LIVE-04.04 | [spec](../openspec/specs/role-catalog/spec.md) / [source](../internal/features/roles/handler/roles_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/role_catalog.go) |
| role-create | `POST /api/v1/roles` | LIVE-04.01 | [spec](../openspec/specs/role-creation/spec.md) / [source](../internal/features/roles/handler/role_creation_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/role_creation.go) |
| role-update | `PATCH /api/v1/roles/:role_id` | OUT_OF_SCOPE (user-selected IAM profile) | [spec](../openspec/specs/role-update/spec.md) / [source](../internal/features/roles/handler/role_update_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/role_update.go) |
| role-status | `PATCH /api/v1/roles/:role_id/status` | OUT_OF_SCOPE (user-selected IAM profile) | [spec](../openspec/specs/role-status-management/spec.md) / [source](../internal/features/roles/handler/role_status_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/role_status.go) |
| role-permissions | `PUT /api/v1/roles/:role_id/permissions` | OUT_OF_SCOPE (user-selected IAM profile) | [spec](../openspec/specs/role-permission-replacement/spec.md) / [source](../internal/features/roles/handler/role_permission_replacement_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/role_permissions.go) |
| applications | `GET /api/v1/applications` | LIVE-01.02 | [spec](../openspec/specs/application-catalog/spec.md) / [source](../internal/features/applications/handler/applications_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/application_catalog.go) |
| application-options | `GET /api/v1/applications/options` | LIVE-01.03 | [spec](../openspec/specs/application-catalog/spec.md) / [source](../internal/features/applications/handler/applications_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/application_catalog.go) |
| permissions | `GET /api/v1/permissions` | LIVE-01.04 | [spec](../openspec/specs/permission-catalog/spec.md) / [source](../internal/features/permissions/handler/permissions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/permission_catalog.go) |
| permission-options | `GET /api/v1/permissions/options` | LIVE-01.05 | [spec](../openspec/specs/permission-catalog/spec.md) / [source](../internal/features/permissions/handler/permissions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/permission_catalog.go) |
| my-effective | `GET /api/v1/me/effective-permissions` | LIVE-05.13 | [spec](../openspec/specs/effective-permissions/spec.md) / [source](../internal/features/users/handler/effective_permissions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/effective_permissions.go) |
| user-effective | `GET /api/v1/users/:user_id/effective-permissions` | LIVE-05.14 | [spec](../openspec/specs/effective-permissions/spec.md) / [source](../internal/features/users/handler/effective_permissions_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/effective_permissions.go) |
| access-evaluation | `GET /api/v1/me/access-evaluation` | LIVE-05.04, LIVE-05.15, LIVE-05.23 | [spec](../openspec/specs/access-evaluation/spec.md) / [source](../internal/features/authorization/handler/evaluation_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/evaluation.go) |
| audit | `GET /api/v1/audit-logs` | LIVE-09.01 | [spec](../openspec/specs/audit-log-reads/spec.md) / [source](../internal/features/audit/handler/audit_handler.go) / [scenarios](../test/integration/authservice/test_scenarios/audit.go) |

## Offline checks

```sh
GOWORK=off GOCACHE=/tmp/rest-orc-go-cache rtk go test \
  ./test/integration/iam_acceptance_artifacts/... ./test/integration/iam_contracts/...
```

These Go checks parse the exported JSON, compare the 35 selected operations and five explicit exclusions with the independent inventory, inspect credential/header/jar boundaries, check references, and inspect the embedded scripts' static safety guards. They do not execute JavaScript or establish runtime guard behavior; exercise the collection in Postman before acceptance. The former standalone JavaScript harness was removed to keep project source and tests in Go. Static artifacts passing is not a live run PASS. Proxy forwarding, verified TLS and startup/shutdown are exercised separately by `go test ./test/integration/localdev/...` against controlled loopback fixtures.
