# IAM REST local acceptance evidence

Scope: docs/tests-only `finalize-iam-rest-mvp`; no production behavior, main spec, dependency, environment template, transport limit, prior archive, Graphify or sibling change. This document separates local controlled acceptance from actual consumer/deployment readiness. See [API reference](iam-rest-api.md) and [readiness gates](iam-rest-readiness.md). Backend DEP-01 remains BLOCKED/not PASS.

## Identity and evidence levels

- Baseline HEAD: `c17cc070417b4a3bde0eef5bbc66090675bcac67` plus existing uncommitted feature increments. HEAD alone does not identify the tested tree.
- Pinned SDK: `github.com/siti-nabila/api-contracts v0.0.0-20261023084653-d32fd5c1bab4`; nine generated services / 37 methods, 36 business methods mapped, diagnostic TesRPC intentionally excluded.
- Apply baseline captured SHA-256 per path for 792 existing nonignored tracked/untracked files before editing. Final scope/hash results and public source identity are recorded below. Private env/config/credentials are not evidence inputs.
- Historical prior apply: 5,888 full-suite tests / 166 packages and 4,386 affected race tests / 38 packages. These counts are not finalization results. New execution records below replace them for this change.
- Graphify consulted before dependency tracing; substantial uncommitted changes require current source verification. Generated graph is preserved, not treated as a runtime oracle.

Levels: production app route inventory tests exercise actual composition (zero-RPC liveness initializes Fiber); descriptor checks use the pinned generated service descriptors; feature suites use fake SDKs; authservice journeys run HTTP → handler/usecase/gateway/shared client → generated SDK → TLS1.3 bufconn with finite scripted responses. None implements a backend identity store, SQL transaction, permission resolver or actual deployed browser/service.

## Operation traceability

The [40-row operation inventory and per-operation source/spec/TLS references](iam-rest-api.md#operation-inventory) provide stable IDs for every business/local/derived operation. [Explicit expectations](../test/shared/fixtures/iam_inventory.go) are independent of route discovery. [Production inventory scenario](../test/app/test_scenarios/iam_inventory.go) checks every exact method/path and duplicate, plus HEAD for all GET and separate /livez. Existing app scenarios preserve public-before-admin ordering, auth failures and zero-RPC preflight. [Descriptor/docs reconciliation scenarios](../test/integration/iam_contracts/test_scenarios/contracts.go) require all nine pinned services, the sole diagnostic exclusion, 36 unique business RPCs, 40 operations, documentation cells, source/spec/scenario paths, links and JSON examples.

Every documented operation has an established-contract disposition through those main-spec/source/scenario links. ListUsers' extra numeric local role gate and backend iam.user.read remain deliberate legacy behavior; it is not normalized to permission-only reads. Derived catalog options reuse ListRoles/ListApplications/ListPermissions. CSRF is local and does not authenticate/extend a session. HEAD and OPTIONS are not extra business RPC capabilities.

## Connected acceptance traceability

All five named scenarios are registered in [the existing authservice runner's scenario list](../test/integration/authservice/test_scenarios/credentials.go). [The finite protocol helper](../test/integration/authservice/test_scenarios/iam_journey.go) compares exact generated requests/full methods, original selected bearer/proof, copied parent request ID/locale/credential/technical metadata, bounded deadlines/TLS, exact per-HTTP-step call budgets, single dial and cleanup. It never generates a version/key or performs an undeclared retry/refetch. Safe bodies exclude configured credentials/passwords/private backend details; designated access JSON is intentional.

| Workflow ID / test name | Operations and response-to-request handoff | References / evidence limits |
| --- | --- | --- |
| IAM-WF-REG / iam registration activation and fresh login journey | register ID → denied pre-activation login → operator target/version → status activation with Version/key/reason → fresh login/cookies; public and operator identities distinct | [scenario](../test/integration/authservice/test_scenarios/iam_registration.go), [lifecycle](../openspec/specs/auth-session-lifecycle/spec.md), [status](../openspec/specs/user-status-management/spec.md). Backend denial/session replies are scripted; no actual registration/activation transaction proof. |
| IAM-WF-RESTRICT / iam admin-created restricted user password and fresh login journey | admin PENDING create ID/version → activation → restricted login token/Me → profile/evaluation/management rejection → password login_required cleanup → old bearer backend denial → fresh unrestricted login | [scenario](../test/integration/authservice/test_scenarios/iam_registration.go), [creation](../openspec/specs/admin-user-creation/spec.md), [password](../openspec/specs/my-password-change/spec.md). Does not claim public Register forces restriction, password hashing/persistence or real token revocation. |
| IAM-WF-POLICY / iam policy grant evaluation disable revoke and audit journey | app/permission option values → create role ID/version → final mapping → target ID/version → compound app grant → assignments/access/effective views → true evaluation → role disable → fresh false with same user_version → whole-app revoke → correlated safe audit | [scenario](../test/integration/authservice/test_scenarios/iam_policy.go), [access](../openspec/specs/user-application-access/spec.md), [mapping](../openspec/specs/role-permission-replacement/spec.md), [effective](../openspec/specs/effective-permissions/spec.md), [evaluation](../openspec/specs/access-evaluation/spec.md), [audit](../openspec/specs/audit-log-reads/spec.md). No backend union/eligibility/audit database emulation or persistence claim. |
| IAM-WF-BROWSER / iam browser login rotation denial and logout journey | HTTP login refresh cookie/access → bootstrap proof → rotation → old proof rejected locally → backend reuse/revocation denial with no browser effects → bearer/cookie Logout → protected denial | [scenario](../test/integration/authservice/test_scenarios/iam_browser.go), [existing HTTP lifecycle](../test/integration/auth/test_scenarios/session_flow.go), [lifecycle spec](../openspec/specs/auth-session-lifecycle/spec.md). Real HTTP cookie values are reused inside controlled tests, not a real browser/FE proof. |
| IAM-WF-STOP / iam failed intermediate step preserves stop boundary | operator target/version read → local validation/profile no-op/missing exact or either AND grant half/stale version/key conflict/current authority/dependency/rate/canceled/deadline boundary; no subsequent dispatch | [scenario](../test/integration/authservice/test_scenarios/iam_failures.go), [target profile](../openspec/specs/user-profile-update/spec.md), [errors](../openspec/specs/http-error-mapping/spec.md). Stale-version/key conflicts use the pinned user error encoder and require exact VC/IC codes; rate/dependency variants also preserve structured fields and Retry-After. These replies do not prove actual retained idempotency storage. |

Existing per-feature authservice `*_errors.go`, `*_context.go`, `*_concurrent.go` and business scenarios remain detailed malformed-success, locale/Retry-After, expiry, conflict, metadata/context/concurrency and resource-cleanup evidence. Root feature integration suites verify isolated local parsing/guard/no-op outcomes. Connected scripts fill the handoff gap without duplicating all pairwise scenarios.

## Findings and dispositions

| ID | Observed versus established contract | Classification / consumer impact | Owner / disposition |
| --- | --- | --- | --- |
| IAM-F-01 | README opening inventory omitted implemented management/catalog/effective/audit/evaluation capabilities; experiment note claimed business error mapping unfinished | Documentation staleness; consumer could infer endpoints unavailable | REST maintainer: corrected opening/navigation and linked consolidated matrix; runtime unchanged. |
| IAM-F-02 | 23 October validation guide mixed future proposals, stale handler/http path, older ASCII/date rules and unexposed GetStatuses/filter-options with implemented APIs | Historical planning ambiguity; wrong route/validation assumptions | REST maintainer: explicit historical banner/current reconciliation table; main specs/current API reference govern; unexposed routes remain unexposed. |
| IAM-F-03 | Legacy ListUsers role gate differs from newer permission-only reads; unknown auth fields such as confirm_password remain ignored under approved REST contract | Established compatibility boundary, not an escalation: caller privilege claims cannot grant authority | REST/backend maintainers: preserve numeric role 2 + downstream iam.user.read; no added endpoint/normalization/credential field. Backend broad acceptance prose must not override the specific approved REST input contract. |
| IAM-F-04 | No REST trusted-IP sanitizer or forwarded-IP path; backend permits missing trusted IP via verified-service-ID fallback | External readiness/ownership gap; actual per-end-user limiter/proxy trust unproven | Platform/security/backend: IAM-PROXY BLOCKED; no forwarding/trust behavior added. |
| IAM-F-05 | Early test/docs drafts assumed only four HEAD routes, ACTIVE admin-create, role-update empty no-op/mandatory key and generic password/date limits or a self-profile Version precondition | Authoring fixture/document mistakes caught during reconciliation, not runtime/spec conflicts | REST maintainer: corrected to initialized Fiber HEAD inventory, PENDING+activation, role-update nonempty selection/optional key, 6–50 credential bounds, unversioned self-profile, and exact audit instants without invented max window. Focused reruns recorded below. |
| IAM-F-06 | Local scripted backend/TLS success cannot establish actual SQL/permission state, caller grants, FE readiness or DEP-01 | Evidence limitation; an overall live-MVP PASS would be unsupported | Release/FE/backend/platform owners: external gates remain NOT_RUN/BLOCKED; no deployment/provisioning approval inferred. |

No unresolved material local runtime/main-spec contradiction was identified in this reconciliation. This is limited to reviewed source/contracts and automated checks; it is not target-environment certification. Any newly identified behavior mismatch requires a separate scoped decision and must not be waived by this document.

## Execution record

Final execution and scope results follow. Checks absent from this record remain NOT_RUN for this change. Earlier focused authoring failures were fixture/document expectation mistakes (IAM-F-05), preserved here as context; no production correction was used to make them pass.

### Final observed results — 2026-11-10T21:47:26+07:00 (Asia/Jakarta)

Go: `go1.26.2 darwin/arm64`. All Go checks ran with `GOWORK=off GOCACHE=/tmp/rest-orc-go-cache` and RTK; numbers below are RTK-reported tests including subtests, not distinct business requirements. The timestamp records this result observation, not an invented per-command start time.

| Check actually executed | Observed result |
| --- | --- |
| `rtk go test ./test/app/... ./test/integration/...` | PASS — 3,943 tests / 25 packages. |
| `rtk go test ./...` | PASS — 5,953 tests / 168 packages. |
| `rtk go build ./...` | PASS — exit 0. |
| `rtk go vet ./...` | PASS — exit 0. |
| `rtk go test -race ./test/integration/... ./test/app/...` | PASS — 3,943 tests / 25 packages; no race reported. |
| `openspec validate finalize-iam-rest-mvp --strict` | PASS — skip_specs true, no behavior deltas. |
| `openspec validate --specs --strict --no-interactive` | PASS — 25 specs, 0 failures; existing long-requirement informational suggestions only. |

Standalone source identity: HEAD above plus SHA-256 `d65d24d8e9ef36e87ebdccf86bec2a33c99893b06b08d055eca53108bbd1a8fc` over 612 public Go/module files, including all current test/production Go files. Reproduce by listing nonignored tracked/untracked `.go` files under cmd/internal/pkg/test plus go.mod/go.sum, sorting paths, concatenating `path + NUL + lowercase SHA256(file bytes) + LF`, then SHA256 of that UTF-8 manifest. Documentation/evidence/tracking are outside this source digest to avoid a self-referential result. This is a working-tree identity, not a commit/release tag.

Scope review: 5 existing files edited (README, historical validation guide, two scenario registries and this change's task tracking); 13 new files (three docs and ten root-test files). Of 792 baseline files, 787 are byte-identical; inverse-edit hashes verify the prior content of the five intentionally edited files is preserved apart from scoped edits. Production/dependencies/environment template/4 KiB limits/25 main specs/prior archives/Graphify are untouched. Every new Go file lives under root test/. Main spec sync/archive was not run.

No Docker, live backend/browser/database, actual credential/config inspection, provisioning, Git mutation, sibling edit or deployment was performed. IAM-LOCAL is complete for this recorded source/check scope. All unobserved external readiness rows remain NOT_RUN/BLOCKED and DEP-01 remains unmodified/not PASS.

Final quality review: task-owned/new diffs and links/examples reviewed; gofmt, scoped trailing-whitespace check and `git diff --check` passed. `rtk git status --short` preserved the pre-existing working tree. No delta specs were created; all planning artifacts and 14 apply tasks are complete. The change is ready for a separate archive request.
