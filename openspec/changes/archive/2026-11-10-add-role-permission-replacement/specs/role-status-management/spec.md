# Spec Delta

## MODIFIED Requirements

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
