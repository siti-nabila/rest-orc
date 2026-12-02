# Spec Delta

## MODIFIED Requirements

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
