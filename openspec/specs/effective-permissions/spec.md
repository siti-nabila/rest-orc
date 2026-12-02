# effective-permissions Specification

## Purpose

Expose the backend's descriptive permission view for verified self and authorized selected users, preserving contributing role sources, namespace boundaries and current downstream authority without turning the response into an access grant.

## Requirements

### Requirement: Read verified self without an administrative grant

The service SHALL expose GET `/api/v1/me/effective-permissions` for a verified unrestricted bearer actor. Each eligible request SHALL perform exactly one Me followed by exactly one GetMyEffectivePermissions. No administrative role, `iam.user.read`, permission-catalog read grant or additional target lookup SHALL be required. Self identity SHALL come exclusively from verified request identity; query/body/header user IDs, permissions, roles and service identity claims SHALL NOT redirect the request. Missing/invalid identity SHALL return the existing 401 error and a restricted actor SHALL return 403 without an effective-permission RPC. Backend SHALL remain authoritative for current ACTIVE user/session, restriction, exact method and service namespace eligibility.

#### Scenario: Self reader without administrative permission

- **WHEN** an unrestricted non-admin actor without iam.user.read requests its own permission view
- **THEN** one Me and one GetMyEffectivePermissions execute and return the safe backend view, including an empty collection
- **AND** no role, permission or application catalog is queried

#### Scenario: Forged self target and authority

- **WHEN** a self request includes another user ID or browser-supplied role, permission or service claims
- **THEN** the effective-permission request contains only the selected application filter and the result user_id must equal the verified actor

#### Scenario: Missing or restricted self identity

- **WHEN** bearer is absent, Me fails or the verified actor is restricted
- **THEN** the existing safe authentication/authorization error returns without dispatching GetMyEffectivePermissions or producing an empty successful view

### Requirement: Authorize selected-user reads with exact current user-read permission

The service SHALL expose GET `/api/v1/users/{user_id}/effective-permissions`. Each eligible request SHALL perform one Me followed by one GetUserEffectivePermissions, with exact `iam.user.read=true` from the verified unrestricted actor. The grant SHALL remain required for target=self and for any application filter. Admin roles, wildcard/prefix/false grants, permission-catalog or role-read grants, session permissions and caller claims SHALL NOT substitute. Local actor/restriction/exact-grant checks SHALL precede semantic target/filter validation and business dispatch; transport decoding errors can fail earlier. Backend current actor, method and IAM service namespace checks SHALL remain authoritative before target disclosure.

#### Scenario: Permission-only cross-user reader

- **WHEN** a non-admin actor has exact iam.user.read and requests another user's view
- **THEN** the endpoint executes Me then GetUserEffectivePermissions once each, without inheriting any collection middleware

#### Scenario: Self target retains administrative-read policy

- **WHEN** an actor without exact iam.user.read selects its own numeric ID on the users route, even with a business application filter
- **THEN** 403 returns without GetUserEffectivePermissions or a fallback to GetMyEffectivePermissions

#### Scenario: Current authority changes after Me

- **WHEN** Me succeeds but the selected RPC denies current authority, method scope or required service namespace
- **THEN** the backend denial returns safely without cached data, a second Me, alternate identity or retry

### Requirement: Select targets and filters only from their documented sources

Target user_id SHALL come exclusively from nonempty ASCII decimal path digits representing 1–2147483647, accepting leading zeros numerically. Zero, signs, surrounding whitespace, fractions, hex, Unicode digits, overflow and literal me SHALL fail 400 without the business RPC. Both routes SHALL accept at most one once-URL-decoded `application_code` query value, rejecting duplicates even when identical. The value SHALL use backend-compatible surrounding Unicode whitespace trimming; omitted, empty and whitespace-only values SHALL become an empty filter. A nonempty normalized code SHALL match `[a-z][a-z0-9_]*` within 1–50 ASCII bytes without case conversion. Invalid values SHALL return safe localized 400 field errors, never broaden to an empty filter. Independent target/filter semantic errors SHALL accumulate where both are available. No new raw-input length cap SHALL replace the backend's normalized limit.

Bodies, including malformed JSON, and unused query keys SHALL be ignored. Pagination, search, projection and sort keys SHALL have no effect; the view SHALL remain complete and backend-ordered. Version/Idempotency-Key headers SHALL NOT be required, validated or used as read preconditions, including duplicate/malformed values. Body/header application values SHALL NOT replace the query filter.

#### Scenario: Blank and trimmed application filter

- **WHEN** application_code is absent, empty, Unicode-whitespace-only or surrounds sales with Unicode whitespace
- **THEN** the RPC receives an empty string for the first three cases and exactly sales for the last case
- **AND** no application catalog lookup or namespace default is introduced

#### Scenario: Invalid or repeated filter

- **WHEN** application_code is repeated, contains uppercase/dots/wildcards/internal whitespace/invalid bytes or exceeds 50 normalized ASCII bytes
- **THEN** 400 identifies application_code without echoing input and no effective-permission RPC executes

#### Scenario: Path boundaries and independent semantic errors

- **WHEN** the path is 00023 or 2147483647, or an authorized request has both invalid target and malformed filter
- **THEN** valid boundaries select their exact numeric IDs and invalid target/filter fields are reported independently without a business RPC

#### Scenario: Read ignores unused mutation and list inputs

- **WHEN** a valid read includes malformed JSON, forged body target/filter, pagination/search/sort keys and duplicate invalid mutation headers
- **THEN** those values neither reject the read nor alter target, filter, complete output, order or current-authority checks

### Requirement: Leave namespace scope and contribution policy to the backend

An empty filter SHALL request only namespaces permitted to the environment-owned verified service caller. An explicit valid disallowed namespace SHALL preserve backend denial; an allowed unknown or DISABLED application SHALL preserve a successful empty permission collection for an authorized existing target. Target-route IAM authority SHALL remain independent of the response filter. REST SHALL NOT pre-read applications, filter Me.permissions, aggregate role/assignment/access/catalog pages or implement its own permission resolver.

Only backend-returned ACTIVE assignment/role/application contributions with matching role/permission application and namespace, nondeleted mappings and required ACTIVE business application access SHALL appear. IAM's exemption from an application-access grant SHALL remain backend-owned. Overlapping contributing roles SHALL remain visible under their shared permission. These are downstream policy obligations; REST SHALL forward the selected read and preserve its safe result without querying or recomputing eligibility.

#### Scenario: Allowed versus disallowed application

- **WHEN** the backend returns denial for an explicit disallowed namespace or empty permissions for an allowed unknown/DISABLED application
- **THEN** the corresponding safe error or empty success returns unchanged without existence probes or namespace substitution

#### Scenario: Overlapping sources and later policy changes

- **WHEN** one backend read returns two sources for a permission and a later read omits a revoked/disabled/soft-deleted source
- **THEN** REST preserves each read's exact sources without merging prior data or reconstructing assignment history

#### Scenario: Business-only self scope

- **WHEN** backend service authority permits self reads only within a business namespace
- **THEN** self adds no local IAM or admin requirement and blank-filter output remains restricted to backend-approved namespaces

### Requirement: Return an explicit complete descriptive response

Both reads SHALL return HTTP 200, code SS and message `Effective permissions retrieved successfully.` with exactly user_id, user_status, version and permissions in data. user_id SHALL be a numeric ID in 1–2147483647 matching the verified self or selected target. user_status SHALL preserve ACTIVE, PENDING, SUSPENDED or DEACTIVATED for target reads; successful self reads SHALL describe ACTIVE self. version SHALL be the backend target entity value within 1–9223372036854775807 as an exact decimal string without float conversion or arithmetic.

permissions SHALL be an array of exactly code and roles objects, ordered strictly ascending by unique permission code. Each roles array SHALL contain exactly numeric role_id and unchanged string code, with at least one contributing source, unique IDs and strictly ascending numeric role_id order. Empty permissions SHALL serialize as []. All nested arrays SHALL be independently owned. No profile, legacy numeric role code, role name, assignment history, credentials, session identifiers, auth_version, permission-policy version, pagination or invented access decision SHALL be added.

#### Scenario: Safe role-source projection

- **WHEN** backend returns ordered permissions with multiple contributing role ID/string-code pairs
- **THEN** REST preserves all codes, sources and order through the exact typed shape without exposing generated/private sentinel fields

#### Scenario: Empty view and precise entity version

- **WHEN** backend returns an empty/nil permissions collection and version 9007199254740993 or 9223372036854775807
- **THEN** permissions is [] and version is the exact target decimal string, independently of Me.version

### Requirement: Keep inactive-target and version semantics descriptive

Authorized target reads SHALL retain PENDING, SUSPENDED and DEACTIVATED target metadata and backend-returned retained ACTIVE-role contributions. REST SHALL NOT erase permissions solely because the target is inactive, restore revoked sources, issue credentials or infer that any protected action is allowed. Every result, including ACTIVE self, SHALL be documented as descriptive information that does not authorize login, refresh or a protected action. Entity version SHALL NOT be treated as a permission cache key, ETag or guarantee that permissions remain unchanged: role/mapping/application changes can alter the view without changing that version.

#### Scenario: Suspended target retains active contributions

- **WHEN** an authorized target read returns SUSPENDED with nonempty role-derived permissions
- **THEN** that status and view return unchanged without cookie/session changes or an allowed-action flag

#### Scenario: Policy changes without entity-version change

- **WHEN** consecutive backend reads return the same entity version with different permission/source collections
- **THEN** each current result returns independently without 304, replay, local invalidation arithmetic or a stale cached view

### Requirement: Reject malformed successes as a whole and isolate mutable data

Nil success, wrong/invalid user ID, zero/overflow entity version, unsupported status, non-ACTIVE self status, nil permission/source entries, empty permission or source-role codes, invalid source-role IDs, missing source roles, duplicate/out-of-order permission codes or role IDs SHALL fail safe HTTP 500 with empty error data. Permission codes SHALL have a nonempty namespace and suffix separated by a dot and contain no wildcard; a nonempty selected application filter SHALL match each returned permission namespace. Historical source-role strings SHALL be preserved without write-time code normalization, grammar or length rules. A valid empty permission collection SHALL remain allowed. No malformed item SHALL be skipped, repaired, sorted, deduplicated, replaced with Me.permissions or refetched.

Captured target/filter values, outbound payload/metadata and mapped nested results SHALL remain independent of caller/dependency mutation and other requests. Each read SHALL preserve original dependency error identity and shall never convert failure into an empty successful collection.

#### Scenario: Malformed or mismatched downstream success

- **WHEN** a successful RPC returns a wrong target, invalid version/state, malformed nested entry, invalid ordering or permission outside the explicit requested namespace
- **THEN** the entire result fails safely without partial permissions, fallback, repair or another RPC

#### Scenario: Retained role codes and independent collections

- **WHEN** backend returns nonempty historical source-role code text and dependency/caller objects are subsequently mutated
- **THEN** stored code text remains unchanged in independently owned response arrays and no other result changes

### Requirement: Perform fresh bounded secure downstream reads with safe errors

Every eligible request SHALL authenticate and execute its corresponding read afresh without local replay/cache, retries or additional lookups. Me and the effective-permission RPC are separate backend snapshots; REST SHALL NOT claim one atomic snapshot across them. The selected RPC SHALL retain backend authority and consistent-snapshot semantics; a request already in flight can complete against its established backend snapshot without a cancellation-after-policy-change guarantee.

Reads SHALL reuse verified TLS1.3-or-later transport, exactly one configured service credential, original bearer and safe locale/request-ID metadata. Copied outgoing business metadata SHALL remove inherited version/idempotency-key without changing parent metadata. Earlier parent/client deadlines and cancellation/cleanup SHALL be preserved; already-ended contexts SHALL not dispatch a business RPC on the wire. Caller data SHALL NOT select service identity or expand service namespace authority. Existing safe explicit HTTP status, registered localized errors, structured fields, unknown-Reason fallback, Retry-After and 504/499 handling SHALL remain intact without raw dependency/private data or global error-registry expansion.

#### Scenario: Exact secure method and stripped mutation metadata

- **WHEN** an eligible request has locale/request ID, inherited mutation metadata and browser-supplied service claims
- **THEN** the exact selected generated RPC receives the original bearer, safe metadata, one configured service token and no mutation preconditions over the shared verified transport
- **AND** parent metadata is unchanged

#### Scenario: Failed read and bounded cancellation

- **WHEN** backend returns not found, authority denial, dependency/rate-limit/structured/unknown error or the context ends
- **THEN** the shared safe error, retry guidance and timeout/cancellation behavior return without empty success, retry or leaked internals

### Requirement: Emit early no-store and retain browser boundaries

Both exact route shapes SHALL emit Cache-Control no-store on success, early CORS/auth/input/backend errors and allowed GET preflight, including malformed numeric targets, standalone handlers, configured API prefixes and existing case/trailing-slash handling. Allowed preflight SHALL finish before authentication with zero RPCs and SHALL preserve the existing CORS method/header allowlists. Supplied Origin SHALL retain exact-origin validation without a new mandatory Origin or CSRF proof. Cookies SHALL NOT authenticate either read, be issued/deleted or cause token/login/logout side effects, including target=self and failures. Unrelated descendants and legacy ListUsers cache behavior SHALL remain unchanged.

#### Scenario: Early failure and preflight

- **WHEN** Origin is denied, bearer is missing, target/filter is invalid, Me fails or an allowed preflight selects either read
- **THEN** no-store is present with no Set-Cookie, and allowed preflight executes zero RPCs

#### Scenario: Standalone and configured-prefix reads

- **WHEN** the handlers run standalone or routes use a custom prefix with existing case/trailing-slash variants
- **THEN** the documented no-store and bearer policies hold without broadening unrelated descendant cache rules

### Requirement: Preserve existing route contracts and concurrent isolation

Only the two versioned GET operations SHALL be added, with framework-standard HEAD retaining their protected read policy. The self route SHALL authenticate through the existing me group exactly once; the target route SHALL use one authentication pass on its own route without inheriting collection middleware. No users/me, unversioned, alternate permissions-path, collection or mutation alias SHALL be added. GET `/api/v1/me` SHALL retain its single-Me snapshot, restricted-user response and boolean permissions map; user detail, permission/role/application catalogs and assignment/access history SHALL retain their independent shapes and policies. All public auth/profile/password/session/status/creation/update/replacement contracts SHALL remain unchanged. Concurrent reads and existing operations SHALL isolate actors, targets, normalized filters, grants, metadata, locales, nested results, errors and browser effects on the reused connection.

#### Scenario: Existing Me and new reads coexist

- **WHEN** existing Me, public auth, ListUsers and both new reads execute after route registration
- **THEN** Me uses one RPC, public auth uses zero Me, ListUsers applies its own collection permission and each eligible new read uses exactly Me followed by its own RPC

#### Scenario: No aliases or double authentication

- **WHEN** callers use literal users/me, unversioned/alternate-path/mutation variants or standard HEAD on the new routes
- **THEN** no alias or mutation behavior is introduced, HEAD follows protected GET policy and eligible reads never perform two Me calls

#### Scenario: Mixed concurrent operations

- **WHEN** self/target reads with different filters and results overlap existing role, assignment, access and auth operations
- **THEN** per-request call order/count, data and browser effects remain isolated without additional connections or data races
