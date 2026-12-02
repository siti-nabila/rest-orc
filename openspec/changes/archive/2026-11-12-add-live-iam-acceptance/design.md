# Design

## Current execution decision — 12 November 2026

The user's latest instruction selects Postman CLI execution with MCP resource inspection/synchronization and no Postman Apps interaction. For task 5.3, use an ordered CLI sequence and representative independent CLI requests instead of new GUI Send observations. Historical GUI evidence remains historical. LIVE-03.06 changes only the password of the newly created run-owned restricted account through its authorized API; no GUI credential-entry handoff is involved. Preserve all existing ownership, exact-response, TLS, quota and stop-on-failure boundaries.

The subsequently approved request modes supersede older manual-mode descriptions below: `manual` sends independent requests and does not inspect/write acceptance state or assert a scenario result; `acceptance` preserves state between ordered Send operations; `runner` uses run-local state for automated CLI/Runner execution. Modes do not select mocks or change backend behavior.

## Context

User authorization on 11 November 2026 expands only local prerequisites: missing private backend CommandFingerprint, private REST credential/browser settings, service startup and registration of a fresh admin candidate. Reuse the existing matching caller credential. The user handles account activation/admin assignment. This exception overrides the no-private-config-edit boundary below only for those named values; backend source/dependencies and caller grants remain unchanged.

Later user authorization on the same date also permits account-43-specific SQL activation/admin assignment/password replacement, local credential storage and existing CA trust in Postman, and completing the caller business-method allowlist. The allowlist already contained all 36 business methods plus existing TesRPC at the execution recheck; it was preserved and the task-started backend was restarted. The account-specific bootstrap transaction was explicitly authorized and committed. These are isolated setup exceptions; the collection continues to mutate only run-owned test subjects/roles and does not provision catalogs or grant itself authority. Postman populated-environment import unexpectedly shared initial values; password values were unshared and the bootstrap password replaced before use. Import only blank templates into the UI and fill local values thereafter.

See [proposal.md](proposal.md) for motivation and scope. Relevant observations:

- `docs/iam-rest-api.md` and `test/shared/fixtures/iam_inventory.go` describe 40 primary HTTP operations backed by 36 business RPCs. `test/integration/authservice/test_scenarios/iam_*.go` already documents connected flows, but uses TLS bufconn, scripted responses and an in-process HTTP app.
- `internal/app/app.go` exposes the real HTTP listener. Successful `/livez` and lazy gRPC client construction do not establish downstream connectivity.
- Read-only inspection of `grpc-auth/internal/configs/env.go` shows its normal loader opens `env.yaml` from its working directory. The user selected the existing local database addressed by that configuration, not an isolated replacement database or `env-test.yaml`. Actual private values, running processes and database state have not been inspected in this planning change.
- `rest-orc` consumes exported environment variables; `.env` is not loaded automatically. `.env.example` documents the verified gRPC TLS/caller and exact HTTPS Origin/CSRF settings. The server has no native HTTPS listener configured by the current app.
- Existing `auth-service-credentials` and `auth-session-lifecycle` main specs remain authoritative. Cookie names, Secure/HttpOnly/SameSite/path behavior, Origin requirements and Version/idempotency contracts cannot be relaxed for acceptance.
- Graphify at commit `c17cc070417b4a3bde0eef5bbc66090675bcac67` was consulted for route/composition paths. The substantial working-tree changes require source verification; generated graphs remain untouched.


## Accepted IAM profile revision — 12 November 2026

The user explicitly chose `application_code=iam` and `permission_code=iam.user.read`, accepting the resulting scope change. The active collection now has 91 requests / 35 primary operations. Role information/status/permission mutations and user-role grant/revoke are OUT_OF_SCOPE; the operation matrix still lists all 40. No production/backend contract is changed. `iam` is a protected system application: CreateRole must return 409/SAP, and grant/revoke of IAM application access on an owned subject must return 409/AASP. The `iam.member` catalog role is a read-only reference, never a role-mutation target. No custom role or administrative assignment is created.

Operator evaluation must be ALLOWED for iam.user.read; ordinary subject evaluation remains PERMISSION_MISSING. Effective reads must show no selected administrative permission for the subject. Positive business-app permission/access transitions are not claimed. Idempotency replay, changed-input conflict and stale-Version rejection use an owned user's profile command; original Version/body/key are retained exactly until a fresh GetUser. Audit correlates USER_PROFILE_UPDATED / target_type=user. GUI execution stops before LIVE-03.06 so the user can perform the password change. Empty SDK body objects on desktop GET requests are not JSON payloads; resolve only raw-mode bodies, covered by an offline regression case.

This revision supersedes the business-role and full-40 execution expectations in the earlier design sections below. Historical prerequisite authorizations and transport/ownership/security boundaries continue to apply.

## Goals / Non-Goals

**Goals:**

- Let the user inspect and send ordinary HTTP requests in Postman, then run the same ordered scenarios with assertions against both live local services and their persistent backend state.
- Produce reproducible run identity, operation coverage, expected outcomes, data ownership and sanitized evidence while preserving unrelated records in the already configured database.
- Keep live execution explicit and separate from deterministic offline `go test ./...` checks.

**Non-Goals:**

- Production code or contract changes, database replacement/reset/migrations/seeds, direct SQL, credential provisioning/rotation, Docker, sibling edits, automatic repair or deployment.
- Browser CORS/SameSite enforcement certification, distributed/concurrent atomicity or load testing, destructive last-admin tests, global revocation, and a blanket DEP-01 PASS.

## Decisions

### 1. Deliver a Postman collection with ordinary visible requests

Planned files:

- `test/acceptance/postman/iam-local.postman_collection.json` (Collection v2.1 format).
- `test/acceptance/postman/iam-local.postman_environment.json` (empty secrets and target placeholders).
- `docs/iam-live-acceptance.md` (setup, scenario/state table, manual Send and Collection Runner instructions, ownership and failure handling).
- `docs/iam-live-acceptance-evidence.md` (offline/live result separation and sanitized execution record).
- Root `test/integration/iam_acceptance_artifacts/{runner_test.go,test_scenarios/}` for artifact/contract checks only.

Each business action is a visible collection item with a stable scenario ID, expected status/public code/body assertions, actor, prerequisites and operation ID. Use the existing API reference/specs as the assertion source. Request data flows from actual predecessor responses; inert documentation IDs/tokens never become executable defaults. No hidden `pm.sendRequest`/`runRequest` business calls or automatic retries. Collection Runner is the primary automatic path; manual Send follows the same documented sequence. Run-local variables do not survive separate manual sends, so manual mode explicitly saves actor tokens, command journal and cursor in masked, local-only manual_state. Both modes use the same guards; runtime state must never be shared or exported.

Alternatives: a new Go live-test runner would hide the user's request-by-request workflow and tempt default-suite network access; duplicating scenarios in multiple clients would increase drift. Optional CLI execution can be documented only if the installed runtime is demonstrated compatible, without adding a repository dependency or making it a completion prerequisite.

### 2. Use the existing backend configuration and create owned data through REST

During later execution, keep `grpc-auth` running from its repository root with normal `env.yaml` and its configured local database. Do not copy example configuration over it or select a test database. Privately verify that the running instance and its active configuration correspond to the selected local target; record only a sanitized target alias. If unavailable, mismatched, nonlocal or unsafe to identify, stop before writes and report the concrete prerequisite; do not guess a database or rewrite configuration.

The bootstrap operator is an existing unrestricted ACTIVE admin with the required exact grants, IAM scope and the legacy numeric role gate needed by ListUsers. The IAM application and iam.user.read permission must already exist, with an ACTIVE iam.member reference role. Verify through Login/Me and catalog reads; missing grants/catalogs/admin/schema are BLOCKED prerequisites, not instructions to seed or grant authority automatically. Service credentials remain owned by `rest-orc` configuration and never enter the Postman environment or request headers.

Generate one bounded run ID at run initialization and use it consistently in unique subject emails, mutation reasons and the rejected IAM custom-role candidate code. Names must satisfy real validators: email has no plus alias and stays within 50 bytes; role code uses `<application>.e2e_<lowercase_alphanumeric_run_id>` within its length bound. No fixed IDs or mutation targets loaded from arbitrary preexisting records. Store returned user/role/session IDs in a run-owned manifest; guard target mutations against that manifest and exclude the bootstrap actor. Only user objects created during this run can be mutated. Existing IAM role objects remain read-only. Catalog records and operator profile/password/status/roles remain unchanged.

Every mutation retains an immutable command tuple (actor, method, target, selected Version, body and key). Store Version strings exactly, independently for each resource; never increment them, coerce to JavaScript Number, or reuse the actor version as the target version. Reuse the exact tuple only for an intentional replay. A new intent receives a new key. On 409, report the failure and stop dependent steps; a later explicit new scenario may read current state and make a new intent, never automatically refetch-and-retry the failed command.

Records and normal backend audit/outbox/idempotency side effects persist in the selected database. A rerun uses a new run ID. There is no delete API for all created entities, so teardown is not a promise of database restoration. No additional cleanup folder is built in this change. Any later cleanup is a separately scoped action restricted to manifest-owned entities; no SQL cleanup or broad matching by email prefix.

### 3. Preserve transport and actor boundaries

Keep two transport boundaries explicit: Postman to the real REST listener, and REST to `grpc-auth` over the existing verified TLS1.3+ connection. The live run uses HTTPS at the client-facing REST URL with a trusted local certificate; the existing HTTP listener can sit behind an operator-provided loopback HTTPS proxy. Provide setup steps for existing local TLS tooling and transparent routing, without new production flags/dependencies, committed keys or TLS-verification bypasses. If HTTPS is unavailable, mark cookie scenarios BLOCKED; an HTTP bearer smoke test cannot count as complete lifecycle acceptance. Do not change the normal backend security configuration to make a test pass.

Use exact configured Origin on Login/cookie lifecycle and explicit Content-Type on JSON requests. Operator bearer requests, including operator Login, disable the cookie jar. Subject Login and lifecycle requests use the normal cookie jar serially, with only one subject cookie identity active at a time. Before switching subjects, clear only the two auth cookies for the selected local host/path, then perform a fresh subject Login. Track subject access/session outputs separately from the operator; assert Me identity before subject-dependent commands. Do not save raw refresh credentials in collection/environment variables. Read CSRF from bootstrap or the proper cookie URL and pass it only as `X-CSRF-Token` where required. Keep cookie Logout free of inherited Authorization; bearer Logout explicitly selects the intended subject token.

This avoids accidentally refreshing the operator session after a subject Login overwrites a shared host cookie jar. Cookie attribute assertions inspect actual Set-Cookie headers as well as HTTP outcomes. Postman is an API client: HttpOnly, SameSite and cookie-prefix browser enforcement and FE refresh coordination remain separate browser gates.

Private admin/subject passwords and access tokens are provided/stored locally with empty distributable values; automatic captures use run-local scope where possible. Collection exports, repository evidence and logs must omit credentials, Set-Cookie values, raw request/response dumps and private configuration. The manual guide must explain that UI masking does not sanitize an export and run reports can contain credentials. No collection scripts log secret values or persist runtime values into the tracked template.

### 4. Use finite scenario folders with state-aware assertions

| Folder / IDs | Live actions and expected observations |
| --- | --- |
| Preflight / LIVE-00 | Initialize run identity; validate target/inputs; GET `/livez`; operator Login/Me; inspect catalogs and required actor permissions. Treat liveness separately from successful business RPCs. |
| Catalogs / LIVE-01 | Users, roles list/options/detail, applications list/options and permissions list/options; validate pagination and selected application/permission identities without assuming an empty database or one-page catalogs. |
| Registration / LIVE-02 | Register run-owned user; assert PENDING/token-empty/no cookie issuance, denied pre-activation Login, GetUser Version, operator activation, fresh subject Login/Me, self profile PATCH/readback. |
| Restricted account / LIVE-03 | Admin CreateUser yields PENDING/must-change-password; activate with current target Version, Login/Me restricted, deny protected management, ChangePassword, observe login_required and old-session denial, then Login with new password. Never change the operator password. |
| System-role protection / LIVE-04 | CreateRole in iam must return 409/SAP; read the catalog-discovered iam.member role unchanged. No existing-role mutation or new role creation. Owned-profile replay/conflict/stale probes are in LIVE-02. |
| IAM policy / LIVE-05 | Read subject assignments/access/effective permissions; require no administrative IAM permission. IAM application grant/revoke must return 409/AASP without user-version changes. Subject evaluation remains PERMISSION_MISSING; operator evaluation is ALLOWED. |
| Session management / LIVE-06 | Create separate subject sessions; exercise self list/revoke/revoke-all and admin subject list/revoke/revoke-all with correct session versus user Versions and keys. Fresh Logins separate terminal steps; verify revoked credentials fail. Never enumerate and revoke operator sessions. |
| Cookie lifecycle / LIVE-07 | Fresh subject Login, CSRF bootstrap, missing/wrong-proof 403, Refresh and cookie rotation, old CSRF with the new refresh cookie 403, cookie Logout and separate bearer Logout, cookie removal and subsequent protected denial. Repeat Login where terminal state requires it. |
| Negative inputs / LIVE-08 | Missing/malformed bearer, denied Origin, invalid JSON/validation, insufficient exact user permission, stale Version and idempotency conflicts on owned targets. Assert the specific documented status/code; HTTP 200 allowed=false is an evaluation result, not a 403. |
| Audit and results / LIVE-09 | Query safe audit entries by owned target IDs/actions/time range and inspect actual changes, preserving presence/null/string precision. Record per-operation coverage and results; retain owned IDs for inspection. |

Trace all 40 operation IDs in the matrix: 35 selected IDs have concrete requests and five are explicitly OUT_OF_SCOPE for this user-selected IAM profile. Each negative case must have a specific expected response derived from current contracts; do not accept broad sets of 4xx as a pass. Exact policy-denial reason precedence comes from the current evaluation contract. Local rejects, observed RPC-backed successes, and backend-side facts must be identified separately. HTTP alone cannot prove exact RPC counts, connection reuse or SQL/outbox atomicity, and the collection must not claim these without separate evidence.

Before live execution, privately inspect the active limiter quotas and document bounded inter-request pacing, especially for repeated subject Logins. Use a finite sequential run with no concurrent iterations; pacing before a new request is distinct from retrying a failed mutation. Rate-limit/deadline/backend-outage/credential-rotation probes are not induced against this normal setup by default. If 429/5xx/unexpected denial occurs, stop and retain safe status/code/Retry-After evidence. Do not saturate the shared limiter, wait-and-retry mutations, stop unrelated services or alter credentials to manufacture a result. Backend old-refresh reuse testing is not implied by the old-CSRF binding test; unexecuted cases remain NOT_RUN.

### 5. Stop safely and make artifacts independently verifiable

Collection pre-request guards validate selected URL, inputs, actor state and required owned IDs/versions before dispatch. Use a defined halted flag plus pre-request skip and Runner termination: assertions alone do not prevent subsequent requests. On unexpected response shape/status, script error or failed prerequisite, clear affected captured state and halt dependent work. Expected negative cases continue only after their exact assertions pass and state remains eligible. Skipped requests are NOT_RUN/BLOCKED, never PASS. Manual users must follow the same guards and stop instructions; workflow routing does not control standalone Send.

Offline root-test checks parse JSON, validate the supported collection/environment structure and variable references, verify the 35 selected method/path operation IDs and five explicit exclusions against the independent existing inventory, and check intentional actor/mode/precondition annotations, command keys, runtime secret placeholders and documented scenario links. Meaningfully exercise guard/assertion scripts with fake responses for missing prerequisites, actor isolation, exact version preservation, replay tuples and unexpected failures if a supported local JS runtime is available; do not introduce a Go/Node dependency or a generic Postman emulator. Verify actual import/Runner behavior separately in the live client and record its version. Static checks are not live acceptance.

Evidence rows contain local time with timezone, source/worktree identities for both services and the pinned SDK, client version, sanitized target alias, run/scenario/operation IDs, safe public outcomes, owned IDs and PASS/FAIL/NOT_RUN/BLOCKED. Store raw private local output only outside tracked artifacts; commit a sanitized allowlisted summary. Link readiness to this specific local run without overwriting historical evidence or claiming deployment/browser/key-rotation/proxy gates PASS.

Postman references consulted for these decisions: [execution and pre-request skip](https://learning.postman.com/docs/tests-and-scripts/write-scripts/postman-sandbox-reference/pm-execution/), [cookie manager and client limitations](https://learning.postman.com/docs/use/send-requests/response-data/cookies/), and [variable scopes/values](https://learning.postman.com/docs/use/send-requests/variables/define-variables/). Record the installed client compatibility during apply; do not assume Runner control flow works for standalone Send.

## Risks / Trade-offs

- [Normal local database receives real writes] → Restrict mutations to manifest-owned entities, isolate operator actions, preserve records and report side effects; no automatic reset or database switch.
- [Environment/admin/catalog/HTTPS prerequisites are absent] → Record the exact missing prerequisite as BLOCKED and complete unaffected artifact work; never bootstrap, weaken security or fabricate PASS.
- [Actor cookie or variable leakage] → Operator jar disabled, serial subject phases, fresh Login on transition, identity assertions and no refresh-token variables.
- [Partial failures leave persisted state] → Halt dependent work, retain owned IDs/commands and use a new run ID later; avoid compensating writes or automatic replay.
- [Postman validation differs from browser enforcement] → Limit claims to observed HTTP/cookie contracts; leave real browser and deployment readiness separate.
- [Collection drifts from evolving APIs] → Offline checks use the existing independent 40-operation inventory and source/spec-linked scenarios; report mismatches for separate changes.

## Migration Plan

No application rollout or schema migration. A later explicit apply creates the collection, template, checks and runbook, validates them offline, then exercises the documented bounded local scenarios with available services/private inputs. Missing execution access or prerequisites leave live tasks pending with recorded blockers, not completed by static validation. Keep sibling repositories unchanged.

Removing the artifacts reverses the tooling addition, but does not reverse accepted API writes. Already ended sessions remain ended; persisted audit/outbox/history remain intact. Existing database contents and normal backend configuration are never restored from a test snapshot or downgraded.

12 November 2026 Login-only authorization: the user explicitly approved running the existing grpc-auth docs/sql/session-lifecycle/01_session_generation.sql against the same normal local database to resolve the missing sessions.auth_version column. The reviewed migration committed with UPDATE 0 and no source/config/dependency edits. Postman CLI then passed only LIVE-00.01 and LIVE-00.02 (200/SS Login; 2 requests, 2 assertions, exit 0). Me/catalogs and all later requests remain unexecuted by user scope; full live tasks remain open. This named migration is an exception to earlier no-migration language, not permission for other migrations or SQL writes.
