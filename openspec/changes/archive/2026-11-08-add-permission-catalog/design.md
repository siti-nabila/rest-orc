# Design

## Context

See [proposal.md](proposal.md) for motivation and [the delta spec](specs/permission-catalog/spec.md) for observable requirements. Design is needed because the change spans a new feature, shared SDK construction, composition, early browser policy and secure-wire tests.

Read-only discovery on 2026-11-08 established:

| Evidence | Observed contract |
| --- | --- |
| `go.mod` and the locally installed `api-contracts@v0.0.0-20261023084653-d32fd5c1bab4` module | The pinned SDK already provides `pb/permission/v1` and ListPermissions; no dependency upgrade is required. |
| SDK `proto/permission/v1/permission.{payload,service}.proto` | One read RPC, request PageQuery plus application_code, response items/meta/next_cursor. PermissionItem has only id/application_id/application_code/code/description. Description is a nonoptional string; there is no status or detail RPC. |
| SDK `proto/role/v1/role.payload.proto`, PermissionSet and ReplaceRolePermissionsRequest | Role permission selection uses string codes, not numeric permission IDs. This change exposes compatible choices without exposing the command. |
| `internal/features/applications/{domain,usecase,handler,gateway/authservice}` and `internal/app/applications_routes.go` | A feature-owned actor/query/page, one authorized list use case, one gateway call and handler-only options conversion are already established. The gateway strips inherited mutation metadata and validates response shape. |
| `internal/client/authservice/{auth_client,self_session_client,application_client}.go` | Reusable generated wrappers share one transport; defaults are installed in the existing constructor chain. Injectable catalog services preserve prior constructor signatures and guards. |
| `internal/features/auth/handler/browser_policy.go`, LifecycleNoStore | Catalog paths must be recognized before CORS/auth to cover early failures and preflight, in addition to handler-level no-store. |
| Root tests under `test/features/applications`, `test/client/authservice`, `test/app`, `test/integration/{applications,authservice}` | Existing scenario runners, fake SDKs, common fixtures and verified TLS bufconn exercise both HTTP and generated SDK calls without live services. |

The actual dependency backend at sibling `../grpc-auth` was inspected read-only. Its `internal/features/catalog/read.go` checks service IAM scope, exact method and current `iam.permission.read`; `internal/handler/catalog.go` forwards application scope and maps the five fields. `internal/repositories/domain/catalog.go` permits exact application filtering and no permission statuses. Unknown valid application filters produce empty pages rather than requiring a preliminary lookup.

The newer `internal/repositories/domain/catalog_search.go` and `docs/catalog-keyword-search.md` explicitly support logical `keyword` with FULL_TEXT_TRIGRAM for PermissionCatalog. The permission document currently contains **permission code only**. An older paragraph in `docs/role-management-api.md` describes the earlier contains/prefix-only behavior; it is superseded for the logical keyword path by current source and dedicated search documentation. Legacy physical-field contains over description remains a separate contract and will not be exposed by this change. No database rollout state is inferred from these source reads.

Graphify was used for initial routing to the existing catalog/client files. Its `built_at_commit` is `0754d27`, older than current `c17cc07`; current source, not graph freshness, grounds these decisions.

## Goals / Non-Goals

**Goals:**

- Keep the feature flow traceable: HTTP adapter → authorized list use case → feature-owned gateway → shared generated client → existing transport.
- Keep domain/HTTP DTOs free of Fiber, protobuf and concrete clients, with handlers directly in `handler/`.
- Make list and options share the same normalized query and one backend page; retain backend authority over scope, cursors and current permissions.
- Preserve constructor compatibility, shared connection lifecycle and established error/browser boundaries.

**Non-Goals:**

- No generic catalog framework, cross-feature page refactor, constructor redesign or new mapper abstraction.
- No role lookup to scope options: consumers pass application_code when desired. The backend of a later role command remains responsible for same-application validation and eligibility.
- No permission status or input-rule validation applied to historical returned text. No local permission cache, database, JWT storage, search fallback or page aggregation.

## Decisions

### 1. Add a permissions-owned feature following the application catalog

Create `internal/features/permissions/domain/{permission.go,query.go}`, `usecase/list.go`, `gateway/authservice/gateway.go` and `handler/permissions_handler.go`. Keep small consumer-owned ListPermissions contracts and the actor's ID/restriction/exact-grant check in the use case, before query validation. Handler reads the existing principal, collects query values while preserving duplicates, forwards request context and uses the shared response writer. It does not authenticate again.

Compose in `internal/app/permissions_routes.go` and call it from `registerFeatureRoutes`. Register literal `/permissions/options` explicitly and `/permissions` as authenticated versioned GETs without an admin group. Existing auth/public-before-protected ordering stays intact. These decisions reuse an existing feature boundary; a shared catalog executor would couple independent query and response policies without a current need.

### 2. Use a bounded query with explicit ordering and backend search

The new domain query supports page/limit/last_id/keyword/application_code with the exact limits and rejection rules in the spec. Reuse nearby validation patterns, including raw-byte checks before whitespace normalization and accumulated localized field errors. Add permissions-owned validation catalog entries in `pkg/dictionary/validation_errors.{go,yaml}` and infrastructure constructor/guard errors in the established dictionary files as required. Do not broaden global downstream error mapping.

Gateway constructs `ListPermissionsRequest{Query: ..., ApplicationCode: ...}` with explicit `Sort{id,DESC}` and no field restriction, which requests the full safe projection. A nonempty normalized keyword uses `Search{Fields:["keyword"], Mode:FULL_TEXT_TRIGRAM}`; no keyword means nil search. Scope is a request field, not caller authority metadata. Present statuses is rejected rather than silently ignored. Request-local data is independently owned.

ID DESC is a proposed REST ordering choice matching application catalog and supported by the backend; the backend's unselected default is ID ASC. Role's timestamp ordering is unsuitable because PermissionItem has no timestamps. Cursors remain opaque and once-decoded, and list/options use an identical query so their cursors remain interchangeable. Backend cursor failures return once without repair or another search mode.

### 3. Keep safe list metadata and make options code-valued

Define feature-owned five-field Permission and eight-field page DTOs; preserve total as int64 through mapping and JSON encoding. Validate required response/meta/entries, positive PostgreSQL-range permission/application IDs, page/limit and nonnegative totals before returning any rows. Allocate fresh item slices, including empty `[]`. Preserve code/application_code/description as returned, including legacy whitespace or non-ASCII; response validation does not impose new-write text rules.

Options are a handler representation of the same list result, with exactly `value` and `label` per item. Proposed REST values and labels are:

```json
{"value":"clm.document.read","label":"clm.document.read - Read documents"}
```

Use code rather than ID because the existing role PermissionSet selects codes. Use exact `code + " - " + description`; an empty description produces `code - ` because no name exists. No application lookup or permission-detail RPC is available or needed. Adding numeric IDs or extra code fields to each option would duplicate the list representation without a consumer requirement. Preserve the page's order, totals, cursor and flags without deduplication or a loop over more pages.

### 4. Extend the shared SDK wrapper without changing existing constructors

Add `internal/client/authservice/permission_client.go` with the small injectable generated-service seam, ListPermissions wrapper and an additive constructor consistent with existing catalog seams. Install `permissionv1.NewPermissionServiceClient(transport.Connection())` among the existing defaults in `NewWithSelfSessionService`; all older constructors must continue to provide working defaults. Add the field to Client and have the additive constructor preserve the current complete dependency chain, including application-access seams, before overriding the permission service.

The wrapper guards nil context/request/response, derives the bounded context through the existing transport and defers cancellation, preserving dependency error identity. Gateway removes inherited `version` and `idempotency-key` from copied outgoing metadata; transport retains original bearer, locale/request ID, one configured service credential and verified TLS. No new connection, credential, env key or SDK method is introduced. A separate PermissionService wrapper uses the existing connection; enlarging unrelated Service interfaces would break existing fakes and consumers.

### 5. Extend early no-store while preserving browser and error behavior

Add only the permission collection/options paths to LifecycleNoStore using its existing path handling, and keep no-store in the standalone handler. This covers preflight, rejected Origin and failed authentication before business dispatch. Existing exact-origin CORS remains authoritative, but bearer reads do not acquire a new Origin/CSRF requirement. There are no cookie writes, credential fallback or token-bearing results.

Read bodies and HTTP Version/Idempotency-Key are unused, including malformed/repeated values. Keep centralized response/error mapping for public status/code, locales and structured fields, unknown-Reason fallback, Retry-After and 499/504. Preserve legacy ListUsers cache behavior and all other paths. Making these reads depend on refresh cookies or mutation preconditions would change the established catalog boundary.

### 6. Verify both HTTP semantics and the generated SDK wire path

Mirror root `test/features/permissions/{domain,usecase,gateway/authservice,handler}` runners/scenarios, add client catalog scenarios/mocks and shared fixtures, and extend app/no-store/browser regressions. Use controlled HTTP fake-SDK integration under `test/integration/permissions` and add PermissionService registration once to the existing TLS bufconn harness under `test/integration/authservice`.

Cover exact one-Me/one-ListPermissions ordering, non-admin read grant and denied/restricted actors; query/unsupported/duplicate boundaries and empty scope results; code-only search request, ID DESC and opaque cursors; exact JSON shapes/labels, empty descriptions and totals above 2^53; malformed successes, ownership and unchanged metadata. Exercise current backend denials, encoded public errors/structured fields/unknown reasons, RetryInfo, deadlines/cancellation, constructor defaults and no cookie effects. A controlled barrier scenario mixes permission reads with current catalog/user/access/assignment/auth routes to detect shared-state leakage; use race verification on those affected packages. No Docker or live database is required.

## Risks / Trade-offs

- [Description text does not match logical keyword] → Document permission-code-only search explicitly; test the exact logical search request and do not fall back to physical fields. Backend may evolve its document separately; REST does not implement document composition.
- [Proposed options identity could be confused with numeric IDs] → Specify code-valued options, demonstrate ID/code separation and tie the choice to the pinned role contract. Labels are display-only.
- [A returned option may not be eligible for a later mutation] → Do not pre-read role/access state or hide catalog entries. Later commands require independent permission, application checks and version/idempotency contracts.
- [IAM allowlist or search projection is unavailable in a deployed backend] → Preserve the backend failure. Confirm deployment readiness separately before rollout; do not silently remove keyword or substitute credentials/modes.
- [Long existing constructor chain] → Add only the seam required for deterministic tests and retain signatures/defaults; do not refactor existing construction during this feature.
- [Mutable data leaks across requests] → Allocate request/response collections, copy metadata and test mixed requests under the race detector.
- [Exact int64 totals exceed JavaScript's safe number range] → Retain the established numeric pagination contract without float conversion; document this existing consumer constraint rather than changing total to a string only here.

## Migration Plan

This proposal changes planning artifacts only. Later implementation is additive in rest-orc, with no env/dependency/persistence migration or sibling edits. A separately authorized rollout must verify that the configured service has Me plus `/permission.v1.PermissionService/ListPermissions` allowlisted in IAM and that the actor has current `iam.permission.read`. Existing backend logical-search deployment readiness must be confirmed before relying on keyword in that environment.

Rollback removes the additive routes/composition and permission wrapper use while retaining all current routes. Reads create no backend permission/role/access data and need no compensating writes. This change does not deploy, provision service/actor grants, migrate search projections or change the backend's current authority checks.
