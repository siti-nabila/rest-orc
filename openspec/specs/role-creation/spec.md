# role-creation Specification

## Purpose

Allow authorized operators to create business-application role definitions and their initial registered permission set through the existing backend command, preserving current authority, idempotency and safe REST boundaries.

## Requirements

### Requirement: Authorize role creation with one current identity and exact create grant

The service SHALL expose POST `/api/v1/roles` to an unrestricted bearer actor with exact `iam.role.create=true`. Each eligible valid request SHALL perform one Me followed by exactly one `/role.v1.RoleService/CreateRole`. Missing or invalid identity SHALL receive 401; restricted actors and missing/false exact grants SHALL receive 403 before semantic body validation or CreateRole. Transport syntax and technical-header validation can fail earlier. Admin role, wildcard/prefix grants, role-read/update/permission-update, permission-catalog read, user-role assignment and application-access grants SHALL NOT substitute for the exact grant. Create permission SHALL NOT imply catalog-read permission. Actor/service/permission claims from body/query/headers or cookies SHALL NOT select authority. No application/role/permission/detail/assignment/effective-permission lookup SHALL be performed to prepare the command.

#### Scenario: Creator without catalog read grants

- **WHEN** an unrestricted non-admin actor has only exact iam.role.create and submits a valid role command
- **THEN** one Me precedes one CreateRole without requiring role/permission/application catalog grants or an additional lookup

#### Scenario: Permission denial before semantic validation

- **WHEN** a restricted actor or actor with missing/false/wildcard/unrelated grants submits syntactically valid JSON and key but invalid business fields
- **THEN** 403 returns after Me without CreateRole or business-field disclosure

#### Scenario: Identity failure cannot fall back

- **WHEN** bearer is absent, Me fails or returns invalid identity, including with auth cookies and forged authority claims
- **THEN** no role command or alternate identity is used, and absent bearer invokes zero RPCs

### Requirement: Accept explicit creation fields and ignore caller-owned backend state

The body SHALL be one non-null JSON object with required string application_code, code and name, optional nullable string description, and optional nullable array of string permission_codes. Missing/null required fields SHALL fail semantic validation. Omitted/null description SHALL remain absent; an explicitly empty or whitespace-only description SHALL retain selected presence through normalization. Omitted/null/empty permission_codes SHALL mean an empty initial set. Malformed/empty bodies, null/array/scalar roots and incorrect types for known fields SHALL fail safe 400, without a new Content-Type requirement. Unknown fields, including id, role_id, role_code, application_id, version, expected_role_version, status, is_system, reason, changed, permissions and body idempotency_key, SHALL be ignored regardless of their JSON type and SHALL NOT select backend state. Query values SHALL NOT supply body fields or authority. No required field SHALL default from Me.

#### Scenario: Minimal role and empty permission set

- **WHEN** application_code, code and name are provided with permission_codes omitted, null or []
- **THEN** one creation command carries those fields and an empty permission set, without permission lookup or invented grants

#### Scenario: Description presence remains meaningful

- **WHEN** description is omitted/null or explicitly empty/whitespace-only
- **THEN** the former stays absent while the latter is forwarded as a selected empty string after trimming, even though backend persistence can represent both as null

#### Scenario: Malformed body and forged state

- **WHEN** the body is malformed or a known field has the wrong JSON type, or otherwise valid input contains forged status/system/ID/version/reason fields
- **THEN** malformed known input fails 400 while unknown state fields cannot affect the creation command

### Requirement: Normalize role definition text according to the backend contract

Creation SHALL trim surrounding Unicode whitespace from application_code, code, name and each present description, without lowercasing codes, collapsing internal whitespace or applying profile ASCII-only rules. Normalized application_code SHALL match `[a-z][a-z0-9_]*` in 1–50 ASCII bytes. Normalized role code SHALL match `[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*`, have exactly two segments, start with the selected application_code plus dot and be at most 100 ASCII bytes. Name SHALL contain 1–50 Unicode code points after trimming; present description SHALL contain 0–100. Text SHALL be valid UTF-8 and contain no NUL; internal valid Unicode and non-NUL characters SHALL remain unchanged. Limits on name/description SHALL count runes, not UTF-8 bytes. Local syntax validation SHALL NOT claim that an application exists, is ACTIVE or can host custom roles. Independent business-field failures SHALL accumulate using safe EN/ID/ZH messages without echoing private input.

#### Scenario: Unicode names and normalized code boundaries

- **WHEN** surrounding whitespace is supplied with a valid application/role code, a 50-rune non-ASCII name and a 100-rune description
- **THEN** those normalized values remain valid even when their UTF-8 byte lengths exceed the rune limits, and internal text is preserved

#### Scenario: Invalid definition syntax and limits

- **WHEN** codes are uppercase, cross-application, overlong or have extra/missing segments, or name/description exceed rune bounds or contain NUL/invalid UTF-8
- **THEN** safe localized field errors return without CreateRole and no case folding or character removal hides invalid business input

#### Scenario: Application eligibility remains downstream-owned

- **WHEN** a syntactically valid application code refers to a missing or disabled application, or a protected system application other than IAM
- **THEN** REST performs no eligibility read and preserves the backend creation decision without activating or replacing the application

### Requirement: Normalize initial permission codes as a same-application set

Each permission code SHALL be trimmed, match `[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){2,}`, be at most 150 ASCII bytes, and start with normalized application_code plus dot. REST SHALL copy, sort and deduplicate the normalized codes rather than reject duplicates. Empty values, uppercase/malformed codes and a different application prefix SHALL fail local validation. There SHALL be no new 20-role assignment limit or catalog-page-size limit on permission count; existing HTTP/gRPC size limits remain applicable. Registered membership and eligibility SHALL remain backend-owned, with no ListPermissions call, partial acceptance, permission-definition creation or per-code command. The selected set SHALL NOT require the creator to possess its individual permissions.

#### Scenario: Canonical deduplicated set

- **WHEN** initial permissions contain reordered, repeated and whitespace-padded same-application codes
- **THEN** one CreateRole receives a sorted distinct copied set without mutating caller input or rejecting equivalent duplicates

#### Scenario: Empty and larger initial sets

- **WHEN** the request has no selected permissions or more than 20 valid distinct codes within existing message limits
- **THEN** one command receives the complete selected set without invented defaults, count truncation or a loop over commands

#### Scenario: Invalid and unknown permission codes

- **WHEN** a code is malformed/cross-application or syntactically valid but unregistered
- **THEN** invalid local syntax fails without a command, while unregistered membership is decided by the single backend command without a catalog pre-read or partial success

### Requirement: Require one opaque idempotency key without a creation Version

Creation SHALL require exactly one Idempotency-Key header, preserving its nonblank printable ASCII value of 1–200 bytes as exposed after HTTP parsing, including commas and internal spaces. HTTP clients/parsers can normalize surrounding optional whitespace before the handler; REST SHALL NOT promise preservation of those raw wire bytes or apply additional trimming or whitespace collapsing to the parsed value. Missing, repeated, empty, whitespace-only, overlong, control/non-ASCII values SHALL fail safe 400 with no CreateRole. The parsed value SHALL NOT be split on commas, trimmed further by the application, generated or taken from body/query/Me. Version SHALL NOT be a precondition: unused malformed/repeated HTTP Version values SHALL be ignored. Outgoing command metadata SHALL be copied, inherited version/key removed, and exactly the selected idempotency-key installed without mutating parent metadata. No expected version, reason or caller-selected state SHALL be added to the protobuf payload.

#### Scenario: Exact technical header source

- **WHEN** the parsed key contains commas or internal spaces and body/query/parent metadata provide other keys or versions
- **THEN** the single parsed HTTP key is forwarded opaquely once without application trimming, inherited mutation metadata is removed and caller body/query claims do not select the command key

#### Scenario: HTTP whitespace normalization preserves the parsed key

- **WHEN** HTTP processing normalizes edge whitespace around a key containing a comma and repeated internal spaces
- **THEN** the handler forwards the resulting parsed value unchanged, preserving its comma/internal spaces without reconstructing raw edge whitespace

#### Scenario: Missing repeated and invalid keys

- **WHEN** Idempotency-Key is absent, repeated even identically, blank, beyond 200 bytes or contains a forbidden header character
- **THEN** safe 400 returns without CreateRole or generation of a replacement key

#### Scenario: Creation has no optimistic-version input

- **WHEN** an otherwise valid request omits Version or includes malformed/repeated Version and forged expected version/reason fields
- **THEN** CreateRole dispatches without version/reason preconditions and no actor or target version is inferred

### Requirement: Preserve backend atomic creation and retained replay semantics

Backend SHALL remain authoritative for current actor/method/IAM checks, eligibility of the selected application including eligible ACTIVE IAM, uniqueness, registered same-application permissions, database IDs/numeric role_code and atomic role/mapping/audit/outbox/idempotency persistence. REST SHALL forward one command per eligible request, including caller retries, without local fingerprints/records/replay caches, automatic retries, fallback commands or rollback writes. Equivalent canonical payload/key retries SHALL preserve backend replay behavior after fresh Me/current authority, including the original safe response rather than current mutable role state. Changed retained payload or description presence SHALL preserve the backend idempotency conflict. Expiry, resource-busy, duplicate code and ambiguous commit outcomes SHALL NOT trigger key replacement, hidden retries, GetRole recovery or automatic resubmission. Creation SHALL NOT assign the role, grant application access or change users/sessions.

#### Scenario: New creation and replay

- **WHEN** the backend creates a role or returns a retained original result for an equivalent canonical payload/key
- **THEN** REST returns that command result after one fresh Me and one CreateRole without another write or a refetch of current role state

#### Scenario: Changed intent or current authority

- **WHEN** a retained key is reused with changed content/description presence or the backend denies current authority after Me
- **THEN** the safe conflict/denial returns without replaying local success, changing keys, applying alternate mutations or bypassing authority

#### Scenario: Uncertain commit duplicate or busy resource

- **WHEN** the command returns commit/dependency failure, duplicate-code or resource-busy errors
- **THEN** REST does not retry, inspect the catalog to declare success, compensate mappings or alter user/application state

### Requirement: Return the safe original creation result without invented metadata

Success SHALL be HTTP 200/code SS/message `Role created successfully.` with data containing exactly role and permissions, without changed/replay flags or top-level IDs/versions. Role SHALL have the existing 13 fields id, code, name, description, application_id, application_code, status, is_system, version, role_code, created_at, updated_at and affected_user_count. Role/application IDs SHALL be numeric 1–2147483647; role_code SHALL be a separate positive int32 number; version SHALL be a positive int64 decimal string without float conversion. The original creation snapshot SHALL be ACTIVE, is_system=false and version="1", including retained creation replay. Code and application_code SHALL match normalized request identity. Nullable description/timestamps SHALL remain explicit null when absent; valid present timestamps SHALL become UTC RFC3339 preserving fractional precision. Returned text, affected_user_count and backend permission order SHALL be preserved without response normalization, synthesized count/timestamp or equating role ID with actor/numeric role_code. Permission entries SHALL contain exactly id/application_id/application_code/code/description and belong to the returned role's application; empty permissions SHALL be `[]`. Reading the result SHALL NOT confer permissions or represent assignments/effective access.

#### Scenario: Safe created role and empty mappings

- **WHEN** backend returns its new ACTIVE nonsystem role with nullable metadata and no permissions
- **THEN** the documented role-plus-permissions shape preserves numeric identities, version string "1", explicit null/false/zero values and permissions=[] without generating extra fields

#### Scenario: Permission metadata and code identity

- **WHEN** a valid creation result contains same-application permission mappings with IDs distinct from role/application/actor IDs
- **THEN** only the safe five-field mappings and exact backend text/order return, and role/application code identity matches the normalized creation request

#### Scenario: Original replay after later role changes

- **WHEN** backend returns a retained creation snapshot while the current role may have been edited, disabled or assigned since creation
- **THEN** REST returns the original snapshot without GetRole, refreshing counts/timestamps or local version arithmetic

### Requirement: Reject malformed command success and isolate mutable data

Nil response/role/permission entries, invalid numeric IDs/role_code/version/timestamps, wrong role/application code, non-ACTIVE/system/noninitial creation state, cross-application permissions, duplicate permission IDs/codes or a returned code set different from the normalized requested set SHALL fail safe HTTP 500 with empty error data and no partial result. Optional null metadata SHALL remain valid. REST SHALL NOT fabricate missing data, skip malformed rows or repair/refetch/retry a possibly committed creation. Mapped pointers/collections and outgoing payload/metadata SHALL be independently owned; validating the result SHALL use the original normalized request identity/set, unaffected by dependency mutation.

#### Scenario: Wrong state identity or metadata

- **WHEN** a success is nil or has invalid/wrong role identity, application, initial state, numeric metadata or timestamp
- **THEN** the entire result fails safe 500 without fallback success, a second RPC or compensating write

#### Scenario: Invalid initial permission result

- **WHEN** returned permissions include a nil row, invalid/cross-application/duplicate identity or a missing/extra selected code
- **THEN** no partial role/permission result returns, including when earlier rows were valid

#### Scenario: Independent payload and result ownership

- **WHEN** a dependency changes received pointers/slices/metadata or a caller modifies a mapped result while other requests run
- **THEN** original request identity, parent metadata, dependency response and other request results stay independent

### Requirement: Preserve secure command transport and shared safe errors

CreateRole SHALL reuse the existing verified TLS1.3-or-later connection, one configured environment-owned service credential, original bearer and safe locale/request ID metadata. Caller claims SHALL NOT replace service identity or IAM/method authority. Parent cancellation and the earlier of parent/client deadlines SHALL apply without extension or replacing context; cleanup SHALL remain safe and already-ended contexts SHALL not dispatch a wire RPC. Existing explicit public status/code, registered locale/structured fields, unknown-Reason localized fallback, Retry-After and 504/499 behavior SHALL remain unchanged without raw error/input/credential disclosure, global registry expansion, automatic retry or alternate identity. Returning an error after dispatch SHALL NOT assert that backend rollback occurred.

#### Scenario: Exact secure RoleService dispatch

- **WHEN** an eligible request supplies safe metadata, a selected key and forged service/namespace claims
- **THEN** the exact CreateRole method receives the normalized payload, selected key, original bearer and one configured service credential on the shared verified connection without caller-selected authority

#### Scenario: Encoded failures and context termination

- **WHEN** Me/CreateRole fails with current method/IAM/permission denial, role/application business errors, structured fields, retry guidance, unknown Reason, timeout or cancellation
- **THEN** established safe status/code/locale/field/Retry-After/499/504 behavior applies with no follow-up lookup, retry or private detail leak

### Requirement: Retain browser policy no-store and independent route contracts

POST `/api/v1/roles` SHALL emit Cache-Control no-store on success, replay and early CORS/auth/header/body/dependency failures; allowed POST preflight SHALL finish with zero RPCs. Existing exact-origin CORS SHALL validate supplied Origin without a new mandatory Origin or CSRF proof. Cookies SHALL NOT authenticate the command, be issued/deleted or appear with access/refresh tokens in its result. Standalone creation handlers SHALL have the same cache/cookie policy. POST collection SHALL remain the only versioned creation operation; PUT/PATCH/DELETE creation operations, `/roles/create`, self and unversioned creation aliases SHALL NOT be introduced. Independently authorized PATCH `/api/v1/roles/{role_id}` SHALL update information only, SHALL NOT create roles and SHALL NOT alter POST's exact create grant, required Idempotency-Key or ignored Version behavior. Existing role GET/options/detail permissions, envelopes, ordering, cache and method-specific validation SHALL remain unchanged, as shall permission/application/user/access/assignment/auth/session flows. Concurrent creation/replay/conflict and existing requests SHALL isolate actors, keys, optional presence, normalized sets, metadata, results, locale, failures and cookies on the shared connection.

#### Scenario: Early failures preflight and standalone handling

- **WHEN** a creation request fails early, returns success/replay, or sends an allowed POST preflight, with or without Origin/CSRF/cookie proof
- **THEN** no-store and zero cookie/token effects apply, allowed preflight invokes zero RPCs and no new browser proof is required

#### Scenario: Catalog and absent alias coexistence

- **WHEN** creation coexists with roles GET/options/detail and independent PATCH information update or an unsupported creation method/alias is requested
- **THEN** only POST collection creates roles, PATCH target performs only UpdateRole and existing reads remain independently authorized and read-only

#### Scenario: Mixed concurrent commands and reads

- **WHEN** controlled creation, replay/conflict and existing catalog/user/access/assignment/public requests execute concurrently with distinct inputs and outcomes
- **THEN** each receives only its own data, key/presence/set, authority, metadata, errors and browser effects with correct call order and no data race

#### Scenario: Creation and update preconditions are independent

- **WHEN** POST creation and PATCH update use create-only/update-only actors and omitted, supplied or invalid Version/key headers
- **THEN** creation requires its create grant and one key while ignoring Version, update requires its update grant and one Version with optional valid key, and neither route infers the other's grant or preconditions
