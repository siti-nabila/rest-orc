# Local live IAM system acceptance evidence

Observed on **12 November 2026, Asia/Jakarta (UTC+07:00)**. This record distinguishes delivered artifacts, local setup and actual Postman HTTP results. **Latest ordered CLI run `ac3ca7dd209a`: all LIVE-00–09 passed, 91 requests / 91 assertions, exit 0.** The selected IAM profile covers 35 operations; five remain explicitly OUT_OF_SCOPE. Earlier failed runs remain recorded below. DEP-01 and separate browser/deployment guarantees remain open. See the [runbook and operation matrix](iam-live-acceptance.md) and [readiness gates](iam-rest-readiness.md).

## Source and target identity

- REST HEAD: `c17cc070417b4a3bde0eef5bbc66090675bcac67` plus the pre-existing working tree and these acceptance-only revisions. HEAD alone does not identify the working tree.
- Backend HEAD: `dbbd1e31736251943df5ba6e051ebe3734650b4c`; current source runs through the existing workspace without source/dependency edits. The earlier standalone build limitation (`profilev1.Profile.CountryCode` absent from its pinned SDK) remains a separate setup observation.
- REST standalone SDK: `v0.0.0-20261023084653-d32fd5c1bab4`; Go `go1.26.2 darwin/arm64`.
- Target alias: existing local User database selected by normal `grpc-auth/env.yaml`. No alternate database, reset, migration, seed or SQL write was performed in this continuation.
- Current client: **Postman CLI 1.75.0**, with MCP Postman for artifact inspection/synchronization. The user explicitly requested CLI-only execution; earlier desktop 12.33.4 observations below are historical. No Apps operation was used for the latest OpenSpec continuation.
- Processes restarted from current source: grpc-auth on loopback 9090, REST on 8080 and the existing RSA-certificate HTTPS helper on loopback 8444. The frontend Origin remains the configured `https://localhost:8443`.
- Normal backend caller configuration contains all **36 required business methods**, plus historical TesRPC (37 entries); the required-method comparison found no missing grant. Configuration was not broadened in this continuation.

## Earlier prerequisite work and credential handling

On 11 November, the user authorized missing private configuration, service startup, bootstrap registration and then the account-43-only SQL activation/admin assignment/password replacement. The earlier registration returned 200/SS, ID 43/PENDING; the subsequent authorized bootstrap recorded ACTIVE/version 2. These setup actions do not prove API activation, authorization or Login. Current unrestricted authority still requires a successful Login/Me.

The previous populated-environment import unexpectedly shared initial password values. Those values were made local-only and the bootstrap password replaced through the separately authorized SQL. The existing CA was trusted in Postman only; macOS trust and TLS verification were not weakened. HTTPS with the older Ed25519 proxy failed in desktop, while the existing RSA certificate succeeded.

This continuation imported only the revised nonsecret collection. The existing bootstrap password was read privately from its local credential document and synchronized into Postman's masked local value; it was not changed in the backend. Runtime manual_state remains masked/local-only. No service credential, signing secret, raw token, raw Set-Cookie or private configuration is included here.

## Accepted scope revision

The user explicitly selected **application `iam` and permission `iam.user.read`**, accepting adjusted IAM system scenarios. The revised collection has **91 visible requests covering 35 primary operations**. Five operations are OUT_OF_SCOPE: role information/status/permission mutations and user-role grant/revoke. The matrix still lists all 40 operations with these exclusions.

IAM custom-role creation returned **409/SAP**; owned-user IAM application grant/revoke returned **409/AASP** in the latest successful run. An exact catalog-discovered iam.member role remained a read-only reference. No existing role was mutated and no administrative permission was granted to an acceptance subject.

Profile update on a run-owned subject provides exact replay, changed-input conflict and stale-Version probes. Operator evaluation expects ALLOWED for iam.user.read; ordinary subject evaluation expects PERMISSION_MISSING before and after rejected system-access changes. Audit correlates USER_PROFILE_UPDATED on the owned user. Positive business-application permission/access transitions are outside this profile.

## Desktop observations

| Check | Status | Actual result |
| --- | --- | --- |
| Initial desktop/Runner pre-request compatibility | FAIL, corrected in artifacts | Original script parsed an empty SDK body on GET as JSON. The bounded ten-request Runner stopped at LIVE-00.01 with no HTTP response and zero assertions. A deterministic empty-body regression reproduced the failure. Resolution now applies only to raw-mode bodies; subsequent desktop liveness passed. |
| Revised collection import and selectors | PASS | `rest-orc local IAM system acceptance` visibly imported; local selectors show iam / iam.user.read. The older business collection remains in the workspace as history and is not the active IAM profile. |
| LIVE-00.01 manual Send | PASS | GET `https://localhost:8444/livez` → **200 OK**, **1/1 assertion**, “Network connection secure”. This proves REST liveness and desktop script compatibility, not downstream readiness. |
| Initial operator Login before local credential synchronization | FAIL | Actual desktop response **401 Unauthorized**; no successful operator identity was captured. The private local password was then synchronized and a fresh run initialized. |
| Current LIVE-00.02 manual Send | FAIL / BLOCKED | Expected 200/SS; actual **503 / DU**, public description **Dependency unavailable.**, response time 97 ms, HTTPS secure, **0/1 assertion**. The guard halted the run. All three local listeners remained alive. The exact failing backend dependency has not been established. |
| LIVE-00.03 and subsequent requests | BLOCKED / NOT_RUN | Operator Login did not pass, so Me, catalogs and dependent mutations were not dispatched. No assertion or credential was bypassed. |

No complete revised Collection Runner journey passed. The earlier bounded Runner attempt and the successful revised manual liveness are separate observations; they must not be combined into a Runner PASS.

## Earlier blocked run and effects

- Run ID: `75337711d8ab`; initialized **12 November 2026 at 09:47:24+07:00** (`2026-11-12T02:47:24.134Z`).
- Selectors: iam / iam.user.read; manual-mode cursor 1; halted at operator Login.
- Manifest contains **zero owned acceptance users, roles and sessions**. No acceptance subject registration, activation, profile update, role/access change, password change or session revocation was executed.
- No successful operator session was returned. Failed Login may produce normal backend security-audit records; the HTTP result and empty manifest do not establish database rollback or absence of every side effect.
- Existing bootstrap account 43 and earlier provisioning files are retained. There is no cleanup or restoration.

## Scenario execution status

| Scenario | Status | Actual evidence / blocker |
| --- | --- | --- |
| LIVE-00 | PASS | Latest ordered CLI run: liveness, operator Login and Me all passed. Earlier failures remain history. |
| LIVE-01 | PASS | All seven user/catalog/options reads passed. |
| LIVE-02 | PASS | All 14 registration/activation/profile/readback/replay/conflict/stale-Version requests passed on owned subject 53. |
| LIVE-03 | PASS | All nine restricted-account/password/revoked-session/fresh-Login requests passed on owned subject 54. |
| LIVE-04 | PASS | IAM CreateRole rejected 409/SAP; existing IAM member role read unchanged. Earlier 502/crash remains historical. |
| LIVE-05 | PASS | Both protected access changes rejected 409/AASP; user Version unchanged; effective reads and PERMISSION_MISSING/ALLOWED evaluations passed. |
| LIVE-06 | PASS | All 19 requests passed, covering six management operations and terminal-token denial with fresh Logins between phases. |
| LIVE-07 | PASS | All 14 cookie/CSRF/refresh/logout requests and their cookie/security/proof assertions passed. |
| LIVE-08 | PASS | All eight exact bearer/Origin/input/permission cases passed; profile replay/conflict/stale cases passed within LIVE-02. |
| LIVE-09 | PASS | Operator query returned correlated USER_PROFILE_UPDATED audit records for owned subject 53. |

## Offline verification

- **Historical verification: 26 deterministic embedded-script cases passed** with Node, without network. Includes desktop empty GET bodies, fixed IAM selectors, exact protection outcomes, read-only role references, owned targets, immutable profile replay, exact large IDs/Versions, failed responses and no credential logging. That standalone harness has since been removed under the Go-only project requirement; current Go checks inspect static collection guards, and script execution must be verified through Postman.
- Five HTTPS-helper checks passed without sockets.
- Focused artifact/contract suites: `GOWORK=off GOCACHE=/tmp/rest-orc-go-cache rtk go test ./test/integration/iam_acceptance_artifacts/... ./test/integration/iam_contracts/...` → **52 tests / 4 packages passed**.
- Full suite with the same environment: `rtk go test ./...` → **5,960 tests / 170 packages passed**. `rtk go build ./...` and `rtk go vet ./...` passed. These are offline checks, not live acceptance.
- `openspec validate add-live-iam-acceptance --strict` passed with deliberate skip_specs. No application or dependency code changed in this continuation; unrelated working-tree changes were preserved.

## Evidence limits and remaining work

PENDING Login 401/LF, profile replay/conflict/stale-Version outcomes and denied-IAM-revoke Version equality all passed live. The earlier Login 503/DU prerequisite was resolved by the separately approved migration recorded below.

The earlier HPACK crash was fixed separately in the shared transport and verified offline; the latest full live run then passed the formerly crashing operation and all 91 requests without panic. A later validation-label assertion error was corrected against the existing field-error contract, with bounded privacy regressions retained below. Historical failures are not rewritten as passes. CLI-only execution replaces new Apps observations under the user's explicit instruction.

Local HTTP observations cannot independently certify SQL/outbox atomicity, concurrency/last-admin invariants, browser CORS/SameSite/HttpOnly enforcement, FE token storage/refresh coordination, production topology, credential/key rotation or deployment rollback. DEP-01 and historical readiness gates remain open.

## Login-only continuation with Postman plugin

The user subsequently requested testing only until Login succeeds. The connected Postman MCP toolset could retrieve the existing IAM collection, but its actual current tool list did not expose runCollection or a localhost request sender. No cloud monitor, tunnel, shared credential or full collection execution was created. Local Postman CLI reused only LIVE-00.01 and LIVE-00.02 with the existing collection scripts/private inputs, verified CA, one iteration and cloud report events disabled.

- Pre-migration bounded CLI run: **2 requests, 2 assertions, 1 passed / 1 failed, exit 1**; liveness 200 and Login **503/DU**, 72 ms. No later operation was included.
- A preliminary sandboxed CLI attempt could not access the native Keychain (SecItemCopyMatching -50); the normal local execution above completed after the required local execution permission. This client failure is separate from the backend 503.
- A read-only transaction against the selected existing local database confirmed account 43 is ACTIVE/version 2/auth_version 2 and unrestricted; there are **zero sessions**. It also confirmed **public.sessions.auth_version is absent**. The current backend Session model writes that column on Login, and session verification reads it; this is a concrete schema/code mismatch. No credential/hash or private connection value was included in the output.
- Existing backend migration `docs/sql/session-lifecycle/01_session_generation.sql` adds the nullable bigint generation column plus its positive-generation CHECK constraint, and backfills only active, unrevoked sessions. Read-only impact: **0 sessions to backfill**, 0 invalid account generations. It locks auth/sessions while executing. No migration was run before explicit approval; the earlier acceptance no-migration boundary requires a separate user decision.

At that point Login remained blocked pending approval. No production source, dependency or security setting was changed.

## Approved prerequisite and successful Login-only result

The user explicitly approved executing the existing `grpc-auth/docs/sql/session-lifecycle/01_session_generation.sql` on the same local database and retesting only through Login. The reviewed file hash was checked before execution. The existing migration completed in one transaction with a five-second lock timeout and thirty-second statement timeout: BEGIN, LOCK TABLE, two ALTER TABLE statements, **UPDATE 0**, COMMIT. It added nullable `sessions.auth_version bigint` plus `sessions_auth_version_ck`; no existing session required backfill. No schema/source file was edited, and no service restart was needed. This is a named user-approved exception to the earlier no-migration rule.

Observed completion: **2026-11-12T10:05:01+07:00** (Asia/Jakarta).

| Request | Actual HTTP / code | Assertions | Time |
| --- | --- | --- | --- |
| LIVE-00.01 GET /livez | 200 / liveness OK | PASS | 53 ms |
| LIVE-00.02 POST /api/v1/users/login | **200 / SS** | **PASS** | **64 ms** |

**Postman CLI result: 2 requests, 2 assertions, 2 passed, 0 failed, exit 0; duration 6.1 seconds.** The bounded local collection reused the saved requests and inherited scripts. Login assertions checked the exact public session JSON shape, Bearer token type/nonempty token and session ID, future/ordered expiries, unrestricted flag, no-store response, and Secure/HttpOnly/SameSite/path/host-only cookie attributes. Tokens, cookie values and credentials are not included in this report. HTTPS used the existing trusted CA with verification enabled; report events were disabled.

The plugin was used to retrieve the existing IAM collection. Its connected toolset did not expose a local execution operation; actual HTTP execution was by the installed **local Postman CLI**, not a hosted MCP run or a new desktop observation.

The user requested stopping at Login, so **Me and all subsequent scenarios were not sent**. A normal operator Login session was issued; no acceptance subject, role/assignment/access modification, password change, or session revocation was performed. The successful Login-only check supersedes the earlier Login blocker; it does not complete LIVE-00 authority/catalog checks, tasks 5.1–5.3, full IAM acceptance, browser verification or DEP-01.

## LIVE-00.03 and LIVE-01 continuation

The user requested LIVE-00.03 and all of LIVE-01 via Postman CLI, then syncing the tested collection/configuration into Postman Apps. Stopped services were restarted with the same existing configuration. A fresh liveness/Login was included to establish isolated run state; no LIVE-02 or later request was included.

The first bounded run reached Me with 200/SS but its assertion failed because the collection incorrectly required Cache-Control: no-store on Me. The [Me contract](../openspec/specs/me-profile/spec.md), [handler](../internal/features/auth/handler/auth_handler.go) and [route policy](../internal/features/auth/handler/browser_policy.go) do not require/set that header for GET Me. The lifecycle specification requires it for its designated endpoints; catalog specs retain their own no-store requirements. The Me metadata was corrected consistently without changing production behavior or removing lifecycle/catalog checks. A deterministic regression case reproduces Me without the optional header and still rejects a catalog response missing its required no-store header.

Latest CLI completion: **2026-11-12T10:27:05+07:00**.

| Step | Request | Actual HTTP / code | Assertion | Time |
| --- | --- | --- | --- | --- |
| LIVE-00.01 | Liveness | 200 / OK body | PASS | 52 ms |
| LIVE-00.02 | Operator Login | 200 / SS | PASS | 46 ms |
| LIVE-00.03 | Operator Me | 200 / SS | PASS | 10 ms |
| LIVE-01.01 | Legacy admin user list | 200 / SS | PASS | 24 ms |
| LIVE-01.02 | Application catalog | 200 / SS | PASS | 18 ms |
| LIVE-01.03 | Application options | 200 / SS | PASS | 12 ms |
| LIVE-01.04 | Permission catalog | 200 / SS | PASS | 17 ms |
| LIVE-01.05 | Permission options | 200 / SS | PASS | 13 ms |
| LIVE-01.06 | IAM system role catalog | 200 / SS | PASS | 15 ms |
| LIVE-01.07 | IAM system role options | 200 / SS | PASS | 14 ms |

**10 requests, 10 assertions passed, 0 failures, exit 0; 30.4 seconds**, one sequential iteration with 3000 ms delay, verified existing CA, redirects disabled and report events disabled. Operator Me verified ACTIVE, unrestricted, exact required IAM permissions and legacy role code 2. Catalog assertions verified pagination, iam / iam.user.read membership and the exact ACTIVE system iam.member role as a read-only reference. These are real REST → grpc-auth observations, not mocked checks. Two successful operator Logins occurred across the failed first attempt and successful rerun; no operator session was revoked. No acceptance subject, role or access mutation was performed.

### Postman Apps synchronization

- Used the plugin to update the existing collection **rest-orc local IAM system acceptance**, UID `27927102-60e648af-0a21-46dc-993c-289f11bef8d6`. No duplicate collection was created. Only the collection's public step metadata/cache expectations and result description were patched; unrelated requests remained intact.
- API readback confirmed 10 folders / 91 requests, unchanged folder/request IDs, and both acceptance_steps and required_permissions present. During readback the PATCH endpoint was observed to replace the complete variables array; the complete original two-variable set was restored and verified before completion.
- A comparison confirmed that all ten tested requests, selected step metadata, inherited scripts and required_permissions match the synced collection. The remaining requests are present but **not claimed PASS**.
- Native Postman Apps Overview visibly displayed the updated verification note. The previously displayed desktop Me result is historical; this continuation executed the new tests in CLI, not desktop Send.
- No application environment value was changed. The existing local app environment remains base_url=https://localhost:8444, origin=https://localhost:8443, selectors iam / iam.user.read and manual mode. CLI used a separate private runner-mode file with fresh transient state. No populated private environment was imported into Cloud, and no credentials, tokens, cookie values or runtime captures were synced.

Task 5.1 is now complete. Tasks 5.2 and 5.3 remain open; LIVE-02 onward was outside this request. The earlier no-migration boundary and its explicitly approved session-generation exception are unchanged.

## CLI-only OpenSpec continuation — 12 November 2026

The user subsequently authorized continuing the remaining OpenSpec acceptance tasks through **Postman CLI only**, using MCP Postman for collection inspection and synchronization. No Postman Apps or GUI actions were used in this continuation. The connected MCP toolset has no local request executor; the installed Postman CLI 1.75.0 sends the actual HTTPS requests. Private inputs and response logs stay local, outside distributable artifacts, with cloud report events disabled.

The existing grpc-auth/REST/HTTPS processes were reused on 9090/8080/8444. Target/source identities and the existing 37-entry caller configuration above were rechecked. Normal database selection, TLS verification and caller grants were preserved. No SQL, migration, seed, cleanup, sibling source or production behavior changes were made.

### First ordered attempt: halted assertion, retained effects

- Run `6904ccad00fd`, **21:51:18–21:52:48+07:00**: **17 requests, 17 assertions, 16 passed / 1 failed, CLI exit 1**. LIVE-00, LIVE-01 and LIVE-02.01–06 passed, including the expected PENDING Login rejection **401/LF**.
- LIVE-02.07 self-profile PATCH returned **200**, but its assertion incorrectly required `Cache-Control: no-store`. The existing self-profile spec and handler do not require that header. Only this collection metadata expectation was corrected, matching the earlier Me correction; lifecycle/target-profile/catalog cache assertions and all status/body/identity/Version assertions remain intact. The correction was synchronized and read back through MCP while preserving both collection variables and request IDs.
- Registered subject **44** was activated and its self-profile write succeeded. Its last captured Version before that write was 2; that capture is not claimed as its final persisted Version. One subject session was captured, no role was created, and later scenarios were not dispatched. User 44 and normal backend records remain; its successful mutation was not resent.
- A fresh run uses a new run ID and newly owned accounts. The first attempt remains a failed acceptance result. A correction to the private log parser restored its full 17-step report without sending any HTTP request.

### Second ordered attempt: session-code assertion corrected

- Run `9c4f90cb187b`, **22:00:09–22:02:33+07:00**: **31 requests, 31 assertions, 30 passed / 1 failed, CLI exit 1**. All LIVE-02 checks passed, including exact replay 200/SS, changed-input conflict 409/IC and stale-Version conflict 409/VC. LIVE-03.01–06 passed, including the run-owned restricted account's password change and cookie deletion.
- LIVE-03.07 correctly returned HTTP 401 after the password change, but its public-code assertion expected generic UA. The backend's existing `auth.ErrInvalidSession` catalog specifies **401/SI**; REST's error-mapping contract preserves that structured public code. The collection's eight revoked/invalid-session expectations and descriptions now require exact SI. The missing-Authorization case still requires exact UA. A focused Go check compares these expectations against the existing SDK dictionaries. No error behavior was changed.
- Subjects **45 and 46**, two captured subject sessions and normal history records were retained. Subject 45's profile readback was Version 4. Later folders were not dispatched.
- Independent CLI checks: **4 requests / 8 assertions passed, exit 0**. Login 200/SS and malformed JSON 400 returned real responses despite halted acceptance state and missing acceptance-only password inputs; invalid Authorization returned 401/SI, and missing Authorization returned 401/UA. These custom assertions validate ordinary manual mode without claiming an ordered acceptance PASS.

### Third ordered attempt: service interruption

- Run `c8d92b363236`, **22:05:55–22:08:41+07:00**: **34 requests, 34 assertions, 33 passed / 1 failed, CLI exit 1**. All LIVE-00–03 requests passed, including revoked-session **401/SI**, fresh Login and unrestricted Me after the password change.
- LIVE-04.01 returned **502 Bad Gateway**, instead of the required **409/SAP**. Execution halted; the remaining 57 requests were not dispatched. Both REST and HTTPS-helper processes were subsequently confirmed absent while grpc-auth remained listening on 9090. This identifies a service interruption, but the original process exit cause is not established; no original crash log was available. Do not reinterpret 502 as the expected IAM protection result.
- Subjects **47 and 48** and three captured subject sessions were retained. No role ID was captured. After rebuilding/restarting only REST and the existing HTTPS helper through normal `make all`, an independent read-only review passed **7 requests / 7 assertions, exit 0**: owned users 44/45/46/47/48 were ACTIVE, unrestricted, at Versions **3/4/3/4/3**, respectively. The complete IAM role catalog had no `iam.e2e_c8d92b363236` entry. This readback does not prove the failed request reached the role RPC or establish SQL atomicity.
- The failed command remains recorded and is not resent. A later acceptance run uses another unique run ID and newly owned subjects after this explicit service recovery and effects review. Private service output is captured for any new failure.

### Latest ordered attempt: reproducible HPACK crash

- Run **`4616e63f1e48`**, **22:13:03–22:15:48+07:00**: **34 requests / 34 assertions, 33 passed / 1 failed, CLI exit 1**. The latest canonical metadata was used with real local HTTPS, verified CA, no redirects, one iteration, a 3000 ms request delay and an additional 12000 ms before each new Login/Refresh. There were no automatic retries, parallel iterations or background business requests.
- LIVE-00–03 passed on subjects **49 and 50**. LIVE-04.01 again returned **502** and its response contained no public application code. The remaining **57 requests** were not dispatched, including LIVE-04.04 and all LIVE-05–09 requests.
- Captured REST stderr identifies the direct failure: **`panic: id (26) <= evictCount (40)`**, in `golang.org/x/net/http2/hpack.(*headerFieldTable).idToIndex`, through `(*Encoder).WriteField` and `google.golang.org/grpc/internal/transport.(*loopyWriter).writeHeader`. Installed versions were x/net **v0.56.0**, gRPC **v1.83.0**, Go **1.26.2**. The local helper then reported child exit status 2 and stopped. This establishes a runtime header-encoding crash; its underlying cause and remedy have not been established, and the stack alone does not justify a dependency upgrade or a production code change.
- The current source was rebuilt by the existing `make all` before this attempt. Reproduction after that rebuild rules out treating a simple restart as a demonstrated fix. Graphify was consulted for client routing; current constructors were checked directly. No production, dependency or generated Graphify file was edited.
- Manifest: owned users **49/50**, three captured subject sessions, zero captured role IDs; subject profile Version 4, restricted account's last pre-password Version capture 2. Persisted Versions are established separately by the read-only review, not inferred from these older captures.
- Final independent review after restoring only the existing REST/proxy commands: **9 requests / 9 assertions passed, exit 0** (operator Login, seven owned-user GETs and complete IAM role catalog). Users **44/45/46/47/48/49/50** remained ACTIVE and unrestricted at Versions **3/4/3/4/3/4/3**. Neither attempted role code was present. Across the four ordered attempts, **seven users and nine distinct subject sessions were captured**; this is a historical capture count, not a count of currently active sessions. Login also creates normal operator sessions. No owned account/session/history record was cleaned up or restored.
- Tasks **5.2 and 5.3 remain unchecked (19/21 complete)**. LIVE-02 and LIVE-03 are observed PASS, but protection, full session lifecycle and audit requirements remain incomplete. No sync/archive, deployment or DEP-01 PASS is claimed.

### Current artifact verification and confidentiality

- Focused artifact/contract checks: **51 tests / 4 packages passed**. The full default suite passed **5,973 tests / 174 packages** after the cache/session-code corrections. The suite remains offline; it does not run this live journey. Go build and vet also passed. `openspec validate add-live-iam-acceptance --strict` passed with deliberate skip_specs; these results do not replace live assertions.
- MCP updated only public collection expectations/descriptions in the existing **rest-orc local IAM system acceptance**, UID `27927102-60e648af-0a21-46dc-993c-289f11bef8d6`. Readback verified both variables, the eight exact SI expectations, unchanged missing-credential UA and the self-profile cache correction. Eight matching request descriptions were patched. The user-created extra ad-hoc liveness item remains untouched; it is excluded from the canonical 91-request CLI run.
- No application environment was edited or imported. Runner-mode overrides, credentials, cookie values, tokens and populated environments remain private. Temporary orchestration helpers are Go files outside the repository; no Python or standalone JavaScript file was added. Client instrumentation emits only step/status/code and owned-ID/count/Version allowlists.

## Subsequent user-reported panic: transport fix

The user supplied another matching HPACK panic (`id (102) <= evictCount (121)`). This follow-up diagnosis/fix is separate from the acceptance-only artifact work above; its offline checks do not upgrade any failed live outcome.

- Root cause reproduced deterministically with real Fiber request headers and the installed HPACK encoder, without network, real credentials or database access. Header strings forwarded into outgoing gRPC metadata aliased reusable Fiber request buffers. HPACK retained them in its connection-level table after the RPC; later header-buffer reuse changed indexed string contents and broke eviction lookups.
- Before the fix, the metadata ownership check failed and the HPACK regression reproduced **`panic: id (1) <= evictCount (1)`**. After the fix, both passed. The tests intentionally overwrite the header storage through Fiber/fasthttp, without introducing unsafe code or timing/pool assumptions.
- `internal/client/grpcclient/client.go` now clones outgoing metadata keys and every value in `RequestContext`, including appended/multiple metadata values, before deriving the timed RPC context. Shared auth SDK wrappers all pass through this boundary. Existing parent context, cancellation, deadlines, metadata content, caller credentials and TLS policies are preserved. No dependency, sibling, environment or API-contract change was made.
- Verification: focused transport/auth/integration suites **1,294 tests / 11 packages passed**; full suite **5,975 / 174 passed**; focused race checks **1,279 / 7 passed**; build and vet passed. Authored regression scenarios are under `test/client/grpcclient/test_scenarios/metadata_lifetime.go`.
- The running REST binary must be rebuilt/restarted with normal `make all` to load the fix. No Postman live run, new owned account, SQL operation or migration was performed during this fix. Tasks 5.2/5.3 remain open until a new explicit ordered live run establishes the remaining outcomes.

## Post-fix CLI rerun — 12 November 2026

The user explicitly requested rerunning the failed tests. grpc-auth was started through its existing Go workspace and normal configuration; only the earlier task-started REST/proxy pair was restarted through normal `make all` so it used the metadata-copy fix. No configuration, caller grant, dependency, migration, seed or database target changed. REST source/SDK identities above remain applicable with the documented working-tree fix. SHA-256: transport source `96edf7af091b62ba59c29112fcd0fdf9196e1b6c748dbabb7d9b9a0fa150042f`, rebuilt REST binary `9cfff28e56d0304f33126c01ee32ec7b902becddbfaae54e7ddd61bb4c4af606`.

MCP retrieval found two stale public metadata entries: PENDING Login still expected 403/FB, and the denied IAM revoke lacked its final Version equality check. MCP acknowledged updating both against the canonical local collection and preserving the complete two-variable array. Full immediate cloud readback stalled and was stopped; local execution was not blocked on that read. The already-retrieved inherited scripts and the acknowledged metadata patch matched local source before HTTP execution. No environment/credential upload or Apps operation occurred.

### First post-fix attempt: runtime passed, validation assertion halted

- Run **`07102eabf200`**, **22:43:04–22:50:55+07:00**: **87 requests / 87 assertions, 86 passed / 1 failed, CLI exit 1**. LIVE-00–07 passed completely, including the formerly crashing LIVE-04.01 **409/SAP**, unchanged IAM member read, protected application grant/revoke **409/AASP**, unchanged user Version, subject PERMISSION_MISSING/operator ALLOWED, all six session-management operations, cookie attributes, CSRF/refresh rotation and both logout modes. No HPACK panic occurred.
- LIVE-08.01–04 passed. LIVE-08.05 returned the expected **400/BR**, but the old raw-JSON privacy regex classified the public validation label `errors.password` as a secret field. This was an assertion error: the API contract permits field-specific message arrays. The remaining four requests (LIVE-08.06–08 and LIVE-09.01) were not dispatched.
- The collection now inspects JSON recursively. Only password/current_password/new_password labels directly in the errors object of HTTP 400, with message arrays, receive the validation exception. Private fields elsewhere, refresh/hash/service/CSRF secrets and known passwords echoed in those messages are still rejected. This changes no application behavior. MCP acknowledged syncing the two inherited scripts with their existing script IDs.
- A bounded Postman CLI regression passed **1 actual invalid-input HTTP request and 7 assertions, exit 0**. Six additional script assertions exercise the same extracted canonical privacy function with safe synthetic cases: validation labels accepted; secret data fields, nested refresh credentials, refresh validation labels, echoed password values and a success-body validation exception rejected. These are script-regression cases, not six extra live API calls. No account was created by this bounded check.
- Manifest retained users **51/52**, ten distinct captured subject sessions and zero roles. Independent manual-mode review passed **6 requests / 6 assertions, exit 0**: both users ACTIVE/unrestricted, Versions **6/3**; subject 51 had **8 sessions, all REVOKED**, restricted user 52 had **2 sessions, 1 ACTIVE / 1 REVOKED**. The complete IAM catalog had no `iam.e2e_07102eabf200` role. Operator Login creates a normal operator session. No cleanup occurred.
- Focused artifact/contract checks passed **51 tests / 4 packages**, and the full offline suite passed **5,975 / 174** after the assertion correction. The failed ordered run is retained; another ordered attempt uses a new run ID and newly owned accounts.

### Complete post-fix ordered run

- Run **`ac3ca7dd209a`**, **22:56:16–23:04:31+07:00**: **91 requests / 91 assertions passed, zero failures, Postman CLI exit 0**, elapsed **8m15s** (CLI internal duration is recorded in the private log). One sequential iteration, 3000 ms request delay, additional 12000 ms before new Login/Refresh, verified existing HTTPS CA, redirects/report events disabled. No automatic retry or hidden business request was used.
- The same real local REST → TLS grpc-auth → normal local database path served every operation. All 35 selected operations were exercised; five excluded operations, browser enforcement, backend old-refresh replay/concurrency/SQL atomicity and deployment/rotation gates remain outside this proof. Both previously blocked assertions passed with their exact outcomes: LIVE-04.01 **409/SAP** and LIVE-08.05 **400/BR**. No REST panic occurred during the run.
- Manifest: owned subject **53**, restricted account **54**, **11 distinct captured subject sessions**, zero created/captured role IDs. Profile readback and target-wide revocation captured subject Version **6**. The restricted account's captured Version 2 predates its password change; the final readback establishes its current Version separately. Normal operator Login sessions and backend history/audit/outbox/idempotency effects persist; no cleanup or SQL was issued.
- A subsequent full MCP readback succeeded: both collection variables were present, PENDING Login required **401/LF**, the denied-access Version equality check was retained, and both inherited script bodies matched local source including the corrected privacy function. Earlier readback delay did not require using Apps or uploading a populated environment.
- Independent manual-mode CLI review then passed **7 requests / 7 assertions, exit 0**: users **53/54** ACTIVE and unrestricted at Versions **6/3**; subject 53 had **9 sessions (1 ACTIVE / 8 REVOKED)**, restricted account 54 **2 sessions (1 ACTIVE / 1 REVOKED)**. The complete IAM catalog had no `iam.e2e_ac3ca7dd209a` role. One audit row correlated actor 43, action USER_PROFILE_UPDATED, target user 53 and the run's time range; before/after safe snapshots were present, versions/IDs remained positive decimal strings, nullable metadata fields remained present, and snapshot keys stayed within the documented safe projection. No raw audit payload or session identifier is published here.
- Tasks **5.2 and 5.3 are complete: 21/21 OpenSpec tasks checked**. This retry session created and retained four owned users **51–54** across its failed and successful runs, with **21 distinct captured subject sessions** across those runs; counts describe captures, not a count of all currently active sessions. Earlier owned users 44–50 and their normal records remain retained. No automatic cleanup or baseline restoration was performed.
- The existing MCP collection description was updated with the 91/91 PASS and independent 7/7 review, then read back with the same name and collection ID. Canonical local description matches. No duplicate collection, Apps interaction, populated environment import or secret upload was used. REST, HTTPS helper and grpc-auth remained listening after verification.
