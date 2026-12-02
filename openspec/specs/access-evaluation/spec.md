# access-evaluation Specification

## Purpose

Expose a fresh, namespace-scoped backend decision for one exact permission of the verified current user, preserving safe decision metadata and keeping authentication failures, descriptive permission views and resource authorization responsibilities distinct.

## Requirements

### Requirement: Evaluate only verified unrestricted self without an administrative grant

The service SHALL expose GET `/api/v1/me/access-evaluation` for a verified unrestricted bearer actor. An eligible request SHALL perform exactly one Me followed by exactly one `/authorization.v1.AuthorizationService/EvaluateAccess`. No admin role, IAM read/audit/session grant, application-access management grant or presence of the evaluated permission in Me.permissions SHALL be required. Missing/invalid identity SHALL retain the existing safe 401 behavior; restriction SHALL return 403 before semantic query validation and without EvaluateAccess. Transport decoding errors can fail earlier.

Identity SHALL come exclusively from verified request context and the original bearer. Caller-supplied user_id, sid, roles, permissions, service identity or headers/body claims SHALL NOT select another user/session or establish authority. REST SHALL NOT parse JWT claims locally or add current-user/session/catalog/role/access lookups to the existing Me authentication pass. The backend SHALL remain authoritative for current user/session eligibility after Me.

#### Scenario: Non-admin self with no descriptive permission grant

- **WHEN** an unrestricted non-admin bearer has no administrative grants and Me.permissions omits or marks the requested permission false
- **THEN** valid input still executes Me then EvaluateAccess once each and returns the backend decision without local permission-map inference

#### Scenario: Forged identity or restricted caller

- **WHEN** an unverified/restricted caller supplies privileged user/session/role/service claims or malformed selectors
- **THEN** existing identity/restriction handling takes precedence over semantic input and no evaluation or identity substitution occurs

### Requirement: Validate exact required selectors from single-decoded query values

application_code and permission_code SHALL each be required exactly once in the query after one URL decode. Missing, empty, whitespace-only or repeated supported keys, including identical/decoded-key duplicates, SHALL return safe 400 field errors without EvaluateAccess. Both values SHALL use surrounding Unicode whitespace trimming with no case conversion. Normalized application_code SHALL match `^[a-z][a-z0-9_]*$` within 1–50 ASCII bytes. Normalized permission_code SHALL match `^[a-z][a-z0-9_]*([.][a-z][a-z0-9_]*){2,}$` within 1–150 ASCII bytes, and its first segment SHALL equal application_code. Multi-segment resources such as `iam.user.status.update` SHALL remain valid. Wildcards, uppercase, internal whitespace, controls, invalid UTF-8, Unicode code characters and namespace mismatch SHALL fail. Blank application SHALL NOT mean all namespaces or default IAM.

Independent field errors SHALL accumulate and localize EN/ID/ZH without echoing input. When both code formats are independently valid but their namespaces differ, the mismatch SHALL identify permission_code. The service SHALL preserve input ownership and SHALL NOT impose an additional raw field-length cap instead of the normalized limits. Existing HTTP transport limits still apply.

Bodies, including malformed JSON, and unknown query keys SHALL be ignored. No body/header field SHALL replace either query value. Pagination/projection/search/sort controls, target IDs, client versions and unused identity claims SHALL have no effect. Version/Idempotency-Key and conditional-cache headers SHALL NOT be required, validated or used to skip evaluation, including invalid/repeated values.

#### Scenario: Trimmed exact multi-segment permission

- **WHEN** application_code and a matching permission_code have surrounding Unicode whitespace
- **THEN** one evaluation receives the exact trimmed lowercase strings, including any valid additional resource segments, without lowercasing or a namespace lookup

#### Scenario: Invalid and repeated selectors

- **WHEN** selectors are absent/blank, duplicated, malformed, over normalized length limits or refer to different namespaces
- **THEN** all independent offending fields receive localized safe errors and no EvaluateAccess executes

#### Scenario: Query source and decoding isolation

- **WHEN** a request includes encoded supported keys, encoded whitespace, ignored query claims, malformed JSON and duplicate invalid mutation headers
- **THEN** only once-decoded supported query values select the evaluation, duplicates are retained for validation and ignored input cannot redirect identity or add preconditions

### Requirement: Preserve exact service-method and requested-namespace authority

Both Me and EvaluateAccess SHALL use the environment-owned service caller with their exact method allowances. Requested application namespace authority SHALL remain backend-owned; client service-token/name/namespace claims SHALL NOT select credentials or broaden it. Business-only service callers allowed to call Me and EvaluateAccess in their business namespace SHALL NOT gain a new local blanket IAM/admin requirement.

A valid but disallowed namespace SHALL preserve backend 403 rather than become a boolean denial or an empty/all-namespace request. Backend current user/session/restriction or method failure after Me SHALL remain authoritative. REST SHALL NOT preflight scope by reading applications, roles, grants or effective permissions, or calculate a result from Me.permissions. Backend IAM application-access exemption and business application-access/contribution gates SHALL remain unchanged.

#### Scenario: Business-only namespace and denied namespace

- **WHEN** backend service policy permits the requested business namespace or denies another valid namespace
- **THEN** REST adds no IAM requirement and returns the safe backend decision or namespace error without substituting another application or credential

#### Scenario: Authority changes after Me

- **WHEN** Me succeeds but EvaluateAccess rejects the current credential/session, restriction or exact method
- **THEN** the error returns without a second Me, fallback decision, alternate resolver or retry

### Requirement: Return business denial as a successful evaluation

Every valid backend decision SHALL return HTTP 200/code SS/message `Access evaluated successfully.` irrespective of allowed being true or false. Public reason SHALL be one of the stable strings in this table, mapped explicitly from the backend decision enum, without generated enum prefixes or localized translations. The pair SHALL be preserved rather than inferred from permission text or earlier results.

| Backend state | allowed | reason |
| --- | --- | --- |
| Exact current permission passes all gates | true | ALLOWED |
| Caller-allowed unknown application, unknown permission or missing effective permission | false | PERMISSION_MISSING |
| Registered DISABLED application | false | APPLICATION_INACTIVE |
| ACTIVE business application with absent/REVOKED application access | false | APPLICATION_ACCESS_REQUIRED |

Authentication, restricted-method, service namespace, dependency, rate-limit and unexpected failures SHALL remain safe errors without fabricated `allowed=false` results. REST SHALL NOT rewrite business denial to HTTP 403, issue access credentials or claim a boolean decision explains an error. An unknown application decision is possible only after service namespace authorization succeeds.

#### Scenario: Four valid decisions

- **WHEN** backend returns any allowed pair from the table
- **THEN** HTTP 200/SS preserves the boolean and exact public reason, including all three false outcomes

#### Scenario: Failure is not a decision

- **WHEN** evaluation returns an authentication/namespace/dependency/quota error
- **THEN** the existing safe error envelope and status return with empty error data rather than a successful false decision

### Requirement: Project exactly six precise safe decision fields

Success data SHALL contain exactly allowed, reason, user_id, sid, user_version and evaluated_at. user_id SHALL be a numeric PostgreSQL INTEGER identity in 1–2147483647 matching verified self. sid SHALL be the backend's canonical lowercase hyphenated UUID string and SHALL NOT be accepted as an input credential. user_version SHALL be the positive entity version in 1–9223372036854775807 serialized as an exact decimal string, retaining values above 2^53 without float conversion. evaluated_at SHALL be the backend's required nonzero valid UTC RFC3339Nano instant with available nanoseconds preserved.

Backend version/time/session metadata SHALL be retained without replacement from Me, local clock or request claims. Me.version need not equal user_version because the two RPCs are separate snapshots. No profile, permission union, role list, auth_version, generated/internal/unknown fields, hashes, service/access/refresh tokens or arbitrary JSON SHALL be serialized.

#### Scenario: Precise version and backend timestamp

- **WHEN** evaluation returns version 9007199254740993 or 9223372036854775807 and a nanosecond timestamp different from the Me snapshot
- **THEN** the exact version string and UTC instant return in the six-field shape without equality checks against Me.version or locally synthesized metadata

#### Scenario: Safe verified session identifier

- **WHEN** backend returns a valid self user_id and canonical sid alongside private/unknown generated fields
- **THEN** only the explicit decision fields are projected and the sid remains informational rather than a cookie, credential or target selector

### Requirement: Reject malformed successes completely without repair

Nil response, unspecified/unknown reason enum, a contradictory allowed/reason pair, invalid or mismatched user_id, zero/overflow user_version, empty/noncanonical sid and missing/invalid/zero evaluated_at SHALL fail with safe HTTP 500 and empty error data. Only allowed=true with ALLOWED, or allowed=false with a documented denial reason, SHALL be accepted. The service SHALL NOT invent a reason, fix UUID casing, clamp versions, fabricate timestamps, replace self metadata, query again or turn malformed output into a denial.

Captured selector/context metadata, outbound payload and returned data SHALL remain independent of caller/dependency mutation and concurrent requests. Original downstream errors SHALL retain their identity across non-HTTP layers. A changed fresh response SHALL NOT mutate or reuse an earlier result.

#### Scenario: Contradiction and malformed metadata

- **WHEN** an apparently successful RPC returns contradictory/unknown decisions or invalid self/session/version/time data
- **THEN** the entire result fails safely without partial fields, denial fallback, repair or a second business RPC

#### Scenario: Owned repeated evaluations

- **WHEN** separate requests use distinct selectors or mutable dependency objects are changed after mapping
- **THEN** each request/result keeps its original selections and safe fields without metadata or data leakage

### Requirement: Keep decisions fresh and separate from reusable authorization tickets

Every eligible read SHALL evaluate afresh, including repeated identical queries, request mutation keys and conditional-cache headers. No local replay/cache, ETag/304 shortcut, automatic retry or reuse of a prior decision/Me permission map SHALL be introduced. user_version SHALL NOT be treated as a complete permission-policy revision or cache key: role/mapping/application/access changes can alter decisions without changing it.

Only the backend evaluation RPC SHALL own its internally consistent primary snapshot. Me and EvaluateAccess SHALL NOT be described as one atomic snapshot. An in-flight evaluation can complete against its established snapshot; REST SHALL NOT promise a cross-service commit fence or automatic cancellation of already-authorized work. Consumers SHALL apply resource-specific rules and perform authoritative evaluation near sensitive actions; an earlier returned result SHALL NOT become a bearer ticket for another request.

Successful reads SHALL cause no REST business mutation, local audit/outbox/idempotency write or session/token effects. Backend admission, independent failure-attempt audit and storage/transaction responsibilities SHALL remain backend-owned, including business-denial audit behavior. REST SHALL NOT invoke a second audit RPC for a false decision or error.

#### Scenario: Same entity version with changed policy

- **WHEN** successive evaluations return different allowed/reason values with the same user_version
- **THEN** each fresh result is returned without 304, cached permission inference or local revision arithmetic

#### Scenario: False decision and backend failure-attempt audit

- **WHEN** evaluation returns a valid false result or a safe error after backend-owned auditing
- **THEN** REST preserves that outcome without duplicating audit production or changing user/session/version state

### Requirement: Retain bounded secure transport and safe error mapping

The read SHALL reuse the existing verified TLS1.3-or-later connection, exactly one configured service credential, original bearer and safe locale/request-ID metadata. Outgoing business metadata SHALL be copied and inherited version/idempotency-key removed without altering its parent. Query/body/header claims SHALL NOT become service namespace/identity credentials. No new connection, timeout/configuration mechanism, dependency or transport-limit expansion SHALL be required.

Earlier parent/client deadlines, cancellation and deferred cleanup SHALL remain effective, with already-ended contexts producing zero business wire calls. Nil context/request/response guards SHALL fail safely. Existing explicit downstream HTTP status, registered localized descriptions, public structured fields, unknown-Reason fallback and valid/invalid Retry-After handling SHALL remain unchanged. Cancellation SHALL retain 499 when writable and deadline 504; no safe error SHALL expose private dependency details or credentials, expand the global reason registry, fabricate a decision or trigger retry.

#### Scenario: Exact generated RPC and copied metadata

- **WHEN** a read has original bearer, locale/request ID, parent mutation metadata and forged browser service claims
- **THEN** one exact EvaluateAccess wire call receives only selected request fields and safe transport metadata on the reused verified connection with parent metadata unchanged

#### Scenario: Termination and structured failure

- **WHEN** evaluation encounters an ended context, deadline, cancellation, registered/structured/unknown error or RetryInfo
- **THEN** bounded cleanup and the existing safe mapping/guidance hold without retry, extra dial, private output or false-decision fallback

### Requirement: Apply exact-path no-store and preserve browser boundaries

After successful HTTP decoding, the exact access-evaluation route SHALL emit Cache-Control no-store on success, business denial, early CORS/auth/query/backend failures and allowed GET preflight, including standalone handler use, configured API prefixes and existing case/trailing-slash conventions. Allowed preflight SHALL finish before authentication with zero RPCs. Supplied Origin SHALL retain exact-origin validation without a new mandatory Origin/CSRF requirement or changed CORS method/header allowlists.

Cookies SHALL NOT authenticate the read, be issued/deleted or cause login/logout/refresh/token effects. Unrelated descendants and legacy ListUsers cache behavior SHALL remain unchanged. The existing 4 KiB combined HTTP request-line/header read buffer SHALL remain unchanged; oversized/malformed transport input can fail before feature middleware and SHALL retain existing handling without a promise of application JSON/localized/no-store output.

#### Scenario: Early denial and zero-RPC preflight

- **WHEN** Origin is denied, bearer is missing/cookie-only, Me fails, input is invalid, evaluation fails, or allowed GET preflight selects the route
- **THEN** application-level responses retain no-store and zero cookie effects, preflight performs zero RPCs and no unauthorized EvaluateAccess occurs

#### Scenario: Exact configured path and transport limit

- **WHEN** a custom-prefix/case/trailing-slash path selects this route, an unrelated descendant is requested or input exceeds the existing HTTP buffer
- **THEN** only the documented route receives the new cache policy and oversized transport input causes no business RPC or buffer expansion

### Requirement: Preserve route inventory and isolate existing concurrent operations

Only the versioned GET self endpoint and its protected HEAD behavior SHALL be added. HEAD SHALL use the same one-Me/evaluation policy without a response body. No POST/body endpoint, selected-user/session shortcut, users/me alias, unversioned path, bulk evaluation or mutation alias SHALL be added. Existing auth/Me/profile/password/session/user/role/catalog/assignment/access/effective-permission/audit contracts SHALL retain their independent behavior and grants.

Concurrent access evaluations and existing operations SHALL isolate actor, exact selectors, decisions/session/version/time, locale, metadata, errors and browser effects on the shared connection. Public auth SHALL remain zero-Me and existing protected operations SHALL retain their exact call order/count. No additional dial, local resolver or race SHALL be introduced.

#### Scenario: Protected HEAD and absent aliases

- **WHEN** callers use HEAD on the self route or request POST, another target/path or bulk evaluation
- **THEN** HEAD follows the protected read policy and no additional endpoint or body-driven evaluation is exposed

#### Scenario: Mixed concurrent decisions and existing features

- **WHEN** allowed/false/error/malformed evaluations with different self/selectors overlap audit/effective reads, role status/replacement, assignment/access/catalog and public auth flows
- **THEN** each request retains its own result/metadata/browser state and exact Me/business call sequence on one reused connection without races
