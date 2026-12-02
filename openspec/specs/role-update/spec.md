# role-update Specification

## Purpose

Allow authorized operators to partially update role names and descriptions through the existing backend command while preserving field presence, optimistic concurrency, optional idempotency and safe REST boundaries.

## Requirements

### Requirement: Authorize role updates with one current identity and exact update grant

The service SHALL expose only PATCH `/api/v1/roles/{role_id}` for role information updates to an unrestricted bearer actor with exact `iam.role.update=true`. Each eligible valid request SHALL perform one Me followed by exactly one `/role.v1.RoleService/UpdateRole`. Missing or invalid identity SHALL receive 401; restriction or a missing/false exact grant SHALL receive 403 before semantic business validation and UpdateRole. Transport syntax and technical-header validation can fail earlier. Role admin alone, wildcard/prefix grants, role-read/create/permission-update, permission-catalog read, user/assignment/access grants and caller-supplied authority SHALL NOT substitute for the grant. Update SHALL NOT require read/create grants or a second Me/admin check. Cookies SHALL NOT authenticate it. REST SHALL NOT perform a role/application/permission/assignment/effective-permission lookup before or after the command.

#### Scenario: Non-admin updater without catalog authority

- **WHEN** an unrestricted non-admin has only iam.role.update and submits a valid information update
- **THEN** one Me precedes one UpdateRole without GetRole, catalog lookups, a create/read grant or a second authority call

#### Scenario: Denial precedes semantic validation

- **WHEN** a restricted actor or an actor with missing/false/wildcard/unrelated grants supplies syntactically valid input with invalid name/description
- **THEN** 403 returns after Me without exposing business validation or dispatching UpdateRole

#### Scenario: Authentication and forged identity

- **WHEN** bearer is absent or Me fails/returns invalid identity, including with cookies or body/query/service claims
- **THEN** no role command or alternate identity fallback occurs, and missing bearer invokes zero RPCs

### Requirement: Select the target only from the bounded numeric role path

role_id SHALL come exclusively from the path as ASCII decimal digits representing 1–2147483647, accepting leading zeros and forwarding its numeric value. Zero, signs, whitespace, fractions, non-ASCII digits, overflow, string codes and labels SHALL fail safe 400 without UpdateRole. Body/query target, actor ID, numeric role_code and application identity SHALL NOT select or override the target. Syntax validation SHALL NOT disclose target existence. GET `/roles/options` SHALL retain its existing literal route and SHALL NOT become an update alias.

#### Scenario: Independent identities

- **WHEN** path 00010, actor ID 7, numeric role_code 3 and forged body/query role IDs are distinct
- **THEN** UpdateRole receives role_id 10 and authenticated authority remains actor 7

#### Scenario: Invalid path and literal options

- **WHEN** a target is zero, overlong/overflowing, signed, a Unicode number, options or a role code
- **THEN** no UpdateRole dispatch occurs and GET options retains its existing protected catalog behavior

### Requirement: Select only present editable strings and derive a nonempty mask

Body SHALL be one non-null JSON object with optional nullable string name and description. Omitted/null fields SHALL mean unchanged; a present string SHALL select that field even when empty. At least one field SHALL be selected; `{}`, all-null and unknown-only objects SHALL fail safe 400 rather than return a local no-op. Empty/malformed/invalid-UTF-8 bodies, scalar/array/null roots and incorrect types for known fields SHALL fail safe 400 without a new Content-Type requirement. Unknown fields SHALL be ignored regardless of JSON type, including field_mask, id/role_id/role_code, code, application_id/application_code, status/is_system, permission_codes/permissions, version/expected_role_version, reason, changed and idempotency_key. Query values SHALL NOT supply missing fields or preconditions. Outbound field_mask SHALL contain each selected editable field exactly once, in name then description order, and no other paths; protobuf optional string presence SHALL match it exactly.

#### Scenario: One or both selected fields

- **WHEN** name alone, description alone or both are supplied as strings, including description=""
- **THEN** the single command contains only those optional values and their exact nonempty name/description mask

#### Scenario: Null omitted and empty selection

- **WHEN** description is omitted/null alongside a selected name, or every editable field is omitted/null
- **THEN** description remains absent from the first command while empty selections fail 400 without any command

#### Scenario: Body types and forged immutable intent

- **WHEN** malformed/invalid-UTF-8 JSON or incorrect known types are submitted, or valid editable text accompanies caller masks/status/code/permissions/version/key of arbitrary JSON types
- **THEN** invalid known input fails 400 and forged unknown fields cannot select mutations, preconditions or additional mask paths

### Requirement: Normalize selected role text without applying profile rules

Selected strings SHALL be trimmed of surrounding Unicode whitespace without collapsing internal whitespace or filtering valid Unicode characters. Selected name SHALL contain 1–50 Unicode code points after trimming; selected description SHALL contain 0–100. Text SHALL be valid UTF-8 and contain no NUL. An empty/whitespace-only selected name SHALL fail; an empty/whitespace-only selected description SHALL remain present as empty string and request clearing to backend SQL NULL. Omitted/null description SHALL not clear it. Independent semantic text failures SHALL accumulate as safe localized EN/ID/ZH fields without echoing input. Validation SHALL apply only to selected request text, not unselected historical response values.

#### Scenario: Unicode boundaries and internal whitespace

- **WHEN** selected name contains 50 non-ASCII runes and description 100 runes with permitted internal whitespace and padded edges
- **THEN** trimmed values retain Unicode/internal whitespace and pass even if UTF-8 byte lengths exceed rune limits

#### Scenario: Clear versus unchanged description

- **WHEN** description is an empty/whitespace-only string or omitted/null
- **THEN** the string selects an empty protobuf description plus mask for backend clear, while omitted/null contributes no description mutation

#### Scenario: Independent invalid text

- **WHEN** selected fields are over rune bounds, name is blank, or text contains NUL/invalid UTF-8
- **THEN** safe 400 returns without UpdateRole and independent semantic field errors use the established locale behavior

### Requirement: Require role version and accept an optional opaque idempotency key

Version SHALL be exactly one HTTP header with ASCII decimal digits representing 1–9223372036854775807; leading zeros SHALL be accepted. Missing/repeated/empty/zero/signed/whitespace-bearing/comma-combined/nondecimal/overflow values SHALL fail safe 400. It SHALL select a present expected_role_version protobuf value, never a user auth_version, Me version or gRPC version metadata. Idempotency-Key SHALL be optional; absent means no command key. If supplied, exactly one nonblank printable-ASCII value of 1–200 bytes SHALL be required. Repeated even identical, empty/whitespace-only, overlong or control/non-ASCII keys SHALL fail safe 400. Commas and internal spaces SHALL remain opaque key content without splitting or application trimming; HTTP parsing can already normalize edge optional whitespace. Body/query/parent metadata SHALL NOT supply preconditions. Inherited outgoing version and idempotency-key SHALL be removed from a copy; exactly one selected key SHALL be installed only when supplied. REST SHALL NOT generate a key or default/increment a version.

#### Scenario: Mandatory large precise version and no key

- **WHEN** a valid Version above 2^53 or with leading zeros is supplied and Idempotency-Key is absent
- **THEN** its exact parsed integer is present in expected_role_version and no command key/version metadata is sent

#### Scenario: Opaque optional key and metadata isolation

- **WHEN** a single parsed key contains commas/internal spaces while parent metadata/body/query contains other keys/versions
- **THEN** exactly the parsed HTTP key accompanies the payload version, unrelated safe metadata is retained and parent metadata is unchanged

#### Scenario: Invalid or duplicate technical headers

- **WHEN** Version is missing/invalid/repeated or an optional supplied key is invalid/repeated
- **THEN** safe localized header-field errors return without UpdateRole, replacement key generation or body/query fallback

### Requirement: Preserve backend protection version checks and authoritative no-op behavior

Backend SHALL remain authoritative for current method/IAM/permission checks, target existence, protected system and legacy roles, custom IAM role eligibility and system application protection, eligibility and version comparison. REST SHALL allow syntactically valid updates to reach the backend without local ACTIVE-role/application restrictions; existing custom roles in DISABLED applications SHALL not be denied solely by REST. New stale requests SHALL preserve VERSION_CONFLICT before no-op, including same-value input. A valid same-value request SHALL still dispatch once and return backend changed=false; REST SHALL NOT short-circuit based on local comparisons. Effective writes, one-step role version increment, NO_OP audit without version/event changes, and no changes to user/auth versions, sessions, assignments, permissions or access SHALL remain backend-owned.

#### Scenario: New same-value and stale same-value requests

- **WHEN** the backend accepts an unkeyed same-value request with current version or rejects the same values with a stale version
- **THEN** REST returns changed=false with the original role or the safe version conflict respectively, after exactly one UpdateRole and without local no-op success

#### Scenario: Protected roles and disabled business state

- **WHEN** a protected system or legacy role is targeted even for a nominal no-op, or an eligible custom role belongs to a disabled business application or is DISABLED
- **THEN** REST preserves backend protection/eligibility decisions without a pre-read, invented ACTIVE requirement, activation or alternate mutation

### Requirement: Preserve optional keyed replay conflicts and uncertain outcomes

Keyed updates SHALL preserve backend idempotency scope of verified actor, exact method, target role and key, and normalized selected text/presence/expected version fingerprint. Fresh authority SHALL precede retained replay; retained replay SHALL precede current version comparison. Backend original safe response retained for 24 hours SHALL be returned unchanged by REST even after subsequent target changes. Changed retained intent SHALL preserve IDEMPOTENCY_CONFLICT; independent targets SHALL remain independent. REST SHALL perform one UpdateRole per eligible caller request, including retries, without local records/fingerprints/replay caches, automatic retry/refetch, compensation, key replacement or status/permission fallback. Backend SHALL own atomic role/version/audit/outbox/key persistence, expiry and resource-busy handling. A post-dispatch error SHALL NOT claim certain rollback.

#### Scenario: Original keyed replay after later mutations

- **WHEN** an equivalent normalized payload/presence/version/key request receives the retained original response after fresh authority despite newer target state
- **THEN** REST returns that original role and changed value without GetRole, refreshing counts/timestamps or replacing the key

#### Scenario: Changed intent independent scope and current denial

- **WHEN** retained content/presence/version changes, a key is reused on another role, or current authority is denied
- **THEN** backend conflict/independent-target/denial outcomes remain authoritative with one command and no local success fallback

#### Scenario: Uncertain commit or busy resource

- **WHEN** UpdateRole returns commit uncertainty, dependency failure, timeout or resource-busy
- **THEN** the safe error returns without automatic resubmission, read recovery or compensating write

### Requirement: Return the safe role and explicit changed value from the original command

Success SHALL be HTTP 200/code SS/message `Role updated successfully.` with data containing exactly role and changed, including boolean false. Role SHALL contain exactly id, code, name, description, application_id, application_code, status, is_system, version, role_code, created_at, updated_at and affected_user_count. Role/application IDs SHALL be numeric 1–2147483647 and role.id SHALL equal the numeric path target; role_code SHALL be a separate positive int32 number. Version SHALL be a positive int64 decimal string without float conversion. Description and timestamps SHALL remain explicit null when absent; valid present timestamps SHALL become UTC RFC3339 preserving fractional precision. Backend text, ACTIVE/DISABLED status, counts and changed SHALL be preserved without response normalization, local version arithmetic or current-state refetch. Historical unselected text SHALL not be subject to new-input validation. No permissions, replay flag, reason, credentials or extra top-level IDs/versions SHALL be added.

#### Scenario: Changed and unchanged precise responses

- **WHEN** a valid role with distinct actor/path/role_code identities, nullable metadata and a version above 2^53 returns changed true or false
- **THEN** the documented role-plus-changed response preserves exact numeric/string/null/boolean values without extra fields

#### Scenario: Historical disabled role and retained snapshot

- **WHEN** a valid backend result contains DISABLED status, unselected historical text, absent timestamps or retained older metadata
- **THEN** those safe original values return without creation-only ACTIVE/version-1 checks or an attempt to obtain current state

### Requirement: Fail malformed command success wholly and isolate request data

Nil response/role, wrong target, invalid role/application IDs, role_code, version, status or present timestamp SHALL fail safe HTTP 500 with empty error data. REST SHALL NOT fabricate a missing role, omit false, produce partial success, refetch, retry or compensate. Outgoing selected pointers/mask/metadata, original request identity and mapped nullable response values SHALL remain independently owned across dependency/caller mutation and concurrent requests.

#### Scenario: Malformed or wrong-target success

- **WHEN** success lacks the role or has invalid/wrong identity, version/status/role_code or timestamp
- **THEN** safe 500 returns without partial role data, a second RPC or a claimed rollback

#### Scenario: Payload metadata and response ownership

- **WHEN** a dependency mutates received optional pointers/mask/metadata or a caller modifies a mapped response
- **THEN** original target/preconditions/selected input, parent metadata, dependency response and other requests remain independent

### Requirement: Preserve secure transport browser policy errors and existing routes

UpdateRole SHALL reuse the verified TLS1.3-or-later connection, one configured environment-owned service credential, original bearer, safe locale/request ID metadata, parent cancellation and the earlier parent/client deadline. Caller claims SHALL NOT choose service/method/IAM identity; already-ended contexts SHALL not dispatch a wire command. Existing public status/code, structured field/registered locale, unknown-Reason localized fallback, Retry-After and context 499/504 mappings SHALL remain intact without raw internals/input/secret leakage or expanded global registries. PATCH target SHALL emit Cache-Control no-store on success/no-op/replay and early CORS/auth/path/header/body/dependency failure, including standalone handling; allowed PATCH preflight SHALL use zero RPCs. Supplied Origin SHALL retain exact-origin validation without making Origin/CSRF proof mandatory. No cookies SHALL be used/issued/deleted and no access/refresh tokens SHALL return. Existing GET/options/detail/HEAD and POST creation SHALL retain their contracts. Information update SHALL NOT perform status or permission replacement; no PUT/DELETE/collection-PATCH or action/self/unversioned information aliases SHALL be added. Independently authorized PATCH `/api/v1/roles/{role_id}/status` SHALL coexist as a separate ChangeRoleStatus operation without changing information update name/description presence, exact update grant, required Version, optional Idempotency-Key or role-plus-changed response. Independently authorized PUT `/api/v1/roles/{role_id}/permissions` SHALL coexist as a separate ReplaceRolePermissions operation requiring exact iam.role.permission.update, Version and Idempotency-Key; information PATCH SHALL retain exact iam.role.update, optional key and information-only intent. Concurrent updates, permission replacements and existing public/catalog/creation/user/access/assignment operations SHALL isolate actors, targets, versions, optional keys/presence, metadata, locale, results, errors and browser effects.

#### Scenario: Exact wire dispatch and safe errors

- **WHEN** an eligible request or its dependencies exercise exact method/IAM denial, role/application business errors, structured locale fields, unknown Reason, Retry-After, deadline or cancellation
- **THEN** the shared secure identity/connection and established safe errors/499/504 apply without retry, extended deadlines or alternate identity

#### Scenario: Early browser failure preflight and standalone policy

- **WHEN** PATCH succeeds/fails with Origin absent/allowed/denied, only cookies, missing bearer, invalid input, allowed preflight or standalone handling
- **THEN** no-store and zero cookie/token effects apply; supplied Origin is validated and allowed preflight performs zero RPCs

#### Scenario: Independent route semantics under concurrency

- **WHEN** updates/no-ops/replays/conflicts run simultaneously with GET/HEAD, POST creation, separate PATCH target/status and existing flows using distinct grants and preconditions
- **THEN** each route retains its own authority/header rules and one protected Me, public routes retain zero Me and no data/metadata/cookie leakage or data race occurs

#### Scenario: Same update grant with independent command inputs

- **WHEN** an actor with iam.role.update invokes information PATCH or status PATCH
- **THEN** each uses one Me and only its own command; information update keeps name/description-only intent and an optional key, status requires a key, and a body status field never turns information update into ChangeRoleStatus

#### Scenario: Permission replacement does not alter information update

- **WHEN** update-only and permission-update-only actors invoke information PATCH and PUT target/permissions with omitted or supplied Version/key
- **THEN** each operation enforces its own exact grant and payload, information PATCH retains required Version and optional key, replacement requires both, and neither performs the other's command or infers its authority
