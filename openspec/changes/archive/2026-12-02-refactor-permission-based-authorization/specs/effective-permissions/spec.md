# effective-permissions Delta

## MODIFIED Requirements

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
