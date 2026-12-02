# audit-log-reads Specification

## Purpose

Provide authorized operators with a safe historical audit-log page through REST, retaining exact filtering, backend cursor and snapshot semantics, historical actor provenance and precise identifiers without exposing raw audit storage or changing audit production.

## Requirements

### Requirement: Authorize audit reads with one current identity and exact audit grant

The service SHALL expose GET `/api/v1/audit-logs` for verified unrestricted bearer actors with exact `iam.audit.read=true`. Each eligible request SHALL perform exactly one Me followed by exactly one ListAuditLogs. Missing/invalid identity SHALL return the existing 401 response; restriction or insufficient grant SHALL return 403 before semantic query validation or audit dispatch. Transport decoding errors can fail earlier. Admin roles, wildcard/prefix/false grants, user/role/permission/session read grants, an actor filter or caller-supplied service claims SHALL NOT substitute. Backend current actor/session, exact method and service IAM namespace authority SHALL remain authoritative after Me. No additional user/session/catalog/target lookup SHALL be performed.

#### Scenario: Permission-only reader

- **WHEN** an unrestricted non-admin bearer has exact iam.audit.read and selects valid filters
- **THEN** Me precedes one ListAuditLogs and the safe backend page or error returns without another grant or lookup

#### Scenario: Historical actor does not establish authority

- **WHEN** a caller without the exact grant selects itself or a privileged actor through actor_user_id/actor_service, or supplies admin/wildcard/other read claims
- **THEN** 403 returns without an audit RPC or disclosure of historical actor/target existence

#### Scenario: Current authority changes after authentication

- **WHEN** Me succeeds but ListAuditLogs denies current grant, restriction, method or IAM service scope
- **THEN** the denial remains authoritative without replay, a second Me, alternate identity or successful empty fallback

### Requirement: Accept minimal pagination controls with backend-compatible defaults

Supported query controls SHALL be page, limit, last_id, actor_user_id, actor_service, action, target_type, target_id, occurred_from and occurred_before. Every supported key SHALL have at most one once-URL-decoded value; repeated identical values SHALL fail 400. Omitted page/limit SHALL default to 1/20. To preserve this RPC's zero-default behavior, explicit unsigned ASCII decimal zero, including leading-zero forms, SHALL also select those defaults. Nonzero page SHALL be 1–2147483647 and limit 1–100; leading zeros SHALL be accepted. Empty/signed/whitespace/fractional/non-ASCII/overflow values SHALL fail 400. Page SHALL NOT be capped by total_pages or reset when the returned page is empty.

Present fields, sort, search, search_fields, search_mode and keyword SHALL fail 400 even when empty; audit reads support no caller projection, sorting or search. Other unknown query keys and all request bodies, including malformed JSON, SHALL be ignored. Version/Idempotency-Key SHALL NOT be required, validated or used as read preconditions, including invalid/repeated values. No body/header value SHALL replace a supported query selector.

#### Scenario: Defaults and numeric boundaries

- **WHEN** page/limit are omitted, zero or valid leading-zero decimals
- **THEN** their effective values are 1/20 for zero/omission or the exact allowed positive values, including max page and limit

#### Scenario: Invalid, repeated or unsupported control

- **WHEN** a supported control is duplicated or pagination is malformed, or a prohibited projection/search/sort key is present
- **THEN** safe localized 400 field errors return without ListAuditLogs and no unsupported control is sent downstream

#### Scenario: Ignored input cannot select a read precondition

- **WHEN** a valid read includes malformed JSON, forged actor/filter/authority body values, unrelated queries or invalid/repeated mutation headers
- **THEN** only documented query selectors affect the audit request and the unused inputs do not require a mutation precondition

### Requirement: Normalize exact historical selectors without live-entity inference

Omitted actor_user_id SHALL remain absent in the downstream request; a present value SHALL be unsigned ASCII decimal 1–2147483647, accepting leading zeros without trim/sign/coercion. Present zero/blank/invalid/overflow SHALL fail 400 rather than become an absent filter. actor_service/action/target_type/target_id SHALL use backend-compatible surrounding Unicode whitespace trimming, preserve case/internal text and require valid UTF-8 without Unicode control characters after trimming. Their normalized limits SHALL be 100/100/50/100 Unicode runes respectively, with no invented raw-byte cap. Empty normalized strings SHALL mean absent. Nonempty target_id SHALL require nonempty target_type; target_type alone SHALL remain valid.

All supplied selectors SHALL combine with AND, including both actor selectors. Unknown actions and arbitrary valid target-type/ID strings SHALL remain exact historical selectors, without a local enum, numeric/UUID requirement, wildcard expansion, substring search or live actor/target lookup. Independent semantic errors SHALL accumulate and localize EN/ID/ZH without echoing query values. Inactive/deleted historical actors/targets and service-only or combined actor provenance SHALL remain readable when the backend returns them.

#### Scenario: Combined exact selectors

- **WHEN** actor_user_id and trimmed actor_service/action/target selectors are supplied together
- **THEN** one request retains numeric actor presence, case-sensitive strings and AND semantics rather than selecting a caller identity or implicit OR

#### Scenario: Empty, unknown or textual historical selector

- **WHEN** string filters trim to empty, action is unknown, target_type is supplied alone, or target_id is a historical session/RPC/string identifier
- **THEN** blank strings are absent, unknown action can return an authorized empty page, and valid historical values forward without live-entity validation

#### Scenario: Selector validation boundaries

- **WHEN** selector rune limits are exceeded, normalized text has invalid UTF-8/control characters, actor_user_id is invalid or target_id lacks target_type
- **THEN** all independent offending fields receive localized errors with no audit dispatch or private input echo

### Requirement: Preserve precise inclusive and exclusive time filters

occurred_from and occurred_before SHALL be optional RFC3339 instants with explicit Z or numeric offset and at most nine fractional digits. Present empty/date-only/malformed/out-of-range values or precision beyond nanoseconds SHALL fail 400 without silent truncation. Valid instants SHALL normalize to UTC within the downstream Timestamp range, years 1–9999, retaining all supplied nanoseconds. occurred_from SHALL be inclusive and occurred_before exclusive; when both are supplied, before SHALL be strictly later than from after UTC normalization. A single bound SHALL remain valid. No local timezone, day-boundary conversion, default rolling window, rounding to database microseconds or altered end-bound inclusivity SHALL be introduced.

#### Scenario: Offset and fractional precision

- **WHEN** callers submit offset timestamps with up to nine fractional digits
- **THEN** the exact instants reach the downstream request as UTC bounds with unchanged nanoseconds and [from,before) meaning

#### Scenario: Independent invalid or inverted bounds

- **WHEN** a bound is empty/date-only/invalid or the normalized before instant is equal to or earlier than from
- **THEN** safe 400 field errors return without RPC, including independently invalid bounds and range failure on occurred_before

### Requirement: Preserve opaque cursor and newest-first backend pagination

last_id SHALL remain a once-decoded opaque string with an application/backend ceiling of 4096 decoded bytes with no trim, base64/JSON decoding, numeric interpretation, canonicalization, cursor generation or arithmetic in REST. Empty/omitted SHALL mean no cursor. Backend SHALL own canonical method/filter/order binding and invalid/mismatched cursor rejection. REST SHALL send only page/limit/last_id in PageQuery, leaving fields/sort/search unset; ordering SHALL remain backend `occurred_at DESC, id DESC`. Without a cursor the backend owns offset behavior; with one it owns keyset behavior. Clients SHALL reset the cursor when filters change; changing page/limit alone SHALL remain backend-compatible. A rejected cursor SHALL NOT be dropped/repaired or retried.

The existing 4 KiB HTTP read buffer SHALL remain unchanged. The encoded request line, path, all query values and headers share that transport budget, so the decoded cursor ceiling SHALL NOT guarantee HTTP acceptance of every cursor up to 4096 bytes. Oversized input MAY be rejected before feature middleware/handler execution, with no RPC. Transport-level parse failures SHALL retain existing handling and SHALL NOT promise an application JSON envelope, localized field errors or no-store headers. Application validation and response guarantees apply after successful HTTP decoding.

#### Scenario: Existing transport budget

- **WHEN** an encoded audit request exceeds the existing 4 KiB request-line/header read buffer
- **THEN** existing transport rejection occurs before Me or ListAuditLogs without enlarging the buffer, truncating the cursor or promising application response headers/envelopes

Totals SHALL remain backend-filtered totals before cursor/offset/limit. No multiple-page aggregation, local sorting, count recalculation, silent truncation or export guarantee SHALL be added. Each call is a fresh authorized read; pages do not share a frozen snapshot and new/backdated entries can affect traversal.

#### Scenario: Opaque and query-bound traversal

- **WHEN** a caller submits an opaque cursor or backend rejects a cursor after a filter change
- **THEN** REST forwards the exact selected cursor once or preserves the safe backend error without decoding, first-page fallback or retry

#### Scenario: Empty page with a nonzero total

- **WHEN** the backend returns no current items but a valid nonzero total/page metadata
- **THEN** REST returns items=[] and retains metadata without resetting page/total or fetching another page

### Requirement: Return a precise typed historical page and nullable provenance

Success SHALL be HTTP 200/code SS/message `Audit logs retrieved successfully.` with exactly items, total, page, limit, total_pages, has_next, has_prev and next_cursor in data. total SHALL preserve nonnegative int64 as a JSON number without float conversion/narrowing; page/limit/total_pages/flags/cursor SHALL preserve valid backend values without recomputation. Empty items SHALL be []. Each item SHALL contain exactly the twelve fields below. Historical text and order SHALL remain unchanged without new-input normalization or inference of current actor/target status.

| Item field | Representation |
| --- | --- |
| id | Positive PostgreSQL BIGINT 1–9223372036854775807 as an exact decimal string |
| actor_user_id | Explicit null or numeric user ID 1–2147483647 |
| actor_service | Explicit null or unchanged backend string |
| action, target_type, target_id | Unchanged required historical strings |
| safe_before, safe_after | Explicit null or an independently owned typed sparse snapshot object |
| reason, request_id, trace_id | Explicit null or unchanged backend strings, preserving present empty strings |
| occurred_at | Required nonzero valid UTC RFC3339 timestamp preserving fractional precision |

At least one historical actor SHALL be present; when both are present both SHALL be retained. Actor provenance SHALL NOT be replaced with the reader, constrained to reader identity or treated as a grant. Historical session identifiers SHALL remain information and SHALL NOT confer session-admin authority.

#### Scenario: Large identity and combined actor history

- **WHEN** backend returns audit ID 9007199254740993 or 9223372036854775807 with both user/service actors and a fractional timestamp
- **THEN** all identity digits and timestamp precision are preserved, both actors remain present, and no actor lookup or reader substitution occurs

#### Scenario: Nullable history and empty success

- **WHEN** actor/metadata/snapshot pointers are absent, some optional text is present-empty, or the authorized page is empty
- **THEN** nullable item fields are explicit null, present-empty strings stay empty and an empty page has items=[] without fabricated provenance

### Requirement: Project only typed snapshot fields and retain sparse presence semantics

A present snapshot SHALL expose only version, status, name, description, address, phone, country_code, role_ids, permission_codes, application_id, session_id, reason_code and no_op. No raw JSON/map, generated/internal fields, credentials, hashes or auth headers SHALL be serialized. Projection SHALL follow the available pinned protobuf values rather than claim reconstruction of original stored JSON field presence:

- Positive version SHALL be an exact decimal string; zero SHALL be omitted and negative SHALL be invalid.
- Nonempty status/session_id/reason_code SHALL be preserved; default empty values SHALL be omitted.
- Optional name/description/address/phone/country_code SHALL be emitted only when their protobuf pointers are present, preserving present-empty strings; absent pointers SHALL be omitted within the snapshot.
- Nonempty role_ids SHALL preserve order/duplicates as arrays of positive uint64 decimal strings; nonzero application_id SHALL be a uint64 decimal string. These historical snapshot IDs SHALL retain the full nonzero uint64 contract range without importing the actor-user INTEGER bound. Empty arrays and zero application_id SHALL be omitted.
- Nonempty permission_codes SHALL preserve order/text/duplicates; empty arrays SHALL be omitted. no_op=true SHALL be emitted; the protobuf default false SHALL be omitted. Omitted no_op denotes its default false and SHALL NOT be presented as evidence of original JSON presence.

Consequently nil snapshot SHALL serialize as null and a present default/empty snapshot as {}. Existing backend-safe historical bounds SHALL be honored: valid UTF-8, status ≤16 runes, optional name/description/address/phone/country_code ≤100/100/250/20/4 runes, nonblank permission codes ≤150 runes, canonical lowercase UUID when session_id is nonempty, and nonempty reason_code matching `[A-Z][A-Z0-9_]*` within 100 ASCII characters. Snapshot text SHALL NOT be trimmed, re-normalized, restricted to current status enums, or validated with new profile/role/permission write rules; historical control characters permitted by the backend safe-snapshot schema SHALL be preserved with normal JSON escaping.

#### Scenario: Absent, empty and present-empty snapshot fields

- **WHEN** safe_before is nil, safe_after is a present default snapshot, or a snapshot contains an optional empty string including country_code
- **THEN** REST distinguishes null from {}, preserves pointer-selected empty strings and does not invent default fields or raw JSON presence

#### Scenario: Historical values and uint64 precision

- **WHEN** a valid snapshot has historical text/status, repeated unordered role IDs/permission codes, uint64 boundary snapshot IDs, no_op=true or a precise positive version
- **THEN** typed values, order and duplicates remain intact with exact string identities/version and no current-state inference or write-time validation

### Requirement: Reject malformed successful pages wholly without repair

Nil response/required metadata, nil item entries, invalid audit or present actor IDs, both actors absent, missing/invalid/zero occurred_at, malformed required historical text or typed snapshot values, page below 1, limit outside 1–100, negative total/total_pages, too many items for returned limit or malformed newest-first ordering SHALL fail safe HTTP 500 with empty error data. A nil/empty top-level item collection SHALL remain a valid items=[] result. Present actor_service and required action/target_type/target_id SHALL be nonblank valid UTF-8 within backend rune bounds: actor_service/action 100, target_type 50, target_id 100; optional reason/request_id/trace_id SHALL retain valid UTF-8 within 500/100/100 runes. No new control-character prohibition SHALL be applied to stored historical text. Items SHALL follow strict occurred_at-descending/id-descending order for equal instants and unique audit IDs. A has_next result SHALL have a nonempty next_cursor within 4096 bytes; when has_next=false next_cursor SHALL be empty.

Backend storage validation/dependency errors SHALL retain their authoritative safe error mapping; REST SHALL NOT repair historical data, skip rows, sort/deduplicate output, fabricate timestamps/actors, replace nullable values, refetch or return partial/empty success on failure. Unknown protobuf fields SHALL be ignored by the explicit safe DTO projection. Input pointers/times/metadata and all nested output pointers/arrays SHALL remain independently owned across caller/dependency mutation and concurrent requests.

#### Scenario: Malformed typed success

- **WHEN** a successful dependency result contains a nil/invalid entry, invalid snapshot/meta/cursor relationship, duplicate audit ID or out-of-order row
- **THEN** the whole page fails safely with no row dropping, raw fallback, repair or second RPC

#### Scenario: Backend rejects corrupt stored audit data

- **WHEN** ListAuditLogs reports malformed stored snapshot/history or snapshot finalization failure
- **THEN** the existing dependency/error status returns unchanged without an empty-success fallback or local persistence repair

#### Scenario: Mutable dependency objects

- **WHEN** dependency or caller objects are mutated after mapping, or separate requests use different filters and nullable snapshots
- **THEN** no pointer/array/time/metadata mutation affects another result or request

### Requirement: Retain secure bounded fresh reads and safe failure mapping

The read SHALL reuse verified TLS1.3-or-later transport, one environment-owned service credential, original bearer and safe locale/request-ID metadata on the existing connection. Outgoing business metadata SHALL be copied and inherited version/idempotency-key removed without changing its parent. The earlier parent/client deadline, cancellation, cleanup, nil-context/request/response guards and ended-context zero-wire dispatch SHALL remain safe. Each eligible caller retry SHALL authenticate and read afresh, without local replay/cache, automatic retries or additional RPCs. Caller claims SHALL NOT choose service identity or broaden namespace authority.

Only the backend ListAuditLogs call SHALL own its current-authority/total/items read snapshot; Me and that RPC are separate snapshots. REST SHALL NOT claim atomicity across them or frozen pagination. Shared registered/localized errors, explicit safe HTTP status, public structured fields, unknown-Reason fallback, Retry-After and 499/504 behavior SHALL remain unchanged without raw failure text, credential disclosure or global reason-registry expansion. Backend protected-read admission, failure-attempt audit and retention policy SHALL remain backend-owned; a successful read SHALL not cause REST audit creation, business mutation, version/session change, outbox or idempotency persistence.

#### Scenario: Exact secure method and metadata

- **WHEN** an eligible read has locale/request ID, parent mutation metadata and forged browser service/actor claims
- **THEN** the exact ListAuditLogs method receives only the selected query/filter, original bearer, safe metadata and one configured credential on the reused verified connection
- **AND** parent metadata remains unchanged and no local audit/mutation RPC occurs

#### Scenario: Dependency rate limit and bounded termination

- **WHEN** backend returns registered/structured/unknown errors or RetryInfo, or request cancellation/deadline occurs
- **THEN** the shared safe mapping and guidance return without retry, private output or empty success, and an already-ended business context produces no wire call

### Requirement: Apply exact-path no-store and preserve route and browser contracts

The collection route and protected standard HEAD SHALL authenticate exactly once without inheriting Users collection authorization. Cache-Control no-store SHALL apply on success, early CORS/auth/query/backend errors and allowed zero-RPC GET preflight, including standalone handler use, configured prefix and existing case/trailing-slash handling. Supplied Origin SHALL retain exact-origin validation without new mandatory Origin/CSRF proof or changed CORS method/header allowlists. Cookies SHALL NOT authenticate the read, be issued/deleted, or trigger tokens/login/logout behavior. Unrelated descendants and existing ListUsers cache policy SHALL remain unchanged.

No audit detail, options, search, export, self/target shortcut, unversioned, collection-mutation or alternative audit-path alias SHALL be added. Existing auth/Me, users, roles, catalogs, assignment/access, effective permissions and sessions SHALL retain their independent contracts. Concurrent audit reads and existing operations SHALL isolate actor/grant, selectors/time/cursor, historical identity/snapshots, metadata, locale, errors and browser effects on the shared connection.

#### Scenario: Early failures and allowed preflight

- **WHEN** Origin is denied, bearer is missing/cookie-only, Me fails, queries are invalid or allowed GET preflight selects the collection
- **THEN** no-store and zero cookie effects hold; allowed preflight completes with zero RPCs and no unauthorized ListAuditLogs occurs

#### Scenario: Protected HEAD and unchanged endpoint inventory

- **WHEN** callers use HEAD on the collection or request detail/options/export/mutation/unversioned aliases
- **THEN** HEAD follows the same protected read policy without a response body and no new alias or mutation route is introduced

#### Scenario: Mixed concurrent existing operations

- **WHEN** audit queries with different provenance/snapshots/time/cursors/errors overlap effective-permission, role, assignment/access/catalog and public auth flows
- **THEN** each request keeps its own data and exact Me/business call order/count, public auth remains zero-Me and no extra connection, data race or browser effect is introduced
