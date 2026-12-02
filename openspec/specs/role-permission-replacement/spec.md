# role-permission-replacement Specification

## Purpose

Allow authorized operators to replace or explicitly clear a role's complete permission mapping through the existing backend command, preserving exact authority, required intent, concurrency and original idempotent outcomes.

## Requirements

### Requirement: Authorize one replacement command with exact permission update authority

The service SHALL expose only PUT `/api/v1/roles/{role_id}/permissions` for this operation to an unrestricted bearer actor with exact `iam.role.permission.update=true`. Each eligible valid request SHALL perform one Me followed by exactly one `/role.v1.RoleService/ReplaceRolePermissions`. Missing/invalid identity SHALL receive 401; restricted actors or missing/false exact grants SHALL receive 403 before semantic permissions/reason validation or dispatch. Transport syntax/path/header validation can fail earlier. Admin role alone, wildcard/prefix grants, iam.role.update/read/create, permission-catalog read, user/assignment/access grants and caller authority claims SHALL NOT substitute. Selected permissions SHALL NOT have to be possessed by the caller. Cookies SHALL NOT authenticate the request. No additional Me, admin gate, role/application/permission/assignment/effective-permission lookup or mutation RPC SHALL run before or after replacement.

#### Scenario: Non-admin replacer without read or selected grants

- **WHEN** an unrestricted non-admin has only iam.role.permission.update and submits a valid final permission set whose individual grants they do not hold
- **THEN** one Me precedes one ReplaceRolePermissions without read/update/create authority, admin membership or catalog lookup

#### Scenario: Exact grant and semantic denial ordering

- **WHEN** a restricted actor or an actor with missing/false/wildcard/unrelated grants supplies valid transport input but invalid semantic permissions/reason
- **THEN** 403 returns after Me without semantic field disclosure or command dispatch

#### Scenario: Authentication and forged authority

- **WHEN** bearer is absent, Me fails/returns invalid identity, or cookies/body/query/service claims attempt to select authority
- **THEN** no command or alternate identity fallback occurs, and absent bearer performs zero RPCs

### Requirement: Select the role exclusively from a bounded numeric path

role_id SHALL come only from path ASCII decimal digits representing 1–2147483647, accepting leading zeros and forwarding the numeric value. Zero, signs, whitespace, fractions, Unicode digits, overflow, string codes, labels and options SHALL fail safe 400 without replacement. Actor ID, body/query identity, numeric role_code and application identity SHALL NOT replace the target. Path syntax validation SHALL NOT disclose role existence or turn GET options into a replacement alias.

#### Scenario: Separate actor target and role code

- **WHEN** actor 7 submits path 00010 with body/query role IDs and numeric role_code 3
- **THEN** authenticated actor remains 7 and the single command targets numeric role 10

#### Scenario: Invalid target and literal options

- **WHEN** path is zero, signed, spaced, non-ASCII, a role code, options or beyond PostgreSQL integer range
- **THEN** no ReplaceRolePermissions dispatch occurs and existing GET options retains its read contract

### Requirement: Require explicit complete permission set intent and an audit reason

Body SHALL be one non-null UTF-8 JSON object with required non-null object permissions and required string reason. permissions SHALL contain an optional nullable array of string codes. Missing/null permissions SHALL be invalid intent, never a default clear. Present `permissions: {}`, `permissions: {"codes": null}` and `permissions: {"codes": []}` SHALL each select an empty final set and clear all mappings through the backend. Nonempty codes SHALL replace the entire set, without merging with existing mappings. Missing/null reason SHALL fail semantic validation. Empty/malformed/invalid-UTF-8 bodies, scalar/array/null roots, wrong known field types or null/nonstring code elements SHALL fail safe 400 without a new Content-Type requirement. Unknown root/set members SHALL be ignored regardless of JSON type, including root permission_codes, IDs, application identity, name/description/status/is_system, field_mask, version/expected_role_version, idempotency_key and changed. Query values SHALL NOT supply body intent or preconditions. An outbound PermissionSet SHALL remain present even when its codes are empty.

#### Scenario: Omitted intent cannot erase mappings

- **WHEN** permissions is omitted/null or only root permission_codes/query codes are supplied with a reason
- **THEN** safe 400 returns without command or interpreting missing intent as a clear

#### Scenario: Explicit empty set and full replacement

- **WHEN** permissions is an empty object, has codes omitted/null/[], or contains a nonempty string array
- **THEN** one command carries a present PermissionSet containing the empty or complete selected set, without pre-read, merge or per-code writes

#### Scenario: Known types and forged mutation fields

- **WHEN** permissions/codes/reason has a wrong type, a code element is null/nonstring, or valid intent accompanies arbitrary unknown root/set members
- **THEN** invalid known input fails 400 and unknown members cannot choose target, state, authority, version, key or extra mutations

### Requirement: Canonicalize permission codes and bounded Unicode reason safely

Each selected code SHALL be trimmed of surrounding Unicode whitespace, match `[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){2,}` and contain at most 150 ASCII bytes. Blank, uppercase, malformed, NUL or invalid-UTF-8 codes SHALL fail safely without case folding or character removal. Codes SHALL be copied, sorted and deduplicated; reordered/repeated/padded equivalent sets SHALL remain equivalent. There SHALL be no new 20-item or catalog-page limit; existing transport size limits SHALL still apply. Registered membership and matching both target application ID and namespace SHALL remain backend-owned, without accepting a caller application field or pre-reading target/catalog data. Reason SHALL trim surrounding Unicode whitespace, then contain 3–500 valid Unicode code points without NUL; internal valid text/whitespace SHALL be preserved. Reason SHALL remain audit-only, absent from success output and new logs/error echoes. Independent semantic failures SHALL accumulate in safe EN/ID/ZH fields, using permissions for absent set, permissions.codes for invalid codes and reason for invalid reason.

#### Scenario: Canonical set larger than twenty

- **WHEN** more than 20 valid distinct codes include reordered duplicates and padded edges within existing message limits
- **THEN** one command receives the complete sorted distinct copied set without truncation or caller-input mutation

#### Scenario: Local syntax and backend membership

- **WHEN** codes are locally malformed, or syntactically valid codes are unregistered or belong to another target application
- **THEN** syntax fails locally while membership/application eligibility is decided by the single backend command without lookup, partial acceptance or permission creation

#### Scenario: Unicode reason and independent errors

- **WHEN** reason has 3 or 500 Unicode runes after trimming, or an invalid reason accompanies absent/invalid permissions
- **THEN** valid reason preserves internal text regardless of UTF-8 byte count, while independent semantic fields accumulate safely without input echo or command

### Requirement: Require exactly one version and one opaque idempotency key

Version SHALL be exactly one parsed HTTP value of ASCII decimal digits in 1–9223372036854775807, accepting leading zeros without loss of integer precision. Missing/repeated/empty/zero/signed/spaced/fractional/comma-combined/nondecimal/overflow values SHALL fail safe 400. Idempotency-Key SHALL be exactly one parsed nonblank printable-ASCII value of 1–200 bytes; absent/repeated even identically/blank/overlong/control/non-ASCII values SHALL fail safe 400. Commas and internal spaces SHALL remain opaque key content without splitting or application trimming; HTTP parsing can normalize edge OWS. Body/query/Me/parent metadata SHALL NOT supply either precondition. Expected role version SHALL be present in protobuf payload, never a user/auth version or outgoing version metadata. Outgoing metadata SHALL be copied, inherited version/idempotency-key removed and exactly one selected key installed, preserving unrelated safe metadata and parent ownership. REST SHALL NOT generate/replace keys or default/increment versions.

#### Scenario: Large precise version and opaque key

- **WHEN** Version is above 2^53, has leading zeros or reaches positive int64 maximum, and the key contains commas/internal spaces
- **THEN** exact parsed expected_role_version and one parsed unchanged key reach the command without arithmetic or metadata version

#### Scenario: Missing repeated or invalid headers

- **WHEN** either required header is absent/invalid or repeated even identically, including otherwise valid explicit-clear or same-set input
- **THEN** safe header-field errors return without command, body/query fallback or generated replacement

#### Scenario: Parent mutation metadata isolation

- **WHEN** parent metadata contains unrelated safe values plus different version/key entries
- **THEN** command replaces only mutation metadata on a copy and parent values remain unchanged

### Requirement: Preserve authoritative protection stale ordering and mapping effects

Backend SHALL remain authoritative for current actor/method/IAM checks, role existence, protected system and legacy roles, custom IAM role eligibility and system application protection, registered same-application membership, eligibility, locks and version comparison. REST SHALL NOT deny an otherwise eligible custom role solely for DISABLED role/business-application status or apply creation-only ACTIVE/version-1 rules. New stale requests SHALL preserve VERSION_CONFLICT before no-op, including same-set/empty-on-empty intent. Valid new same-set requests SHALL still dispatch once and return backend changed=false, with backend-owned NO_OP audit and no version/event changes. Effective replacement/clear SHALL preserve one backend role-version increment and atomic mapping/version/audit/outbox/key persistence. REST SHALL issue no writes to users/auth versions, sessions/refresh, assignments, application access, role information/status or permission definitions. The next authoritative effective-permission evaluation and contributions from overlapping eligible roles SHALL remain backend-owned, without a promise of global logout or complete user access revocation.

#### Scenario: Effective replacement clear and same-set no-op

- **WHEN** backend accepts replacement/clear with changed=true or a current-version same-set/empty-on-empty command with changed=false
- **THEN** the original result returns after one command without local comparison, extra side effects or local version increment

#### Scenario: Stale no-op and protected target

- **WHEN** a new same-set request is stale, or a protected system or legacy role is targeted even with unchanged mappings
- **THEN** backend conflict/protection remains authoritative rather than local no-op success

#### Scenario: Disabled application and access boundary

- **WHEN** backend accepts an eligible custom role in a DISABLED business application or replaces mappings used by overlapping roles
- **THEN** REST preserves the result without activating state, changing assignments/access/sessions or computing effective user grants

### Requirement: Preserve retained original replay conflicts and uncertain outcomes

Idempotency scope SHALL remain verified actor + exact full method + target role + selected key, with normalized reason, canonical final code set and expected-version/presence fingerprint. Fresh authority SHALL precede retained replay, and replay SHALL precede current version comparison. Equivalent retries SHALL return the original safe backend role/permissions/changed retained for 24 hours even after later role/mapping changes. Changed retained set/reason/version SHALL preserve IDEMPOTENCY_CONFLICT; other targets SHALL remain independently scoped. Each eligible caller attempt SHALL perform one fresh Me and one command, without local fingerprints/records/replay cache, automatic retry/refetch, key replacement, compensation or alternate mutation. Expiry, resource-busy, dependency and uncertain-commit outcomes SHALL remain backend-owned. A post-dispatch error SHALL NOT claim certain rollback.

#### Scenario: Equivalent normalized retry after later changes

- **WHEN** padded/reordered/duplicated equivalent codes and normalized reason/version/key receive a retained original result after fresh authority despite newer state
- **THEN** REST returns the original role/permissions/changed without current-state repair, GetRole or another command

#### Scenario: Changed intent independent targets and current denial

- **WHEN** retained final set/reason/version changes, another role reuses a key, or current authority is withdrawn
- **THEN** backend conflict/independent-target/denial outcomes remain intact without cached local success or alternate identity

#### Scenario: Possibly committed failure

- **WHEN** replacement returns busy, timeout, dependency failure or commit uncertainty
- **THEN** the safe error returns without automatic resubmission, compensation or assertion that mappings were rolled back

### Requirement: Return the original safe role permission set and explicit changed value

Success SHALL be HTTP 200/code SS/message `Role permissions replaced successfully.` with data containing exactly role, permissions and changed, including false. Role SHALL contain exactly id, code, name, description, application_id, application_code, status, is_system, version, role_code, created_at, updated_at and affected_user_count. Role/application IDs SHALL be numeric 1–2147483647; role.id SHALL match the original numeric path target. role_code SHALL remain a separate positive int32 number. Version SHALL be a positive int64 decimal string without floating-point conversion or arithmetic relative to expected/current version. Nullable description/timestamps SHALL remain explicit null; valid present timestamps SHALL use UTC RFC3339 preserving fractional precision. Each permission SHALL contain exactly id, application_id, application_code, code and description, with positive PostgreSQL-range IDs and the returned role's application ID/code. Returned codes SHALL exactly equal the original normalized selected set, with no duplicate IDs/codes. Empty permissions SHALL be [] rather than null. Backend permission order, historical safe text, counts, status and changed SHALL be preserved without new-input validation, creation-only rules, refetch or synthesized metadata. No reason, replay flag, credentials, effective grants or extra top-level IDs/versions SHALL return.

#### Scenario: Precise result and clear response

- **WHEN** backend returns a valid role with version above 2^53, nullable metadata, changed true/false and no final permissions
- **THEN** the three-field data object preserves the safe role, exact string/null/false/zero values and permissions=[]

#### Scenario: Original ordered metadata and retained role

- **WHEN** backend returns a retained DISABLED role with historical text and an ordered same-application final permission set
- **THEN** exact safe original text/order/counts/changed return without ACTIVE/version-1 checks or current-state lookup

### Requirement: Reject malformed success wholly and isolate request data

Nil response/role/permission entries, wrong target, invalid role/application/permission IDs, role_code/version/status/timestamps, cross-application mappings, duplicate permission IDs/codes or missing/extra selected codes SHALL fail safe HTTP 500 with empty error data. Nullable metadata SHALL remain valid. REST SHALL NOT fabricate a missing result, skip malformed rows, omit false, return partial success, refetch, retry or compensate. Original target/canonical set/preconditions, outbound PermissionSet/codes/version pointers, metadata and mapped nullable results/collections SHALL remain independently owned across dependency/caller mutation and simultaneous requests.

#### Scenario: Malformed identity role metadata or permission result

- **WHEN** a nominal success is missing/malformed, targets another role or has nil/cross-app/duplicate/missing/extra permissions
- **THEN** the entire result fails safe 500 without partial data, additional RPCs or a rollback claim

#### Scenario: Dependency mutation and response ownership

- **WHEN** a dependency mutates received set/codes/version/metadata or a caller edits a mapped result while other requests execute
- **THEN** original validation target/set/preconditions, parent input/metadata, dependency result and other requests remain independent

### Requirement: Preserve secure transport safe errors browser policy and existing routes

ReplaceRolePermissions SHALL reuse verified TLS1.3-or-later transport, one environment-owned configured service credential, original bearer and safe locale/request ID metadata with parent cancellation and the earlier parent/client deadline. Caller claims SHALL NOT select service/method/IAM authority; already-ended contexts SHALL not dispatch a wire command and nil context/request/response guards and cleanup SHALL remain safe. Existing explicit public status/code, registered locales, structured fields, unknown-Reason localized fallback, Retry-After and cancellation/deadline 499/504 mappings SHALL remain intact without raw internal/reason/credential disclosure, expanded global registries or retry. The exact target/permissions path SHALL emit Cache-Control no-store on success/no-op/replay and early CORS/auth/path/header/body/dependency failure, including malformed targets, configured API prefixes, existing case/trailing-slash handling and standalone handlers, without broadening unrelated descendants or legacy ListUsers policy. Allowed PUT preflight SHALL perform zero RPCs; supplied Origin SHALL retain exact-origin validation without mandatory Origin/CSRF proof. Cookies SHALL not authenticate or be issued/deleted; access/refresh tokens SHALL not return. Existing catalog GET/HEAD, creation POST, information PATCH and status PATCH SHALL retain independent payloads, grants, headers, browser policy and call order. No GET/POST/PATCH/DELETE permissions, collection-permissions, grant/revoke/action/self/unversioned replacement aliases SHALL be added. Concurrent new/no-op/replay/conflict and existing public/catalog/user/assignment/access operations SHALL isolate authority, target, set presence/codes, reason, key/version, metadata/locale, results/errors and browser effects.

#### Scenario: Exact wire identity payload and safe failures

- **WHEN** valid requests or dependency failures exercise method/IAM/current-authority denial, RNF/SRP/SAP/IPS/VC/IC/RB, structured/fallback/retry guidance or context termination
- **THEN** the exact ReplaceRolePermissions method receives only role_id, present permissions, reason and present expected_role_version with one selected key on the shared verified connection, or the established safe error/499/504 returns without extra RPCs or identity fallback

#### Scenario: Early no-store preflight and standalone handling

- **WHEN** replacement succeeds/fails with absent/allowed/denied Origin, cookie-only/missing bearer, invalid target/input, allowed PUT preflight or configured-prefix standalone handling
- **THEN** no-store and zero cookie/token effects apply, allowed preflight performs zero RPCs and unrelated descendant/cache policies remain unchanged

#### Scenario: Independent routes and concurrent requests

- **WHEN** replacement/clear/no-op/replay/conflict executes concurrently with role reads/creation/information/status and existing public/user/access/assignment flows, or unsupported aliases are requested
- **THEN** each route keeps its exact authority and preconditions with one protected Me, zero public Me, no alternate command and no data/metadata/cookie leak or race
