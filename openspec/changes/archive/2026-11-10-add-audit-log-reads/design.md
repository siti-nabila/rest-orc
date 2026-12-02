# Design

## Context

See `proposal.md` for motivation and `specs/audit-log-reads/spec.md` for external behavior. A design is warranted because the new read crosses feature ownership, a new generated service on the existing connection, historical snapshot presence and 64-bit identities.

Observed baseline on 10 November 2026:

- `go.mod` pins `github.com/siti-nabila/api-contracts v0.0.0-20261023084653-d32fd5c1bab4`; `pb/audit/v1` contains ListAuditLogsRequest/Response, AuditLogFilter, AuditLogItem, AuditSnapshot and the single-method AuditService. AuditSnapshot includes optional country_code at field 13, beyond the older documentation's short field list.
- Read-only sibling inspection covered `grpc-auth/docs/audit-log-api.md`, `internal/handler/audit.go`, `internal/features/audit/read.go`, and `internal/repositories/{domain/audit_read.go,domain/audit_cursor.go,domain/snapshot.go,domain/audit.go,reader/audit.go}`. These confirm zero pagination defaults, TrimSpace then UTF-8/rune/control validation for queries, historical safe-text validation without a control prohibition, timestamp boundaries, cursor ownership, sparse snapshot JSON, authority/snapshot/failure behavior and safe source bounds.
- The REST capability inventory has no audit read. Shared `http-error-mapping` was read in full and requires no modification. Permission catalog is the nearby isolated feature example; current effective-permission routes provide explicit GET/HEAD and one-Me regression patterns. Existing audit production belongs to the backend, not REST.
- `pkg/pagination.Page` uses int32 Total and cannot represent the audit PageMeta int64 total. Catalog features already own int64 page DTOs; use an audit-owned nongeneric page because there is only one representation, without widening shared pagination or introducing another common abstraction.
- The shared authservice Client defaults originate in `self_session_client.go`; the current last additive constructor is NewWithEffectivePermissionsService. Add an AuditService default on that same transport, not a new connection or a wider existing interface.
- `internal/app/routes.go` registers auth, users, roles, applications and permissions. The new collection can be composed independently on the API router. `LifecycleNoStore` has no audit collection case; existing GET CORS methods and headers already suffice.
- `test/shared/fixtures/app.go` mirrors composition, and the verified TLS bufconn harness in `test/integration/authservice/test_scenarios/transport.go` registers services and captures method/metadata/deadline/dial evidence. It currently has no AuditService registration; adding one is a test-harness extension, not a production backend change.
- Graphify was consulted before tracing: built_at_commit equals HEAD `c17cc070417b4a3bde0eef5bbc66090675bcac67`, while the tree contains substantial uncommitted work including effective permissions. Graph links were preliminary routing only; current source supplied the decisions. Preserve baseline code, archives, main specs and generated artifacts.

## Goals / Non-Goals

**Goals:** One simple audit feature with consumer-owned contracts; exact current grant before query semantics; one owned normalized query, one business RPC and one explicit safe historical projection; no accidental loss of BIGINT precision or nullable snapshot presence.

**Non-Goals:** No local audit persistence, audit writer, raw-JSON reconstruction/repair, live actor or target resource resolution, frozen multi-page export, arbitrary search/projection, generic pagination/client refactor or backend provisioning/deployment work.

## Decisions

### 1. Add the audit feature and one independently protected collection

Create `internal/features/audit/{domain,usecase,handler,gateway/authservice}` only as needed, with package handler directly under handler/. Suggested responsibility files are domain audit.go/query.go, usecase/list.go, handler/audit_handler.go and gateway/authservice/gateway.go plus a focused snapshot mapper when it improves readability. Domain owns Actor, raw multi-value query input, typed normalized Query/Filter, page/item/snapshot DTOs and a one-method ListAuditLogsGateway. It must not import Fiber, protobuf, concrete clients or storage.

`internal/app/audit_routes.go` constructs gateway → usecase → handler from the existing Client and Writer. Register GET and HEAD together through the API router with one authentication middleware, independently of the users legacy admin group. Add audit composition after existing feature wiring without changing earlier order. Mirror it in the shared test app.

The endpoint's policy is not an admin-role gate: usecase checks context/verified actor, restriction and exact iam.audit.read before normalizing queries. Historical actor selectors cannot contribute authority. Backend rechecks current actor/method/IAM scope and owns its own snapshot after Me; there is no claimed atomic snapshot across those two RPCs.

Alternative: put logs in users or shared response/middleware. Logs include service actors and heterogeneous targets; a dedicated small feature keeps history rules out of authentication and transport infrastructure. No repository adapter is needed because persistence remains downstream.

### 2. Normalize the minimal query locally and retain backend-only cursor policy

Collect owned string slices with QueryArgs.VisitAll to retain decoded-key/value duplicates. Reuse the existing field-error mechanism and generic errors only where messages fit; otherwise add narrowly scoped audit validation entries in EN/ID/ZH. Keep the raw-input parser separate from nonmutating typed-query validation and direct gateway guards.

| Input family | Implementation choice and rationale |
| --- | --- |
| page/limit | Unsigned ASCII decimal with checked bounds. Omission or zero maps to 1/20 to match this backend RPC; other existing REST endpoints keep their own rules. Typed canonical gateway queries carry effective positive values. |
| actor_user_id | Optional pointer, copied after checked INTEGER parsing. Preserve absence versus present zero rejection; no user lookup. |
| actor_service/action/target strings | TrimSpace, then valid UTF-8/rune limit/no Unicode control. Preserve case and internal text. Validate target_id dependency after both selectors normalize. Do not add a raw cap or catalog/enum constraint. |
| occurred_from/before | Explicit-zone RFC3339 with at most nine fraction digits, checked before time.Parse to avoid its silent truncation of excess precision; validate calendar/offset and UTC Timestamp range. Keep exact nanoseconds in copied UTC time values and enforce from<before. |
| last_id | Preserve decoded bytes without trim, with only the 4096-byte local bound. Backend alone decodes/binds/rejects the cursor. |
| unsupported controls | Reject present fields/sort/search/search_fields/search_mode/keyword, including empty values; ignore other unknown query/body claims and mutation headers. |

User decision during apply: keep the existing 4 KiB Fiber HTTP read buffer. The application/gateway cursor ceiling remains 4096 decoded bytes for backend compatibility, but it is not a promise that every such cursor fits over HTTP. Percent encoding, path, other query values and headers share the request-line/header buffer; a cursor of 4096 encoded-safe characters already exceeds that budget with overhead, and 4096 escaped bytes can require 12288 URL bytes. Do not enlarge the buffer, add configuration or silently truncate the cursor. Oversized HTTP input can be rejected by the transport before locale/auth/no-store/handler execution; application JSON/field-error/no-store guarantees apply only after HTTP decoding succeeds. Test the 4096/4097 semantic boundary in domain/gateway scenarios, shorter escaped cursors through HTTP, and oversized HTTP input with zero RPCs.

Independent semantic failures accumulate before dispatch. Request data is not normalized in place. Build PageQuery with only effective page/limit/last_id: do not copy a catalog adapter's explicit sort, projection or search. Build a separately owned AuditLogFilter with optional actor-user presence, normalized strings and fresh protobuf timestamps. Send no target ID or reader authority from bodies/headers, and never round bounds to stored microseconds; backend owns SQL boundary comparisons.

Alternative: reuse catalog parsing or decode cursor locally. Catalog's keyword/search/sort, 2048-byte cursor and nonzero-present controls do not express the audit contract; implementing backend cursor hashes/encoding would duplicate policy and create compatibility risk.

### 3. Add an AuditService SDK seam on the existing shared connection

Create `internal/client/authservice/audit_client.go` with a one-method AuditLogService interface, ListAuditLogs wrapper and NewWithAuditLogService composing NewWithEffectivePermissionsService. Add one Client field, a generated AuditService default in the existing default-construction path and only needed infrastructure guards. Preserve every old signature, guard order and injection; do not widen Service, EffectivePermissionsService or any catalog interface.

Follow current wrappers: nil context/request checks, RequestContext with deferred cancel, one service call, original dependency error identity and nil-response failure. Older constructors must dispatch the new generated default; the additive constructor must retain auth/profile/session/users/catalog/assignment/access/role/effective-permission injections while using the injected audit seam.

Alternative: dial an audit-specific connection or bypass the wrapper in the gateway. AuditService already shares the configured backend target/security; extra transport would duplicate lifecycle/credential handling without serving a current need.

### 4. Define an explicit historical DTO instead of using generated JSON

Use an audit-owned page preserving int64 Total and int32 pagination metadata. Each item contains all twelve fields named in the spec, with explicit null for nullable actor/metadata/snapshot pointers. Allocate every nested pointer and collection independently, both while mapping protobuf and when the usecase receives an injected domain gateway result.

Audit item ID is a positive signed-BIGINT decimal string; actor_user_id remains a bounded numeric INTEGER. Target_id is historical text and is not coerced into a live resource ID. occurred_at is nonzero/valid UTC RFC3339Nano. No query-based or reader-based actor substitution occurs. Text is preserved under historical schema limits, without new-input trimming or control-character rejection.

Present snapshots use a typed sparse DTO whose omission rules intentionally mirror the backend SafeSnapshot schema, while formatting identity/version values precisely:

| Snapshot values | REST projection |
| --- | --- |
| nil message / present default message | null / {} |
| positive int64 version | Decimal string; zero omitted, negative rejected |
| positive uint64 role_ids/application_id | Decimal strings; arrays preserve order and duplicates; empty array/zero application omitted |
| optional name/description/address/phone/country_code | Independently owned pointers with omitempty: absent omitted, present-empty string retained |
| status/session_id/reason_code and permission_codes | Nondefault values preserved; empty values/arrays omitted |
| no_op | true emitted, default false omitted |

The full uint64 range for snapshot role/application IDs follows the pinned field types and current backend safe-snapshot validator; do not incorrectly apply the actor-user INTEGER bound or narrow via int64. Role ID zero is invalid; application zero is the sparse default. The ordinary resource APIs retain their existing numeric IDs. This new audit representation is documented explicitly.

Protobuf does not carry original presence for nonoptional scalars/repeated fields. A false no_op or an omitted/default scalar cannot be distinguished from an explicit original JSON default; do not manufacture such presence. Optional strings and the enclosing snapshot message do carry usable presence. Preserve country_code field 13 even though the older audit API allowlist summary predates it. Do not add raw JSON, reflection-based copying or an arbitrary map to recover unavailable information.

Apply only backend-safe historical constraints from source: optional string rune limits, nonnegative version, nonzero role IDs, bounded nonblank permission text, canonical lowercase UUID session identifier and bounded uppercase reason code. Preserve old status values, permitted historical control text, duplicate/unsorted selected arrays and non-write-formatted profile text. These are stored snapshots, not create/update requests.

Example showing nil versus empty snapshot and precise BIGINT:

```json
{"code":"SS","message":"Audit logs retrieved successfully.","data":{"items":[{"id":"9007199254740993","actor_user_id":17,"actor_service":"rest-orc","action":"USER_STATUS_CHANGED","target_type":"USER","target_id":"23","safe_before":null,"safe_after":{},"reason":null,"request_id":"audit-demo","trace_id":null,"occurred_at":"2026-11-10T08:09:10.123456Z"}],"total":1,"page":1,"limit":20,"total_pages":1,"has_next":false,"has_prev":false,"next_cursor":""}}
```

Alternative: fixed all-default snapshot fields or direct protojson serialization. The former erases the observable empty-object distinction; the latter couples public output to generated unknown/new fields and default emission policies. A sparse owned DTO makes the chosen contract reviewable and prevents accidental credential/raw-payload exposure.

### 5. Validate complete downstream success without repairing history

Capture an owned normalized query before dispatch, copy outgoing metadata, remove version/idempotency-key and leave parent/bearer/locale/request ID/deadlines intact. Build request timestamps and optional actor pointers independently so a dependency cannot mutate the selected input. The gateway does no scope/existence probes, retry, page loop or resolver.

Validate response/meta existence, ranges and item count; preserve metadata without recalculating totals/pages or imposing page≤total_pages. Require next_cursor only for has_next and bound it without decoding. Validate each item ID/provenance/timestamp/text/snapshot, globally unique audit IDs and strict occurred_at DESC/id DESC order using instants/numeric source IDs, not formatted string sorting. On any malformed success return the existing internal-error identity, no partial page. A legitimate empty page with nonzero total remains valid.

Backend errors for corrupt stored JSON, dependency/finalization, current authority, invalid cursor or quota remain backend errors; REST does not reclassify them as an empty result or repair the storage. Use the existing shared HTTP error mapper only. Explicit status, registered locale, public structured fields, unknown-Reason fallback, Retry-After and cancellation/deadline rules need scenarios, not global registry expansion. Successful reads cause no REST audit writer or mutation. Failed-attempt persistence/admission/retention remain backend-owned.

Alternative: sort/skip malformed rows or normalize snapshots as current write inputs. That conceals corruption, changes backend order/content and can present a partial page as complete history.

### 6. Apply exact-path browser policy and isolate the new registration

Add only the normalized audit collection path to LifecycleNoStore under the supplied API prefix, preserving its case/trailing-slash convention. Set no-store in the standalone handler too. Cover early CORS/auth/query/backend errors and GET preflight with zero RPCs. Do not extend cache matching to audit descendants, change existing CORS method/header allowlists or make Origin/CSRF mandatory. No cookie authentication, Set-Cookie, token response or session effects occur on any audit result.

Register GET/HEAD together with the same stack; current effective-permission work already demonstrated Fiber 3.4's lazy HEAD registration ordering, so use the established explicit pair instead of relying on later generated routes. No detail/options/export/search alias or method-specific mutation handler is added.

Alternative: a broad audit prefix middleware or users-admin group. Either would broaden policy to unrequested paths or impose the wrong grant; exact collection handling is sufficient.

## Verification strategy

Use new `test/features/audit/{domain,usecase,gateway/authservice,handler}` and `test/integration/audit` runners/scenarios, plus existing client/app/auth-browser/TLS runners. Add focused shared fixtures only where multiple layers need the same response/snapshot/malformed cases. Extend the single TLS harness with one AuditService mock registration, not another transport or server lifecycle.

| Evidence | Acceptance focus |
| --- | --- |
| Domain/usecase | Zero/omitted pagination, duplicate decoded keys, exact/rune filters, nanosecond UTC/range rules, cursor bounds, EN/ID/ZH field accumulation; identity/restriction/exact grant before semantics; one call and deep ownership |
| Client/gateway | New/old constructor default/injection compatibility; precise BIGINT/full-uint64 snapshots and sparse presence including country_code; exact minimal query/filter; metadata copying; malformed whole-page failures and cleanup |
| HTTP/app/browser | Unchanged 4 KiB read buffer, escaped cursors within the aggregate budget and oversized-input zero-RPC rejection; GET/HEAD and exact envelope, ignored body/preconditions, safe errors, unknown/combined selectors, bounds/cursor forwarding, absent aliases, no-store on early/standalone/custom-prefix paths and zero-cookie preflight |
| Generated-SDK TLS | Exact AuditService full method/payload/pointer presence/timestamps; one verified TLS1.3+ connection/credential/original bearer; safe metadata, authority/method/IAM denials, bounded/ended contexts and structured/registered/fallback/retry mappings |
| Mixed concurrent requests | Audit actor/service selectors, cursors/bounds, nullable before/after and precise IDs alongside effective reads, role/status/replacement, assignments/access/catalogs and public auth; deterministic barriers and per-request method/order/count/data isolation |

Run planned Go checks with `GOWORK=off GOCACHE=/tmp/rest-orc-go-cache`: focused suites, full tests/build/vet and affected race checks. Use barriers/synctest rather than live services, wall-clock sleeps or Docker. Finish with strict OpenSpec validation and task-owned formatting/diff/whitespace/scope checks. This planning document records no test results.

## Risks / Trade-offs

- [Sparse defaults mistaken for original raw JSON presence] → Document nil message versus present empty object and protobuf default/pointer rules; test explicit empty strings, false omission and no_op=true.
- [Historical uint64 IDs or BIGINT audit IDs lose precision] → Use exact decimal strings, validate each field's own range, and test >2^53/signed-max/unsigned-max values without float or signed narrowing.
- [Cursor reused after filter change or pages interpreted as one export] → Preserve backend validation, document filter reset and fresh per-call snapshots; no local decoding/retry/aggregation.
- [Operator grant or service exact-method/IAM namespace not provisioned] → Retain denials and document prerequisites; actual provisioning/deployment stays separately authorized work.
- [Typed snapshot/message size or history cardinality exceeds current transport limits] → Preserve existing limits and safe errors; no truncation, unrequested config/dependency changes or export promise.
- [Fake/TLS tests overclaimed as backend transaction/retention evidence] → Label orchestration/wire evidence explicitly; actual SQL snapshot isolation, storage safety, retention/admission and deployment require separate backend/live evidence.
- [Uncommitted baseline drift] → Re-read current status/source during apply and preserve unrelated changes, main specs/archives and Graphify output. No sibling or generated code edits.

## Migration Plan

No database/environment/protobuf/dependency migration is needed. A separately authorized rollout must verify the configured service can call `/audit.v1.AuditService/ListAuditLogs` within IAM namespace and that the reader has current exact iam.audit.read. Do not provision credentials/allowlists or alter backend retention here.

Rollback uses the prior application build to remove the new collection; no persisted REST audit state exists to migrate or undo. Existing APIs keep their independent shape/grants. Complete implementation and local evidence first; syncing main specs and archiving remain separate requested workflows.
