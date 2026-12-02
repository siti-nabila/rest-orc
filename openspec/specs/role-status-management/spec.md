# role-status-management Specification

## Purpose

Allow authorized operators to activate or disable existing role definitions through the authoritative backend command while preserving current authority, optimistic concurrency, mandatory idempotency and safe compact REST results.

## Requirements

### Requirement: Authorize one role status command with current identity and exact update grant

The service SHALL expose only PATCH `/api/v1/roles/{role_id}/status` for this status command, to an unrestricted bearer actor with exact `iam.role.update=true`. Each eligible valid request SHALL perform one Me then exactly one `/role.v1.RoleService/ChangeRoleStatus`. Missing/invalid identity SHALL receive 401; restricted actors or missing/false exact grants SHALL receive 403 before semantic field validation or dispatch. Transport syntax/path/header validation can fail earlier. Admin role alone, wildcard/prefix/read/create/permission-update/user/assignment/access grants, cookies and caller authority claims SHALL NOT substitute. Status change SHALL NOT require a read/create grant, second Me, admin-role gate or role/application/permission/assignment lookup. Target SHALL come only from ASCII decimal path role_id in 1–2147483647, accepting leading zeros; invalid numeric syntax, overflow, labels/codes and options SHALL fail 400 without command. Actor ID, body/query ID and numeric role_code SHALL NOT select the target.

#### Scenario: Non-admin update-only actor with separate target

- **WHEN** actor 7 has only iam.role.update and requests path 00010 with forged body/query identity
- **THEN** one Me precedes one ChangeRoleStatus for numeric role 10, without extra authority or existence reads

#### Scenario: Denial before semantic fields

- **WHEN** a restricted actor or an actor with missing/false/unrelated/wildcard grants supplies valid transport input but invalid status/reason
- **THEN** 403 returns after Me without semantic error disclosure or ChangeRoleStatus

#### Scenario: Invalid authentication or target

- **WHEN** bearer is absent, Me fails/returns invalid identity, or a parsed target is zero, signed, whitespace-bearing, non-ASCII, a code or beyond PostgreSQL integer range
- **THEN** no command or identity/target fallback occurs, and absent bearer performs zero RPCs

### Requirement: Accept only explicit status and a bounded Unicode audit reason

Body SHALL be one non-null UTF-8 JSON object with required string status and reason; missing/null fields SHALL fail semantic validation, while incorrect known types, malformed/empty/invalid-UTF-8 bodies and scalar/array/null roots SHALL fail safe 400 without a new Content-Type requirement. Status SHALL be exactly ACTIVE or DISABLED, without trim/case folding. Reason SHALL be trimmed of surrounding Unicode whitespace then contain 3–500 Unicode code points, valid UTF-8 and no NUL; internal text/whitespace and valid non-NUL Unicode SHALL be preserved. Independent semantic failures SHALL accumulate as safe EN/ID/ZH field errors without echoing input. Unknown fields SHALL be ignored regardless of JSON type, including IDs, code/application identity, name/description, is_system, permissions/permission_codes, field_mask, expected_role_version/version, idempotency_key and changed. Query fields SHALL NOT supply body or preconditions. No default status/reason SHALL be inferred from Me, target state or technical headers.

#### Scenario: Both literal states with Unicode reason boundaries

- **WHEN** status is ACTIVE or DISABLED and reason has Unicode edge whitespace, permitted internal text and 3 or 500 runes after trimming
- **THEN** one command receives the literal status and normalized reason even when UTF-8 byte length exceeds the rune count

#### Scenario: Missing null and invalid fields

- **WHEN** status/reason is missing/null, status is lowercase/padded/unsupported, or normalized reason is below 3/above 500 runes or contains NUL/invalid UTF-8
- **THEN** safe localized 400 returns with independent semantic fields and no command, without status repair or profile ASCII-only filtering

#### Scenario: Forged state and technical sources

- **WHEN** valid status/reason accompanies arbitrary-type immutable/technical fields or body is malformed/wrongly typed
- **THEN** unknown fields cannot change target/version/key/authority, and malformed known input fails 400 without command

### Requirement: Require one role version and one opaque idempotency key

Version SHALL be exactly one parsed HTTP value consisting of ASCII decimal digits in 1–9223372036854775807, accepting leading zeros and preserving integer precision. Missing/repeated/empty/zero/signed/spaced/fractional/comma-combined/nondecimal/overflow values SHALL fail safe 400. Idempotency-Key SHALL be exactly one parsed nonblank printable-ASCII value of 1–200 bytes; absent/repeated even identically/blank/overlong/control/non-ASCII values SHALL fail safe 400. Parsed comma/internal-space key content SHALL remain opaque, without splitting or application trimming; HTTP processing can normalize edge OWS before parsing. REST SHALL NOT generate a key or infer either precondition from body/query/Me/parent metadata. Expected role version SHALL be present in protobuf payload and SHALL NOT be a user/auth version or outgoing version metadata. Outgoing metadata SHALL be copied, inherited version/key removed and exactly one selected key installed while preserving unrelated safe metadata and parent ownership.

#### Scenario: Maximum precise version and opaque required key

- **WHEN** Version exceeds 2^53 or reaches positive int64 maximum and key contains commas/internal spaces within its bounds
- **THEN** the exact parsed version becomes present expected_role_version and the selected parsed key is forwarded once without arithmetic, generated replacement or metadata version

#### Scenario: Missing repeated and invalid headers

- **WHEN** either required header is absent/invalid or repeated even identically
- **THEN** safe field errors return without command or body/query/parent fallback, including otherwise valid same-status input

#### Scenario: Parent and parser ownership

- **WHEN** HTTP parsing normalizes edge OWS and parent metadata contains other version/key values
- **THEN** command uses the parsed HTTP key unchanged, strips inherited mutation metadata from a copy and leaves parent metadata unaffected

### Requirement: Preserve backend protection version ordering and status effects

Backend SHALL remain authoritative for current actor/method/IAM checks, target existence, protected system and legacy roles, custom IAM role eligibility and system application protection, eligibility, locks and version comparison. REST SHALL not deny a custom role solely because its business application is DISABLED, or perform an eligibility pre-read. A new stale request SHALL preserve VERSION_CONFLICT before no-op, including same-status input. Valid same-status requests SHALL still perform one command and return backend changed=false with no local shortcut; backend SHALL own NO_OP audit and no version/event changes. Effective status mutation SHALL retain exactly one backend role-version increment and atomic status/version/audit/outbox/key persistence. REST SHALL NOT change role-permission mappings, user/auth versions, sessions/refresh, assignments or application access. Disable's effect on next authoritative permission evaluation, overlapping eligible roles and enable not restoring revoked assignments SHALL remain backend-owned; response SHALL NOT promise global logout or identify affected users.

#### Scenario: New effective change same-status no-op and stale request

- **WHEN** backend accepts an effective status change or same-status current-version command, or rejects a new stale same-status request
- **THEN** REST returns the backend changed true/false compact result or safe version conflict respectively after one command, with no local increment/no-op decision

#### Scenario: Protected role and disabled business application

- **WHEN** a protected system or legacy role is targeted even for a no-op or a custom role belongs to a disabled business application
- **THEN** backend protection/eligibility is preserved without REST bypass, invented ACTIVE-application gate, pre-read or activation fallback

#### Scenario: Access effects remain authoritative

- **WHEN** a role is disabled or re-enabled while users have overlapping or revoked assignments
- **THEN** REST issues only ChangeRoleStatus and does not revoke sessions, restore assignments, replace permissions, grant access or calculate affected/effective users

### Requirement: Preserve retained original status results and uncertain outcomes

Key scope SHALL remain backend verified actor + exact method + target role + key, with normalized status/reason and expected-version/presence intent. Fresh authority SHALL precede retained replay, and replay SHALL precede current version comparison. Equivalent retries SHALL return the original backend safe result retained for 24 hours, even after later target status/version changes. Changed retained status/reason/version SHALL preserve IDEMPOTENCY_CONFLICT; different targets SHALL retain independent scope. REST SHALL run one fresh Me and one command per eligible caller attempt without local records/fingerprints/replay cache, retry/refetch, key replacement, compensation or fallback mutation. Resource-busy, expiry, dependency and commit-uncertainty outcomes SHALL remain backend-owned; an error after dispatch SHALL NOT assert certain rollback.

#### Scenario: Original replay despite newer state

- **WHEN** an equivalent normalized status/reason/version/key retry receives a retained older status-command result after fresh authorization
- **THEN** REST returns that original ID/status/version/changed without GetRole, current-state repair or a second command

#### Scenario: Changed intent independent target and current denial

- **WHEN** retained status/reason/version changes, another role reuses a key, or authority is withdrawn after Me
- **THEN** backend conflict/independent-target/denial outcomes are preserved without local success or alternate identity

#### Scenario: Possibly committed error

- **WHEN** command returns busy, timeout, dependency failure or commit uncertainty
- **THEN** only the shared safe error returns without automatic resubmission, compensation or claiming rollback

### Requirement: Return and validate the compact original status result

Success SHALL be HTTP 200/code SS/message `Role status changed successfully.` with data containing exactly role_id, status, version and changed including false. role_id SHALL be numeric 1–2147483647 and equal the original path target; status SHALL be ACTIVE/DISABLED and equal the original requested literal status. Version SHALL be 1–9223372036854775807 serialized as a decimal string without floating-point conversion or arithmetic relative to expected/current version. REST SHALL preserve backend changed and retained original values without refetch. No role/permissions envelope, reason, count, replay flag, caller identity, credentials or extra metadata SHALL be returned. Nil response, wrong/invalid target, wrong/invalid status or invalid version SHALL fail wholly with safe 500 and empty error data, without partial success, repair or retry. Original target/status, payload pointers, context metadata and results SHALL remain independent under dependency mutation and concurrent calls.

#### Scenario: Precise changed false and original result

- **WHEN** backend returns a valid result with version above 2^53, changed false or an older retained version
- **THEN** all four fields preserve numeric/string/boolean values exactly, with reason omitted and no inferred current version

#### Scenario: Malformed success after dispatch

- **WHEN** result is nil or target/status/version is invalid or differs from original target/requested status
- **THEN** safe 500 returns without partial response, GetRole, automatic retry or compensating write

#### Scenario: Dependency pointer and metadata mutation

- **WHEN** dependency changes received status/version pointers or metadata while other requests run
- **THEN** original validation identity/status/preconditions, parent values and independent request results remain unchanged

### Requirement: Retain secure shared transport and safe dependency errors

ChangeRoleStatus SHALL reuse verified TLS1.3-or-later transport, one environment-owned configured service credential, original bearer and safe locale/request ID metadata with parent cancellation and the earlier parent/client deadline. Caller claims SHALL NOT select service identity, method/IAM authority or credentials. Already-ended contexts SHALL not dispatch a wire command; nil context/request/response guards and cleanup SHALL remain safe. Existing public status/code, registered locales, structured fields, unknown-Reason localized fallback, Retry-After and cancellation/deadline 499/504 behavior SHALL remain intact without raw internals/reason/credential disclosure, expanded global registries, retries or alternate identity.

#### Scenario: Exact method payload and verified credential

- **WHEN** an eligible request includes selected headers and forged service/namespace/body claims
- **THEN** the exact ChangeRoleStatus method receives only four payload fields with present status/version and one selected key on the reused verified connection with original bearer/configured credential

#### Scenario: Shared errors and bounded termination

- **WHEN** Me/command returns current authority/method/IAM denial, RNF/SRP/SAP/VC/IC/RB, structured/fallback/retry guidance, timeout or cancellation
- **THEN** existing safe status/code/locale/Retry-After/499/504 behavior applies with no extra RPC, extended deadline or private reason/internal output

### Requirement: Apply early no-store and preserve independent existing route contracts

The status path SHALL emit Cache-Control no-store on success/no-op/replay and early CORS/auth/path/header/body/dependency errors, including malformed role targets and standalone handler use. This SHALL work under the configured API prefix and existing path case/trailing-slash handling without broadening unrelated descendant cache policy or legacy ListUsers policy. Allowed PATCH preflight SHALL perform zero RPCs; supplied Origin SHALL retain exact-origin validation without new mandatory Origin/CSRF proof. Cookies SHALL NOT authenticate the command or be issued/deleted; access/refresh tokens SHALL not return. Only the versioned PATCH target/status operation SHALL perform this status command; no GET status, PUT/DELETE status, collection-status, enable/disable/action/self/unversioned status aliases SHALL be added. Status change SHALL NOT replace permissions. Independently authorized PUT `/api/v1/roles/{role_id}/permissions` SHALL coexist as a separate ReplaceRolePermissions operation requiring exact iam.role.permission.update, Version and Idempotency-Key, without changing status PATCH exact iam.role.update, required Version/key or compact status result. Existing catalog GET/HEAD, POST creation and information PATCH SHALL preserve payloads/envelopes, exact grant/header behavior and call order. Concurrent status/change/no-op/replay/conflict, permission replacement and existing operations SHALL isolate actors, targets, literal states, normalized reasons, keys/versions, metadata/locales, results/errors and browser effects.

#### Scenario: Early cache failure allowed preflight and standalone handler

- **WHEN** status request succeeds/fails early with absent/allowed/denied Origin, missing bearer/cookie-only input or malformed target, or configured-prefix PATCH preflight/standalone handling runs
- **THEN** no-store and zero cookie/token effects apply, with zero RPCs for allowed preflight and no new browser proof requirement

#### Scenario: Information update key remains optional

- **WHEN** an update-only actor submits information PATCH without a key or status PATCH without a key
- **THEN** information update retains optional-key semantics and status fails 400 without command; GET ignores unused Version/key and POST creation retains required key/no-Version semantics

#### Scenario: Mixed requests and absent aliases

- **WHEN** controlled status new/no-op/replay/conflict runs concurrently with role reads/creation/information update and existing catalog/user/assignment/access/public operations, or unsupported aliases are requested
- **THEN** each existing route keeps its contract, protected requests have one Me, public requests retain zero Me, unsupported aliases add no command and no data/metadata/cookie leak or data race occurs

#### Scenario: Status and permission replacement retain independent authority

- **WHEN** an update-only actor requests status PATCH or permission PUT, or a permission-update-only actor requests either route
- **THEN** only the separately granted operation dispatches after one Me, both retain mandatory Version/key, status returns its compact four-field result and replacement returns role/permissions/changed without cross-command fallback
