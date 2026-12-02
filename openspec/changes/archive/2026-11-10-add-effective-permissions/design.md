# Design

## Context

See `proposal.md` for motivation and `specs/effective-permissions/spec.md` for the external behavior. This design is needed because two authorization policies share a response contract and cross HTTP composition, shared SDK construction, metadata and browser policy.

Observed planning baseline, 10 November 2026:

- `go.mod` already pins `github.com/siti-nabila/api-contracts v0.0.0-20261023084653-d32fd5c1bab4`. Its generated UserService contains both methods and `GetEffectivePermissionsResponse`; no generation or dependency update is needed.
- The generated payload comments distinguish descriptive inactive-target contributions and informational entity version. Backend source/docs inspected read-only in sibling `grpc-auth`: `docs/effective-permission-api.md`, `internal/features/user/effective_permissions.go`, `internal/handler/effective_permissions.go`, `internal/repositories/domain/effective_permissions.go`, `internal/features/common/authorization.go` and main `effective-permission-reads` spec. They confirm `strings.TrimSpace`, lowercase application syntax, self without administrative permission, target exact `iam.user.read` plus service IAM namespace, backend snapshots and sorted contributing-role union.
- Existing REST `internal/auth/authenticator.go` authenticates through Me; `principal_mapping.go` exposes identity/restriction/exact grants. Users detail and relationship usecases demonstrate authorization before semantic validation and one business RPC. `me-profile` and `user-detail` main specs were read in full: Me's one-call map and detail's independent safe resource view remain unchanged.
- `internal/app/routes.go` creates one authenticated `meRoutes` group, shared by auth and users. `users_routes.go` registers resource operations before the legacy admin group. Self resource profile already belongs to users; both new resource reads will belong to users as well. Auth continues to own Register/Login/Me and lifecycle/session behavior.
- Shared Client defaults are installed in `self_session_client.go`; additive constructor chaining currently ends with `NewWithRolePermissionReplacementService`. UserService resource wrappers live in `user_client.go`. Do not widen the existing `Service`, assignment or access interfaces.
- `LifecycleNoStore` currently recognizes neither new path. The existing GET CORS method and header allowlists already suffice; no CORS/configuration change is needed.
- Root `test/features/users/*`, `test/client/authservice`, `test/app`, `test/features/auth/handler` and `test/integration/{users,authservice}` provide runners/scenarios. `test/shared/fixtures/app.go` mirrors production composition; the TLS harness in `test/integration/authservice/test_scenarios/transport.go` registers one UserService with `mocks/server.go` and captures wire method/metadata/dial counts.
- Graphify was consulted before source tracing. Its `built_at_commit` matches HEAD `c17cc070417b4a3bde0eef5bbc66090675bcac67`, but the working tree has substantial uncommitted role/permission work. Graph links were only routing hints; current files and pinned generated messages supplied the decisions above. Preserve those existing edits, archives, main specs and generated output.

## Goals / Non-Goals

**Goals:** Keep self/target call selection explicit, use small users-owned contracts, share only the genuinely identical filter/result logic, and make malformed dependency output fail before any partial response. Reuse one transport and original request lifetime throughout.

**Non-Goals:** No replacement of authentication Me, combined REST-wide database snapshot, policy resolver, access-decision API, persistent/local permission cache, mutation/audit/replay implementation, broad constructor refactor or new service abstraction.

## Decisions

### 1. Own both resource views in users and reuse the existing authenticated router

Add users domain types/validation in `effective_permissions.go` and `effective_permissions_validation.go`, explicit self/target usecases, a handler directly in `internal/features/users/handler/effective_permissions_handler.go`, and a feature gateway under `internal/features/users/gateway/authservice/effective_permissions.go`. Use small consumer-owned domain gateway interfaces, with one implementation sharing the response mapper. No extra `http/` directory or new feature shell is needed.

Add `internal/app/effective_permissions_routes.go` to construct/inject the gateway, usecases and handler. Call it from users composition while the existing `meRoutes` is available and before `RegisterAdminRoutes`:

| REST registration | Local authority | Business RPC |
| --- | --- | --- |
| `meRoutes.Add(GET/HEAD, "/effective-permissions", ...)` | Verified identity, not restricted; no grant | GetMyEffectivePermissions |
| `routes.router.Add(GET/HEAD, "/users/:user_id/effective-permissions", routes.authentication, ...)` | Verified identity, not restricted, exact UserReadPermission | GetUserEffectivePermissions |

Mirror this wiring in the existing shared test app. Self must not add `routes.authentication` inside the already authenticated me group. Target must not register beneath `routes.admin("/users")`. Test exact methods, standard HEAD behavior, and one Me per eligible HTTP request. Public routes remain registered first.

Implementation evidence: Fiber 3.4.0 creates automatic HEAD routes lazily at the end of its HEAD stack. An initial HTTP test found target HEAD reaching the later legacy users admin middleware (403 with only Me). Register GET and HEAD together before that group, with the identical authentication/handler stack. This preserves the specified protected HEAD behavior without changing existing route policies or CORS allowlists.

Alternative: put self in auth and target in users. That splits one user resource and duplicates response/validation ownership. Reusing the existing users resource pattern keeps the implementation smaller while preserving auth's Me ownership.

### 2. Keep actor authorization separate from target and query normalization

Use a small users-owned actor value with UserID, MustChangePassword and exact Permissions. Both usecases check identity/context and restriction first; target additionally checks `UserReadPermission`. Reuse existing users ID parsing/ranges and field-error machinery. Collect authorized target/filter semantic errors together before dispatch; keep request data owned and do not modify query maps/slices. The target raw string must reach semantic validation without a handler-level existence lookup.

The query reader collects all decoded `application_code` values so identical duplicates cannot collapse to one. Normalize one value with `strings.TrimSpace`, then reuse the existing users application-code predicate for nonempty values. Do not reuse catalog parsing wholesale: catalog filters reject blank/whitespace whereas these RPCs explicitly accept and trim them. Validate the normalized 50-byte ASCII limit, with no invented raw cap. Retain EN/ID/ZH field errors, reusing existing invalid-application and repeated-query entries when their messages fit; add a narrowly scoped local entry only if necessary.

Both reads ignore body/unknown queries and unused mutation headers; document that pagination/search/projection/sort inputs have no effect. No body decoding or PeekAll mutation-header validation belongs in these GET handlers. Gateway direct inputs must also be validated before calling the SDK.

Alternative: require a nonblank application filter or infer a default from Me. Both change backend scope semantics. Blank must remain an explicit empty string resolved by configured backend service authority.

### 3. Add a narrow shared UserService seam without disturbing earlier injections

Extend `internal/client/authservice/user_client.go` with `EffectivePermissionsService` containing exactly the two generated methods, guarded Client wrappers and an additive `NewWithEffectivePermissionsService` that composes the current final constructor. Add one Client field and default it from the same generated UserService/transport connection in `self_session_client.go`; preserve every existing constructor signature, error precedence and supplied service.

Follow neighboring wrappers: nil context/request guards, `transport.RequestContext`, deferred cancel, one call, original error identity and nil response guard. Add only required infrastructure dictionary entries. Old constructors must dispatch both new defaults; the new constructor must retain all previous injections, particularly role status/replacement and application access. No second dial or expansion of old mocks is required.

Alternative: widen `Service` or bypass the wrapper with per-request generated clients. The first breaks existing consumers; the second bypasses established guard/lifetime/injection behavior. The narrow additive seam follows current repository conventions without refactoring the long constructor chain.

### 4. Use one explicit mapper and preserve the RPC's descriptive boundary

The gateway receives a verified expected user ID for self correlation but sends no target field on GetMyEffectivePermissions. The target operation sends only path-derived user_id and normalized application_code. Capture original expected target/filter before dispatch, build independent request objects, copy outgoing metadata and delete version/idempotency-key. Neither browser service claims nor actor version enter the payload.

Map both responses to the same four-field users DTO. Validate positive PostgreSQL-range target/source IDs, target match, positive int64 version and supported state. Self additionally expects ACTIVE. Allocate every permission/source slice independently; use the original captured filter when checking returned namespaces. Use `strconv.FormatUint` for exact version strings.

Reject nil entries, missing contributing roles, empty codes, invalid IDs, unsorted/duplicate codes or role IDs, wildcard/non-namespaced permission codes and explicit-filter namespace mismatches. Keep nonempty historical source-role code strings unchanged; do not apply creation-time grammar/limits to stored results. Do not sort, deduplicate, truncate or skip dependency output. Valid nil/empty top-level permissions map to an allocated empty array. Usecases also check expected target and copy nested result slices so injected domain gateways cannot expose shared mutable results.

Example output for an authorized selected target:

```json
{"code":"SS","message":"Effective permissions retrieved successfully.","data":{"user_id":23,"user_status":"SUSPENDED","version":"9007199254740993","permissions":[{"code":"sales.invoice.read","roles":[{"role_id":10,"code":"sales_reader"},{"role_id":12,"code":"sales_reviewer"}]}]}}
```

This is a retained ACTIVE-role view for an inactive account; it does not permit a protected action. Even ACTIVE results are descriptive. Entity version is not a permission-policy version: the same version can accompany changed role-derived permissions. Do not issue ETags, 304 responses, caching or login-required/access-decision fields.

Alternative: derive the response from Me.permissions or assignment/catalog pages. Me has a boolean actor map with no target role-source provenance; multiple page reads also cannot reproduce the backend's authoritative snapshot or service scope.

### 5. Keep backend snapshot, namespace and failure authority intact

The HTTP request performs two independent protected reads: authentication Me, then the selected business RPC. The latter rechecks backend authority and produces its own consistent snapshot. Never promise a single transaction across both calls, compare results to Me's map/version, retry after denial or reconstruct revoked history. Role/mapping/access/scope policy remains backend-owned.

Exercise this boundary with controlled fake/TLS outcomes: allowed unknown/disabled namespace returns empty permissions; disallowed namespace/current-method/IAM/current-user denial stays denied; inactive selected targets retain returned contributions; consecutive responses may change with the same version. These fixtures verify forwarding and safe behavior, not the backend's actual transaction isolation or SQL policy.

Preserve `internal/response` as the only HTTP error mapper. Retain registered errors, localized field details, explicit safe status, unknown-Reason fallback, Retry-After, 499 cancellation and 504 deadline behavior. No global reason-registry expansion, private failure text or empty-success fallback is needed. Request cancellation and wrapper cleanup use the existing transport rather than new timeout machinery.

### 6. Extend early no-store only to the new exact path shapes

Extend `LifecycleNoStore` for exact `/me/effective-permissions` and the two-segment `/users/<target>/effective-permissions` shape under the configured API prefix, retaining current case/trailing-slash rules. Include malformed target segments so early CORS/auth failures receive no-store. Do not match arbitrary descendants or change legacy ListUsers behavior. Set no-store in each standalone handler too.

Existing CORS allows GET and the required headers; preserve its method/header lists. Test allowed GET preflight with zero RPCs, denied/missing Origin cases, bearer absence/cookie-only denial, and zero cookies/tokens on every success/error including self-target. Standard HEAD follows Fiber's existing protected GET handling and does not add a new browser CORS method.

Alternative: broad no-store for all me/users descendants. That changes unrelated routes and obscures exact-route regression coverage; explicit shapes follow neighboring resource policies.

## Verification strategy

All authored tests stay under root `test/` with existing runners/scenarios. Reuse existing user/client/browser/app fixtures and the single TLS UserService registration; add effective-permission scenarios to `test/integration/users` and `test/integration/authservice`. Use barriers or `testing/synctest` for cancellation/concurrency rather than wall-clock sleeps or live services.

| Evidence | Required assertion |
| --- | --- |
| Domain/usecase | Trim/blank/duplicate/query and ID boundaries, safe localized independent errors; exact grant/restriction precedence; one selected gateway call; nested ownership |
| Shared client/gateway | Old/new constructors coexist; nil guards and original errors; correct payload and captured target/filter; metadata copies; precise/malformed result handling; bounded context cleanup |
| HTTP/app/browser | Both exact routes and envelopes; malformed bodies/unused headers ignored; one Me per read; unchanged Me/legacy/public routes; early/standalone/custom-prefix no-store and zero-cookie GET preflight |
| Generated-SDK TLS | Both exact full method names; one verified TLS1.3+ connection; one configured credential/original bearer; safe metadata and stripped preconditions; ended-context zero-wire dispatch; safe denials/errors |
| Mixed concurrent requests | Different self/target/filter/locale/results alongside role replacement/status, assignment/access, catalogs and public flows; exact call counts/order; no result/metadata/browser leakage or races |

Planned Go commands use `GOWORK=off GOCACHE=/tmp/rest-orc-go-cache` so the pinned standalone dependency is verified. Run focused affected suites, then full `rtk go test ./...`, build/vet and race checks of affected users/client/app/auth-browser/integration packages. Run strict OpenSpec validation and diff/format/scope review. No command outcome in this plan is implementation evidence.

## Risks / Trade-offs

- [Exact method or namespace not provisioned for the configured backend service] → Document the two full RPC names and intended namespaces; retain safe backend denials. Target reads also require service IAM namespace independently of filter. Live provisioning/deployment verification is separate work.
- [Two downstream calls can observe different backend snapshots] → Backend rechecks authority in the business read; no REST atomic-snapshot, cancellation-after-revoke or cached-authority promise.
- [Inactive-target contribution view mistaken for access, or entity version used as a cache key] → Include user_status always, document descriptive semantics and version limitations, and use no-store without access-decision fields.
- [Complete unpaginated union exceeds existing transport limits] → Keep existing message limits and fail safely on transport failure; no silent truncation, invented paging or dependency/config change. Actual production cardinality belongs to backend/deployment readiness.
- [Malformed result rejected even if earlier Me succeeded] → Validate the whole result with safe 500 and no fallback; document and test intentional fail-closed output handling.
- [Existing uncommitted role/permission changes drift during apply] → Re-read current source/status and preserve the baseline; limit edits to planned integration points and root tests. Do not overwrite archives/main specs/Graphify output.

## Migration Plan

Implementation is additive and uses existing pinned messages. No database, environment, protobuf or client dependency migration is required. Before a separately authorized deployment, verify the configured service can call `/user.v1.UserService/GetMyEffectivePermissions` and `/user.v1.UserService/GetUserEffectivePermissions` with the intended namespaces; verify IAM authority for target reads. Do not modify backend allowlists or credentials in this change.

Rollback uses the prior application build to remove the two new routes; no stored data or contract rollback is needed. Existing Me and resource operations retain their old shapes/policies. Actual backend snapshot/persistence, provisioning and deployment behavior is not established by local fake/TLS tests or artifact validation.
