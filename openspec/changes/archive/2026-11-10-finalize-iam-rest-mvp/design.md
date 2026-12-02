# Design

## Context

See proposal.md for motivation. This is a cross-feature documentation/test handoff, so a design is useful even though `.openspec.yaml` skips delta specs. All 25 existing main specs remain unchanged and authoritative; no new public behavior is specified here.

Read-only findings on 10 November 2026:

- `openspec list --specs` reports 25 capabilities and no active prior change. Auth/session, user/status/profile, roles/mapping, catalogs, assignments/application access, effective permissions, audit and evaluation increments have archived planning artifacts. The last apply reported 5,888 full-suite tests / 166 packages and 4,386 affected race tests / 38 packages; these are historical results, not fresh finalization checks.
- Pinned `api-contracts v0.0.0-20261023084653-d32fd5c1bab4` declares 37 RPCs in nine services. Current reusable authservice clients call 36 business methods; TesRPC alone is unwrapped. Handler inspection finds 40 primary IAM registrations when explicit GET/HEAD pairs count once: 36 business-RPC operations, three derived catalog options and local CSRF bootstrap. `/livez`, implicit/explicit HEAD and CORS OPTIONS need separate accounting, not inflated business-RPC totals.
- `internal/app/routes.go`, feature route files and `internal/features/*/handler` define actual route order. Auth public URLs remain under users, the shared me router authenticates once, and ListUsers deliberately retains a local numeric admin-role gate in addition to downstream iam.user.read. Exact grants for other management operations are separate; role names and descriptive Me/effective views are not substitutes.
- Root test/integration already has feature HTTP suites and a nine-service generated-SDK TLS bufconn harness in `test/integration/authservice/test_scenarios/transport.go`. It records method, metadata, request, TLS version, deadline and dial count. Shared fixtures construct the HTTP pipeline; existing scenario registration, secure config/certificates, fixed SessionNow, synctest and cleanup can support connected scripts without production hooks or another server.
- Existing session_flow.go already drives login/bootstrap/refresh/logout with real HTTP cookie/CSRF transport; role/status/replacement, assignment/access, audit/evaluation and mixed-concurrency tests cover isolated outcomes. Missing evidence is a named connected handoff across these operations, not another exhaustive copy of all pairwise tests.
- README's opening implementation inventory and experiment notes lag its newer feature sections. `docs/grpc-auth-validation-rules.md` still labels implemented routes as future work, references handler/http, and includes proposals such as GetStatuses with no registered endpoint. A proposed option/filter/status feature is not implemented merely because catalogs exist. Preserve historical decisions while clearly separating current behavior, stale prose and unimplemented proposals.
- Read-only backend inspection of `docs/grpc-auth-mvp-spec.md` (RPC matrix and DEP-01), `docs/foundation-activation-readiness.md` and feature API documents confirms the mandatory actual-consumer/deployment gate is still BLOCKED / not PASS. Older foundation reports with six methods or old versions are historical; current pinned contract/source and feature docs govern reconciliation. No sibling file is edited.
- Current REST source has no trusted client-IP/proxy sanitizer or forwarded-IP transport path. Backend documentation allows missing trusted IP to use verified service-ID fallback; this is not evidence that an actual reverse proxy is correctly configured. README already says no deployed proxy/load balancer is part of the repository.
- Graphify was consulted before tracing app/features/client/test relationships. built_at_commit equals HEAD `c17cc070417b4a3bde0eef5bbc66090675bcac67`, while the working tree contains substantial uncommitted additions. Current source and tests supply the actual findings; Graphify is routing evidence and will not be regenerated.

## Goals / Non-Goals

**Goals:** Produce a checkable route/RPC/contract coverage inventory, useful consumer documentation and a finite set of connected scripted acceptance flows. Report local completion and external readiness independently, with evidence and ownership attached to unresolved items.

**Non-Goals:** No production-code changes, endpoint/permission/response normalization, new status/filter-options API, OpenAPI service/generator, backend policy/database simulator, live network/database probes, frontend implementation, proxy changes, credential provisioning/rotation, schema/admin work, deployment or Git operations. A required runtime fix discovered by this work needs a separately authorized change, not a hidden exception.

## Decisions

### 1. Reconcile three different inventories without making wrapper count a completion claim

Maintain an explicit test-owned table under `test/shared/fixtures/iam_inventory.go` for the current primary HTTP method/path, business full method or local/derived classification, and stable operation identifier. It is a contract expectation, not generated output from the implementation under test. Add a complete production route-inventory scenario under test/app/test_scenarios, initialize Fiber with a zero-RPC liveness request before reading routes, and compare exact non-middleware routes, duplicates and supported HEAD forms. Keep `/livez` and allowed preflight behavior separate from the 40-operation count.

Use existing generated descriptors/full-method constants to reconcile the unique business-method set against the pinned nine-service contract, excluding only TesRPC by an explicit diagnostic disposition. Options map to their existing ListRoles/ListApplications/ListPermissions methods; CSRF maps to no RPC. Me is itself one RPC; ordinary protected operations budget one Me plus one business call. Public register/login, refresh and logout use zero Me; CSRF/preflight/liveness use zero RPC. Local no-op paths can use one Me and zero business mutations. Preserve per-feature exceptions instead of forcing one universal budget.

Publish `docs/iam-rest-api.md` with a stable endpoint-inventory table and grouped contract details. A small root test can check the documented inventory's method/path/full-method cells against the explicit expected table using standard string/JSON facilities as appropriate to the chosen simple table; no general Markdown parser, test framework or generated SDK dependency is added. Independent production inventory and pinned-method checks prevent docs and tests merely agreeing on an invented count.

Alternative: claim completion from 36 wrappers or scrape handler strings as the sole test oracle. Neither proves registered routes, local endpoints, guard ordering or consumer contracts. Reflection/route snapshots plus explicit expected entries make omissions and duplicates reviewable.

### 2. Make the consumer contract matrix precise without changing existing semantics

For every operation, document identity mode, local role/restriction guard, exact backend permission(s)/namespace, path/query/body source, required/optional/ignored Version and Idempotency-Key, local-no-op/replay boundary, success/error data, cookie/cache effects and source/spec/scenario links. Group detailed schemas/examples by owning feature and link current README details where they are already complete; avoid a contradictory second specification.

Preserve observable distinctions: legacy Register fields/message and empty token/PENDING; Login/Refresh designated access-token JSON plus HttpOnly refresh cookie; explicit false/null/empty/sparse values; numeric versus decimal-string IDs/versions/totals per endpoint; page/cursor limits and defaults per feature; Jakarta date-only ListUsers versus precise UTC audit/evaluation instants; field-presence PATCH/local no-op; exact AND grants for app access; descriptive effective permissions versus 200 false evaluation; opaque cursor binding; backend current authority and safe malformed-success failure.

Do not generalize all endpoints to no-store or the same identifier/precondition/query rules. Keep actual legacy cache/role/HEAD/method/error behavior and the existing 4 KiB request-line/header limit, including pre-handler errors with no application-envelope guarantee. Scope/status proposals such as GetStatuses or user-dependent filter options are recorded as not exposed, with references and follow-up ownership; no row fabricates an endpoint.

Correct README's stale opening status/experiment wording and targeted statements in docs/grpc-auth-validation-rules.md. Record discrepancies in a findings section of `docs/iam-rest-evidence.md` with stable ID, source/spec references, observed versus expected behavior, classification, consumer impact, owner role and disposition. Documentation staleness can be corrected here; production/spec conflicts are not silently fixed, asserted correct solely because current code behaves that way, or waived to make tests pass. Material unresolved contradictions block a clean local-acceptance claim and are surfaced for a separate decision.

Alternative: introduce a new OpenAPI/schema generation effort or standardize all feature responses. Markdown reference plus a small inventory consistency check fits this verification increment without dependencies or public migration. A formal generated API artifact can be a separately scoped deliverable later.

### 3. Add connected scripts to the existing HTTP/TLS harness, not a fake backend engine

Add named workflow scenarios in the existing authservice integration test_scenarios and register them in its All(). Reuse newTransport, shared.NewApp, fixtures and the same generated services. Use a finite scripted sequence that validates expected full method, request fields/metadata and selected proof, then returns independently allocated contract-valid responses or encoded backend errors. All authored test code remains under root test/.

The script may track only step index, selected identities, returned versions/cursors/session artifacts and expected transition responses. It must not implement SQL, permission union, backend authentication/issuer validation, transaction/audit/outbox persistence or a production-like identity store. Response bodies from one HTTP step supply IDs/Version/cookies/proofs for the next where the real consumer would do so. Assertions verify the chain and propagation; fixtures alone do not prove backend lifecycle transitions.

| Script | Connected boundary to verify |
| --- | --- |
| Public registration and activation | Public Register returns pending ID and no credentials/cookies; a backend-denied pre-activation Login is preserved; authorized operator gets target/version, activates with required reason/version/key; a subsequent fresh Login returns valid safe session transport. Public and operator identities stay distinct. |
| Admin-created restricted user | Operator CreateUser yields safe target/version with no credential echo; user Login/Me reports restriction; profile/evaluation/management stay locally blocked, ChangePassword remains eligible; login_required success clears cookies, old bearer gets backend denial and a fresh Login establishes the next session. Do not assume public registration itself forces password change. |
| Role/application policy journey | Read catalogs/options and role/user versions, create a business role, replace final permission set, grant application access with selected roles and required AND grants, read assignment/access history and effective self/target views, evaluate true, revoke access/roles or disable role and return a fresh false evaluation, then read safe correlated audit history. Same user_version with changed role policy remains possible; no cached Me grant or false→403 conversion. |
| Browser lifecycle | Reuse actual HTTP Login/bootstrap cookies and bound proof, rotate Refresh, reject old proof against new cookie before RPC, preserve authoritative reuse/revocation error without retry, and confirm bearer/cookie Logout and cookie cleanup. Include a subsequent protected denial; no local JWT verification or actual browser execution claim. |
| Failed intermediate step | Exercise stale Version/idempotency conflict, local validation/no-op, missing exact/AND permission, current authority/dependency/rate error and canceled/deadline contexts at meaningful boundaries. No downstream continuation, synthesized version/grant/session, fallback or automatic retry follows failure. |

At every eligible protected step assert exact Me→business order/count; public/lifecycle/local steps use their own documented budget. Check TLS1.3+, one configured service credential, original user bearer/proof mode, locale/request ID, copied parent metadata, bounded context/cleanup and one reused connection. Preserve errors, Retry-After and success-only cookie effects without logging test secrets. Existing feature/mixed-concurrency suites remain the detailed pairwise/race evidence; add only missing connected assertions rather than reimplement them.

Alternative: build a new live end-to-end stack, run the real sibling backend or simulate its database/resolver. Those require different authorization and evidence; finite scripts provide the requested REST orchestration acceptance within the current isolated test architecture.

### 4. Separate local acceptance from actual consumer readiness in the deliverables

Create `docs/iam-rest-readiness.md` with these columns: gate ID, owner role, current evidence level/status, required target-environment evidence, blocker/next action and reference. Owner labels are responsibilities, not fabricated sign-offs by named people. Use PASS/FAIL/NOT_RUN/BLOCKED explicitly; an unexecuted external gate is not PASS because its checklist exists. The backend's DEP-01 marker/document is not edited.

Required external rows cover actual compatible REST/backend/contract version set; CA/hostname/TLS and exact method/namespace acceptance; credential expiry/rotation/key/HMAC readiness; immutable environment/browser-secret consistency and Origin/site topology; trusted client-IP/proxy sanitization or documented verified-service fallback pending the correct ownership decision; real FE in-memory access storage, credentials include, CSRF bootstrap and single-flight refresh across tabs, no blind mutation replay and login-again handling; actual schema/minimum ACTIVE admin; backend SQL/transaction/admission/failure-audit/retention evidence; and release/rollback/cutover sign-off.

No actual config, tokens, environment, database or browser/network target is accessed to fill these rows during this change. Existing source/fake/TLS evidence can populate the local column; current external deployment gates stay NOT_RUN/BLOCKED until separately authorized and observed. Source findings such as absence of an IP sanitizer are explicit handoff items, not permission to add a trust policy or forwarding headers.

Create `docs/iam-rest-evidence.md` to map operation/workflow IDs to named tests, source/spec/doc references and actual commands/results. Record current date/time with timezone, HEAD plus an appropriate public working-tree identity, pinned contract/Go versions, local test scope and unresolved findings. Do not dump secrets, private config, credentials, JWTs, cookies or sensitive metadata into evidence; clearly separate test-only fixture behavior from actual environment verification. Historical counts are labeled baseline until fresh checks run.

Local completion means the planned docs/inventory/scripts are delivered, required local checks pass, and findings/readiness are honestly classified. It does not mean all MVP_REQUIRED backend/live gates or DEP-01 passed. An unresolved local contract conflict is reported, not hidden behind an external checklist.

Alternative: one global MVP-ready checkbox. It would conflate controlled orchestration evidence with target-environment prerequisites and encourage an unsupported deployment claim.

### 5. Verify preservation as a first-class acceptance condition

Before implementation, capture a scoped baseline of production code, dependencies/config templates, existing main specs/archives and generated Graphify files, preserving all unrelated uncommitted work. During apply, allow only docs/README and root test/ changes plus this change's tracking/evidence artifacts. No production hook, runtime error/permission behavior, new configuration, transport limit or sibling/Git mutation is necessary.

Run focused app/integration and document consistency tests, then full standalone tests/build/vet and affected race checks with `GOWORK=off GOCACHE=/tmp/rest-orc-go-cache`. Update actual evidence instead of inheriting prior counts. Validate this skip-specs change and all unchanged specs, check docs links/examples, formatting/diff/whitespace and baseline hashes. No Docker, live service/database, provisioning, sync/archive or deployment runs during apply.

If a check identifies a required runtime/spec change, retain the failing evidence and surface it before expanding scope. Fixing a faulty test fixture or stale documentation to match an established contract is in scope; changing the expected contract or weakening a required assertion is not.

## Risks / Trade-offs

- [A wrapper/route count mistaken for finished behavior] → Independent production route inventory, pinned RPC mapping and named connected acceptance with source/spec links.
- [Scripted replies mistaken for backend enforcement] → Label controlled evidence, use a finite protocol script without policy/database emulation, retain external backend/live gates.
- [Stale prose or older proposals silently expand API scope] → Reconcile to current approved specs and source; mark unexposed proposals and material discrepancies explicitly, without inventing routes or altering runtime.
- [Source and approved contract disagree] → Preserve runtime/specs, record impact/blocker and request a separately scoped decision; no test weakening or unapproved compatibility change.
- [Sensitive material leaks into evidence/examples] → Use inert placeholders and existing test-only fixtures, inspect saved artifacts and never dump real config/credentials or execute curl examples against a target.
- [Finalization interpreted as DEP-01 approval] → Separate local results from owned NOT_RUN/BLOCKED target-environment rows and state the limitation in README/evidence/final report.
- [Large unrelated working tree is overwritten] → Baseline hashes, minimal docs/root-test edits and explicit final scope review; preserve all production/main-spec/archive/generated files.

## Migration Plan

There is no runtime/data/dependency migration. A later explicit apply adds docs/tests, records actual local results and hands off unresolved readiness gates. Actual environment verification, credential/schema/admin work, frontend integration and release/rollback remain separate authorizations; no deployment is triggered by this plan or its completion.

Rollback removes only the finalization docs/tests introduced by this change while preserving unrelated edits; runtime behavior and existing specs never move. Do not reset the working tree or rewrite prior archives. Archive this skip-specs change only after implementation and evidence review, without a main-spec sync.
