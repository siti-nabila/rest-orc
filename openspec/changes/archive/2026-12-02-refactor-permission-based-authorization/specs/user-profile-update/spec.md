# user-profile-update Delta

## MODIFIED Requirements

### Requirement: Keep detail permissions and existing routes independent

Callers SHALL be able to obtain target Version through separately authorized user detail, then submit a distinct profile PATCH with iam.user.update; neither read nor update grant SHALL imply the other. Mutation SHALL NOT read detail internally or promise an earlier version remains current. Existing self-profile, detail/status, public Register/Login, Me/password, ListUsers query and response and all session contracts SHALL remain unchanged. Only the versioned profile PATCH SHALL be introduced; literal me SHALL remain an invalid numeric target, with no PATCH `/users/{user_id}`, POST or unversioned alias.

#### Scenario: Separate detail and update permissions

- **WHEN** a caller reads a target then patches it, or a read-only/update-only caller tries the other endpoint
- **THEN** Me→GetUser and Me→UpdateUser are independent authorized requests, or the attempted endpoint denies its missing exact grant without inherited permission
- **AND** stale version conflict causes no hidden refetch/resubmission

#### Scenario: Existing policies and route aliases

- **WHEN** self-profile, detail/status, session, public auth, ListUsers and attempted profile aliases coexist
- **THEN** their established eligibility/methods/results/call counts remain intact, public auth stays zero-Me, and only the intended profile PATCH adds a route

#### Scenario: Concurrent isolation

- **WHEN** concurrent target-profile/self-profile/detail/status/session/public/ListUsers calls use distinct actors, targets, fields, keys, versions, permissions, contexts and outcomes
- **THEN** request values, result snapshots, collections, metadata and cookies remain isolated on the shared connection without duplicate Me or cross-request caching
