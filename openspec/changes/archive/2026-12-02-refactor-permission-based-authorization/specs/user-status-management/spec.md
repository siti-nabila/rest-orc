# user-status-management Delta

## MODIFIED Requirements

### Requirement: Use detail as a separate version source and preserve existing routes

Caller MAY obtain a target Version through the independent user-detail endpoint with its own iam.user.read permission, then submit the status mutation with iam.user.status.update. Neither permission SHALL imply the other. Mutation SHALL NOT internally invoke detail or promise a prior read remains current. Existing public auth, ListUsers query and response, detail, Me, profile/password and lifecycle/self/admin-session URLs/contracts/policies SHALL remain unchanged. Only the versioned PATCH route SHALL be added; literal me SHALL not become a self alias and no POST/unversioned alias SHALL be registered.

#### Scenario: Independent detail then status requests

- **WHEN** a caller reads target 23 and submits its exact version on a separate valid status request for target 23
- **THEN** the reads and mutation execute Me→GetUser and Me→ChangeUserStatus independently with their own permissions and no hidden extra RPC
- **AND** stale-version conflict is returned without automatic refetch or retry

#### Scenario: Distinct permissions and routing

- **WHEN** a read-only caller attempts status, a status-only caller attempts detail, or public/Register/Login/ListUsers/session requests coexist
- **THEN** exact endpoint permissions remain separate, public auth stays zero-Me, ListUsers applies its own collection permission and all existing call ordering/browser policies remain intact

#### Scenario: Concurrent isolation and aliases

- **WHEN** concurrent status/detail/session/public/ListUsers requests use distinct actors, targets, reason/key/version/permission/context/outcomes, or literal me/unversioned/POST aliases are attempted
- **THEN** each registered operation uses isolated inputs/results/metadata/cookies without duplicate Me and the status endpoint does not acquire those aliases
