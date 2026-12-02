# Design

## Context

See proposal.md for motivation and specs/access-evaluation/spec.md for the observable contract. A design is needed for the new generated-service seam, authoritative self decision, malformed-success validation and existing authentication/composition boundaries.

Observed baseline on 10 November 2026:

- `go.mod` pins `api-contracts v0.0.0-20261023084653-d32fd5c1bab4`. Its authorization/v1 service has one EvaluateAccess method; request fields are application_code and permission_code. Response fields are allowed, enum reason, uint64 user_id, sid, uint64 user_version and Timestamp evaluated_at. Reason values are UNSPECIFIED=0, ALLOWED=1, PERMISSION_MISSING=2, APPLICATION_INACTIVE=3 and APPLICATION_ACCESS_REQUIRED=4. No dependency/publication step is needed.
- Read-only backend inspection covered `docs/evaluate-access-api.md`, `docs/service-authentication.md`, `docs/me-access-snapshot.md`, `internal/handler/authorization.go`, `internal/features/authorization/evaluate.go`, `internal/repositories/domain/{access_evaluation.go,role_inputs.go}` and `pkg/types/authorization.go`. Current source confirms normalization/grammar, exact namespace checks before application lookup, one primary evaluation snapshot, session recheck, ordered business decisions and safe errors. Documentation's earlier method count/version is historical; the pinned messages and current source govern this plan.
- Existing effective-permission specs were read in full and remain descriptive. The shared http-error-mapping spec was read in full and needs no changes. Neither capability already exposes EvaluateAccess; this is a new flat `access-evaluation` capability, not a replacement of an existing read.
- `internal/auth.Authenticator` performs one Me, attaches the original bearer to copied outgoing metadata and stores a cloned Principal. Principal has ID/restriction/permission data but no verified session ID. The new feature must not decode JWTs, widen Principal to synthesize a sid, or compare evaluation sid with untrusted input.
- `internal/app/routes.go` creates the authenticated me group once. Current users composition registers self effective permissions on it; explicit GET/HEAD pairs avoid the existing lazy-HEAD middleware-order issue. Other APIs retain their order/grants.
- `internal/client/authservice/audit_client.go` is the latest additive constructor layer. Shared generated defaults originate in `self_session_client.go`; all wrappers reuse RequestContext and the existing connection. Client already serves audit/effective/role/catalog/assignment/access/session flows.
- `LifecycleNoStore` supports normalized exact feature paths before CORS/auth, but has no access-evaluation case. Existing CORS GET/header allowlists suffice. The shared HTTP app and TLS bufconn harness already mirror composition and capture exact methods/payloads/metadata/deadlines/dial counts; the harness has no AuthorizationService registration yet.
- Graphify was consulted first for relevant auth/client/app/response nodes and links. built_at_commit equals HEAD `c17cc070417b4a3bde0eef5bbc66090675bcac67`, but the working tree contains substantial uncommitted additions. Current source, not graph freshness alone, supplies these decisions. Preserve generated artifacts and unrelated changes.

User-selected contract: GET `/api/v1/me/access-evaluation` with query selectors; valid true and false decisions both return HTTP 200. Retain the existing 4 KiB HTTP read buffer. Other explicit representation choices below are additions for this new endpoint, consistent with the pinned backend and nearby REST conventions.

## Goals / Non-Goals

**Goals:** Keep the flow traceable: one verified actor → two validated exact selectors → one backend evaluation → one typed complete decision. Validate self correlation and available transport output without implementing current-policy resolution in REST.

**Non-Goals:** No generic authorization middleware for other resource routes, selected-user/bulk evaluation, evaluator cache/ticket, frontend enforcement guarantee, alternate credential path, local audit writer, JWT parsing, backend limiter/storage changes or live provisioning/deployment. Do not refactor unrelated constructor chains or widen existing interfaces.

## Decisions

### 1. Give authorization its own small feature and reuse the authenticated me router

Create `internal/features/authorization/{domain,usecase,handler,gateway/authservice}` as needed. Domain owns Actor (verified ID/restriction), raw multi-value Input, normalized Query, six-field Decision and one EvaluateAccessGateway contract. It imports no Fiber, generated SDK, concrete client or storage. Handler remains directly under handler/ using package handler.

Compose the feature in `internal/app/authorization_routes.go` using the shared Client/Writer and existing meRoutes. Register GET/HEAD together at `/access-evaluation` on that group; do not attach another authentication middleware or put it under legacy users/admin gates. Place the new registration without changing existing feature relative order and mirror it in the shared test app.

Usecase guards nil context, invalid verified actor ID and restriction before ParseQuery. Do not inspect actor permissions or roles: EvaluateAccess answers the selected permission even when Me.permissions is false/missing. Invoke the gateway once with original context, expected self ID and owned normalized selectors. Check returned self correlation at the domain/usecase boundary as well so an injected gateway cannot leak another user. A pure decision-validation helper can be shared within this feature where it avoids inconsistent checks; no mapper/interface framework is warranted.

Alternative: implement evaluation inside users or add a cross-feature policy middleware. The existing users view is descriptive, while evaluation is an independent backend operation; the small feature avoids coupling it to resource management or silently changing other route policies.

### 2. Normalize only the two query fields and make field errors deterministic

Handler collects owned decoded strings with VisitAll for application_code/permission_code, retaining duplicates including encoded key aliases. Unknown query keys and GET bodies remain ignored. The usecase parser works after identity/restriction guards and merges independent field errors via the existing localized field mechanism.

| Rule | Implementation decision |
| --- | --- |
| Required and singleton | Absent, no value, blank after trim or multiple values fail on that field. Never select all namespaces or an IAM default. |
| Normalization | strings.TrimSpace on both values, then grammar and normalized length. No lowercasing, second URL decode or arbitrary raw field cap. Existing HTTP buffer/body limits continue to bound transport input. |
| application_code | ASCII `[a-z][a-z0-9_]*`, normalized length 1–50. |
| permission_code | ASCII `[a-z][a-z0-9_]*([.][a-z][a-z0-9_]*){2,}`, normalized length 1–150. More than three segments remain valid. |
| Correlation | When each format is valid, namespace mismatch is a permission_code error. Invalid application must not mask an independently invalid permission, or create redundant mismatch errors. |
| Unused inputs | Bodies, pagination/search/projection/sort, user/session/namespace claims and Version/Idempotency-Key/conditional-cache headers cannot select or skip the read. |

Reuse generic dictionary messages when their meaning and bounds fit. Add narrow EN/ID/ZH application/permission/namespace messages only if needed; do not alter shared error status/reason registries or other features' rules.

Alternative: accept body input or reuse blank-optional effective-permission parsing. The user selected GET/query; evaluation requires both exact codes and cannot inherit the descriptive read's blank-all-allowed-namespaces semantics.

### 3. Add AuthorizationService to the existing SDK wrapper chain

Create `internal/client/authservice/authorization_client.go` with one-method AccessEvaluationService, guarded EvaluateAccess wrapper and NewWithAccessEvaluationService composed after NewWithAuditLogService. Add one Client field and a generated AuthorizationService default on the same transport in the existing default-construction path. Preserve every previous constructor signature, nil-guard precedence, injected dependency and method seam. No widening of Service, AuditLogService or EffectivePermissionsService.

Wrapper follows existing behavior: nil context/request checks, RequestContext with deferred cancel, one SDK invocation, unchanged request/pointer presence and original dependency error, nil-response guard. Earlier parent/client bounds and generated ended-context zero-wire behavior are tested independently of fake invocation count.

Alternative: use a second connection, expand the main user interface, or introduce a generic client factory. The pinned backend exposes another generated service on the same target; the existing additive pattern handles its lifecycle without new infrastructure or unrelated refactoring.

### 4. Capture minimal payload and project a complete owned decision

Gateway depends on a small consumer-owned EvaluateAccess client. Direct callers receive nil-context/actor/query guards; normalize and validate without mutating the caller. Build a fresh request with only application_code/permission_code. Copy outgoing metadata and remove inherited version/idempotency-key while retaining original bearer, locale/request ID, parent values/cancellation/deadline. No request namespace or browser service claim becomes authority.

Gateway explicitly maps known enum values to public strings ALLOWED, PERMISSION_MISSING, APPLICATION_INACTIVE and APPLICATION_ACCESS_REQUIRED. It checks boolean consistency before projecting the six fields from the spec. Positive user version uses decimal FormatUint after signed BIGINT bounds, user_id stays a checked numeric PG INTEGER matching expected self, sid uses the existing lowercase UUID shape (no new UUID version policy), and evaluated_at uses Timestamp validity/nonzero checks plus UTC RFC3339Nano. No requirement of equal Me/evaluation versions or sid comparison is invented; backend owns the verified session. No local age/future-clock heuristic or current-state lookup is needed.

Example success (false is successful evaluation):

```json
{"code":"SS","message":"Access evaluated successfully.","data":{"allowed":false,"reason":"PERMISSION_MISSING","user_id":17,"sid":"abcdefab-abcd-abcd-abcd-abcdefabcdef","user_version":"9007199254740993","evaluated_at":"2026-11-10T08:09:10.123456789Z"}}
```

Nil/unknown/contradictory/mismatched/malformed success returns common internal-error identity with no partial decision. Never normalize malformed sid, fabricate time/version, coerce false/true, fallback to Me/effective permissions or refetch. Fields are value scalars, so explicit projection naturally owns the result; metadata/request/response mutation and concurrency tests prove the boundary without unnecessary deep-copy abstractions.

Alternative: marshal generated messages or use enum.String(). That couples the REST contract to enum prefixes/unknown numeric behavior; explicit mapping provides stable reasons and a checkable failure for unsupported additions.

### 5. Preserve backend decision precedence, namespace policy and fresh snapshots

Provisioning documentation requires existing service credentials allowed for Me and exact `/authorization.v1.AuthorizationService/EvaluateAccess`, plus each intended application namespace. Business-only callers need no blanket IAM namespace. REST forwards the selected namespace; it does not hold or expand a caller namespace policy locally.

The backend orders allowed namespace → application existence/state → business application access → exact effective permission. Unknown allowed application returns PERMISSION_MISSING; DISABLED returns APPLICATION_INACTIVE; absent/revoked business access returns APPLICATION_ACCESS_REQUIRED; only a passing exact permission returns ALLOWED. HTTP 200 means evaluation succeeded, not that a protected action was granted by REST. Credential/method/namespace/restriction/dependency/rate errors remain existing safe error responses.

Every read repeats Me and EvaluateAccess afresh. A same user_version can accompany changed decisions, so do not add ETag/304, response replay, policy version arithmetic or automatic retry. Me/evaluation snapshots are independent. Backend owns primary snapshot/session recheck/contribution resolution and any failure-attempt audit; REST adds no audit call for denial. Documentation must say an in-flight result is not a cross-service commit fence or reusable access ticket, and resource-owning services still enforce their rules.

Alternative: answer from Me.permissions or pre-read catalogs. That loses decision reasons/current session/namespace semantics and would create a second policy resolver with additional RPCs.

### 6. Extend only the exact browser/cache path and existing evidence harnesses

Add normalized `<apiPrefix>/me/access-evaluation` to LifecycleNoStore before CORS/auth and set no-store in the standalone handler. Reuse existing exact Origin validation, GET preflight and header/method allowlists; add no mandatory Origin/CSRF or cookie operations. Explicit HEAD has the same protected read stack. Leave unrelated descendants and legacy ListUsers cache policy alone.

Keep the 4 KiB HTTP read buffer and existing message/time/body limits. Long encoded input can fail at transport decoding before locale/no-store/handler; document the distinction rather than widening configuration or promising application envelopes there.

New tests live under root `test/features/authorization/{domain,usecase,gateway/authservice,handler}` and `test/integration/authorization`, with existing runners/scenarios. Extend client/app/auth-browser scenarios and add one generated AuthorizationService mock registration to the existing TLS bufconn harness. Small shared fixtures can serve DTO/HTTP/TLS/malformed cases, always freshly allocated. Preserve earlier server registrations, dial/lifecycle accounting and constructor injection tests.

Acceptance uses deterministic barriers/synctest: all decisions and precedence, query boundaries/duplicates/single decoding, Me-map disagreement, namespace/current denial, safe malformed response, locale/errors/Retry-After, original metadata and bounded/ended contexts, successive same-version changes, GET/HEAD/no aliases and mixed concurrent old/new operations. Fake/TLS tests prove orchestration/wire behavior; they do not verify backend real SQL snapshot isolation, actual caller provisioning, admission counters/failure-audit writes or deployment readiness.

## Risks / Trade-offs

- [A false decision mistaken for HTTP authorization failure] → Keep valid decisions at 200 and actual errors in the existing safe error envelope; document and test all reason/boolean pairs.
- [A descriptive Me grant or user_version reused as a policy cache] → Always call EvaluateAccess, test disagreement/same-version changes, ignore preconditions and document point-in-time semantics.
- [Self/session/version mismatch or unknown enums leak a forged decision] → Validate complete safe output and expected self with no repairs/fallback; preserve version precision and backend session ownership.
- [Required service method/namespace not provisioned] → Preserve safe denials and document exact prerequisites; no credential/configuration/provisioning edits in this change.
- [Encoded whitespace/headers exceed HTTP budget] → Keep 4 KiB transport limits, validate normalized fields only after decoding and distinguish transport rejection from application error guarantees.
- [Generated constructor/test growth disrupts old injections or connection reuse] → Follow the latest additive constructor, test all previous defaults/injections and use one existing TLS connection.
- [Working-tree or evidence drift] → Inspect git status/current source during apply, preserve unrelated files/main specs/archives/Graphify, and report actual local checks separately from backend/live readiness.

## Migration Plan

No database, environment, protobuf or dependency migration is required. After a later explicit apply, run focused/full tests, build/vet/race, strict OpenSpec validation and scoped diff checks. A separately authorized rollout must verify actual Me/EvaluateAccess method and intended namespace provisioning on the configured caller; no live deployment work is part of this plan.

Rollback uses the prior REST build to remove the new endpoint. There is no new REST persisted decision state to migrate or repair. Syncing main specs and archiving remain separate requests after implementation and local evidence are complete.
