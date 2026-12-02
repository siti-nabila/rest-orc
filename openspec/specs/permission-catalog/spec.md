# permission-catalog Specification

## Purpose

Provide authorized callers with paginated registered permission definitions and code-valued selection options for role management, preserving backend authority, application scope, safe metadata and existing REST behavior.

## Requirements

### Requirement: Authorize permission catalog reads with one identity and exact grant

The service SHALL expose GET `/api/v1/permissions` and `/api/v1/permissions/options` to an unrestricted bearer actor with exact `iam.permission.read=true`. Each eligible request SHALL perform one Me followed by exactly one `/permission.v1.PermissionService/ListPermissions`. Missing or invalid identity SHALL receive 401; restricted or insufficiently permitted actors SHALL receive 403 before business validation or catalog dispatch. Transport syntax errors can fail earlier. Admin role, wildcard/prefix/false grants, role-read/write, role-permission-update, user-read and application-access grants SHALL NOT substitute for the exact grant. Caller-supplied identity/service/permission claims and cookies SHALL NOT select authority. No additional application, role, permission-evaluation, assignment, detail or mutation lookup SHALL occur.

#### Scenario: Permission reader without admin or role grants

- **WHEN** an unrestricted non-admin actor with only the exact permission-read grant requests valid list or options
- **THEN** one Me precedes one ListPermissions without an admin gate, duplicate authentication or another lookup

#### Scenario: Restricted or insufficiently permitted actor

- **WHEN** a restricted actor or actor with missing/false/wildcard/prefix/unrelated grants submits business-invalid controls
- **THEN** 403 returns after Me without business-validation disclosure or ListPermissions

#### Scenario: Identity failure and forged claims

- **WHEN** bearer is absent, Me fails or identity is invalid, including when auth cookies or forged claims are supplied
- **THEN** no catalog RPC or alternate identity is used, and absent bearer invokes zero RPCs

### Requirement: Parse bounded pagination and reject unsupported permission controls

List and options SHALL accept page, limit, last_id, keyword and application_code with at most one decoded value per supported key; identical duplicates SHALL fail. Omitted page/limit SHALL default to 1/20. Present page SHALL contain ASCII decimal digits representing 1–2147483647 and limit 1–100, accepting leading zeros. Empty values, signs, whitespace, fractions, non-ASCII digits and overflow SHALL fail 400. Page SHALL NOT be capped by total_pages nor limit by total. Present statuses, fields, sort, search, search_fields, search_mode, created_from, created_to, updated_from, updated_to and code SHALL fail 400 even if empty. Other unknown query keys SHALL be ignored without selecting authority or changing the supported query. Independent local field failures SHALL accumulate and use existing safe EN/ID/ZH validation messages without echoing inputs.

#### Scenario: Defaults boundaries and leading zeros

- **WHEN** pagination is omitted or contains valid boundary values or leading zeros
- **THEN** one page uses defaults 1/20 or the requested numeric values without a total-derived cap

#### Scenario: Repeated malformed and unsupported controls

- **WHEN** a supported key is repeated, pagination is malformed or outside range, or a known unsupported control is present
- **THEN** safe localized field errors return without ListPermissions, including for identical duplicates and statuses with an empty value

#### Scenario: Independent errors and unknown claims

- **WHEN** page, limit, keyword and application_code independently fail, or unknown identity claims accompany otherwise valid input
- **THEN** independent failures accumulate while unknown claims grant no authority and do not become downstream controls

### Requirement: Apply exact application scope and backend logical keyword search

Omitted application_code SHALL leave application scope unrestricted by REST. An explicit value SHALL be nonempty lowercase ASCII matching `[a-z][a-z0-9_]*`, at most 50 bytes, without trimming or lowercasing invalid input. A syntactically valid unknown application code SHALL be forwarded without an existence lookup and SHALL preserve the backend's empty page. Keyword SHALL allow at most 200 raw and normalized bytes of printable ASCII plus ASCII whitespace 0x09–0x0d; forbidden bytes SHALL fail before whitespace is collapsed to single spaces. Omitted, empty or whitespace-only keyword SHALL disable search. Nonempty keyword SHALL use only logical field `keyword` with explicit FULL_TEXT_TRIGRAM; application scope and search SHALL combine AND. The current backend keyword document contains permission code, not description or application display text. REST SHALL NOT add description search, relevance sorting, physical-field fallback, wildcard interpretation or another search RPC. Permission definitions SHALL have no REST status filter or synthesized ACTIVE state.

#### Scenario: Scoped and nonexistent application

- **WHEN** application_code is a valid existing or nonexistent code and keyword is omitted
- **THEN** exactly that scope is sent in ListPermissions without ListApplications, and a backend empty result remains a successful empty page

#### Scenario: Raw keyword validation and normalization

- **WHEN** keyword contains allowed whitespace, is whitespace-only, reaches 200/201 raw bytes or contains NUL/DEL/forbidden controls/non-ASCII
- **THEN** valid nonempty text is normalized for logical search, whitespace-only disables search and invalid raw text fails without dispatch

#### Scenario: Code-only search semantics

- **WHEN** a caller supplies keyword with an application scope, including punctuation or text found only in a description
- **THEN** one logical FULL_TEXT_TRIGRAM query uses the backend permission-code document and application filter, without a REST promise of description matches or search fallback

### Requirement: Preserve deterministic ordering and opaque permission cursors

Both representations SHALL request explicit id DESC ordering and the full five-field safe permission projection, with no caller-selected fields or search/sort mode. last_id SHALL remain a once-URL-decoded opaque string up to 2048 bytes, without trimming, further decoding, ID parsing, synthesis or cursor arithmetic. Empty or omitted cursor SHALL mean no cursor. Backend SHALL own cursor validity and query binding. Callers SHALL reset the cursor after application scope or keyword changes; list/options using identical controls SHALL use the same underlying query and support reuse of its cursor. Backend cursor rejection SHALL retain shared safe mapping without cursor repair, dropping the cursor, automatic retry or page aggregation.

#### Scenario: Stable query and list-options reuse

- **WHEN** list and options receive identical supported controls, including the same cursor
- **THEN** their single ListPermissions requests have the same full projection, id DESC order, scope, search and page controls

#### Scenario: Exact cursor bytes and budget

- **WHEN** last_id contains encoded punctuation or spaces, is empty or exceeds 2048 decoded bytes
- **THEN** an in-range once-decoded value remains unchanged, empty selects no cursor and overlong input fails locally

#### Scenario: Query-bound cursor rejection

- **WHEN** the backend rejects a malformed, cross-method or changed-query cursor
- **THEN** its safe failure returns after one business RPC without fallback pagination, a new cursor or retry

### Requirement: Return exact safe permission definitions and precise page metadata

List success SHALL be HTTP 200/code SS/message `Permissions retrieved successfully.` with data containing exactly items, total, page, limit, total_pages, has_next, has_prev and next_cursor. Each item SHALL contain exactly id, application_id, application_code, code and description. ID and application_id SHALL be numeric values in 1–2147483647. Description SHALL be a string, including an empty string, never a fabricated nullable/name field. Backend text and item order SHALL remain unchanged without new-input normalization of stored text. Registered IAM/system-application and disabled-application definitions returned by the backend SHALL NOT be hidden by REST eligibility filtering. Nonnegative int64 total and backend page/cursor/flags SHALL remain exact without int32 narrowing, float conversion, recomputation or deriving total from current items. Empty items SHALL serialize as `[]`. No status, is_system, name, version, timestamp, assignment, effective grant, user or credential fields SHALL be invented.

#### Scenario: Safe five-field permission records

- **WHEN** backend returns permission definitions with historical whitespace, punctuation, non-ASCII text or empty descriptions
- **THEN** exactly the five documented fields preserve the backend text/order and numeric identities without adding status or normalizing stored values

#### Scenario: Large total and empty page

- **WHEN** backend total exceeds 2147483647 or 2^53, or a valid page is empty with nonzero total
- **THEN** the exact int64 JSON total and all backend pagination values remain unchanged with items=[]

#### Scenario: Informational definitions across applications

- **WHEN** backend returns IAM/system or disabled-application definitions for an authorized scoped or unscoped read
- **THEN** REST returns them as metadata without inferring current caller grants, hiding them as unselectable or granting access

### Requirement: Build code-valued permission options from one page

Options success SHALL be HTTP 200/code SS/message `Permission options retrieved successfully.` with the same eight pagination fields as list. Each item SHALL contain exactly value and label. Value SHALL be the unchanged permission.code string, compatible with the existing role contract's PermissionSet.codes, rather than numeric permission ID or application code. Label SHALL be the unchanged code plus ` - ` plus the unchanged description; an empty description SHALL yield the literal `code - ` without a name/code-only fallback. Labels SHALL NOT select identity or authority. Options SHALL preserve order, total, cursor, flags, scope, search and errors from one ListPermissions without additional RPCs, local deduplication, cross-page aggregation or eligibility filtering.

#### Scenario: Permission code differs from numeric and application identities

- **WHEN** permission id is 7, application_id is 5, application_code is clm, code is clm.document.read and description is Read documents
- **THEN** the option is exactly value="clm.document.read" and label="clm.document.read - Read documents"

#### Scenario: Empty and historical descriptions

- **WHEN** description is empty or contains historical whitespace, punctuation or line breaks
- **THEN** label uses the exact concatenation, preserving a trailing separator for an empty description and without modifying value

#### Scenario: One-page options and no authority effect

- **WHEN** a populated or empty filtered page is represented as options or an operator selects an option
- **THEN** only item representation changes, pagination remains intact and no role permission replacement, grant or effective-permission call occurs

### Requirement: Reject malformed catalog successes without partial output

Nil response, missing required page metadata, nil entries, zero or out-of-range permission/application IDs, negative total/total_pages, page below 1 or limit outside 1–100 SHALL fail safe HTTP 500 with empty error data and no partial list/options. REST SHALL NOT fabricate metadata, omit individual invalid rows, retry or impose new-write character rules on returned application_code/code/description. Mapped collections and outgoing query data SHALL be independent of dependency/caller objects and other requests.

#### Scenario: Missing or invalid page metadata

- **WHEN** the backend success lacks response/metadata or has invalid page, limit, total or total_pages
- **THEN** either representation returns safe 500 without defaults, partial output or recovery RPC

#### Scenario: Invalid row after valid data

- **WHEN** a page contains a valid row followed by a nil entry or invalid permission/application ID
- **THEN** the entire response fails safely rather than returning preceding rows or skipping the invalid entry

#### Scenario: Independent request and response ownership

- **WHEN** callers or controlled dependencies modify received query data or mapped items during isolated requests
- **THEN** parent inputs, dependency responses and other request results remain independent

### Requirement: Preserve secure read transport and shared safe failures

Reads SHALL reuse the existing verified TLS1.3-or-later connection, one environment-owned service credential, original bearer, safe locale/request ID metadata and the earlier of parent/client deadlines with cancellation. Caller claims SHALL NOT select service identity or IAM/method authority. Current backend permission/method/IAM authority SHALL remain decisive after Me. Bodies, including malformed JSON, and unused malformed/repeated HTTP Version/Idempotency-Key SHALL be ignored as read inputs. Inherited version/idempotency-key SHALL be removed from a copy before the catalog business call without mutating parent metadata. Context/request/response guards and cleanup SHALL remain safe. Existing explicit public status/code, registered locales, structured fields, localized unknown-Reason fallback, Retry-After and 504/499 context behavior SHALL remain unchanged without internal/secret disclosure, global error-mapping expansion, automatic retry or alternate identity.

#### Scenario: Exact PermissionService method and copied safe metadata

- **WHEN** a read carries safe parent metadata, inherited mutation preconditions, malformed body/HTTP preconditions and browser service claims
- **THEN** the exact ListPermissions method receives original bearer, safe copied metadata and one configured credential without mutation preconditions or parent mutation

#### Scenario: Current authority and encoded dependency errors

- **WHEN** backend denies current permission/method/IAM scope or returns public errors, localized structured fields, retry guidance or an unregistered Reason after Me
- **THEN** shared safe status/code/locale/field/fallback/retry-header behavior applies without additional lookups, raw details or retries

#### Scenario: Deadline cancellation and cleanup

- **WHEN** the parent context has an earlier deadline or becomes canceled/expired, including before dispatch
- **THEN** no deadline is extended, established 499/504 mapping applies and no replacement request or leaked resource occurs

### Requirement: Emit no-store and retain the bearer browser boundary

Both permission read paths SHALL emit Cache-Control no-store on success, local errors and early CORS/auth/dependency failures, including allowed GET preflight. Existing exact-origin CORS SHALL answer allowed preflight with zero RPCs. Supplied Origin SHALL remain subject to existing validation; no new mandatory Origin or CSRF proof SHALL be required. Neither endpoint SHALL authenticate with cookies, issue/delete cookies, return access/refresh tokens or infer login-required behavior. Standalone handlers SHALL retain the same no-store and cookie policy. Legacy ListUsers and all existing catalog/user/application-access cache and browser policies SHALL remain unchanged.

#### Scenario: Early errors and allowed preflight

- **WHEN** missing bearer, failed Me, denied Origin, invalid query or allowed GET preflight reaches either permission path
- **THEN** no-store and no Set-Cookie apply, no unauthorized business dispatch occurs and allowed preflight invokes zero RPCs

#### Scenario: Optional Origin and standalone handlers

- **WHEN** a valid bearer read omits Origin/CSRF/cookie proof or a standalone handler returns success or failure
- **THEN** the same no-store read contract applies without adding credential effects or required browser proof

#### Scenario: Cookie-only and legacy cache behavior

- **WHEN** only auth cookies are supplied to a permission read or an existing users/catalog/access request is made
- **THEN** cookies do not replace the permission bearer and existing routes keep their cache/browser contracts

### Requirement: Keep additive routes informational and concurrent requests isolated

Only the two versioned permission GET operations SHALL be added; standard protected HEAD behavior follows GET. No permission detail, mutation, self or unversioned alias SHALL be introduced. Public auth, Me, role/application catalogs, user-role/application-access management and user/profile/password/status/creation/session contracts SHALL remain unchanged. Concurrent permission reads and existing requests SHALL isolate actors, filters/cursors, numeric IDs/codes/text, totals, locale, errors and browser effects on the shared connection. Reading/selecting permission definitions SHALL NOT modify roles, assignments, access, account state or effective authority, nor promise later command eligibility.

#### Scenario: Route coexistence and no extra operations

- **WHEN** permission list/options coexist with existing routes or a permission detail/mutation/unversioned alias is attempted
- **THEN** only the two catalog reads are added, existing contracts remain intact and public auth retains zero-Me behavior

#### Scenario: Controlled mixed simultaneous requests

- **WHEN** permission list/options and existing role/application/user/access/assignment/public requests carry distinct credentials, queries, cursors and outcomes concurrently
- **THEN** each receives only its own metadata, payload, output, errors and cookie effects with correct method order, no repeated Me and no data race
