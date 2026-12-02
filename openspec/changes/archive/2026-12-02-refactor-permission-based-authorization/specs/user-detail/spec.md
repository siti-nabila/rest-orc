# user-detail Delta

## MODIFIED Requirements

### Requirement: Preserve route ownership and existing endpoint policies

The detail route SHALL belong to users and authenticate once without inheriting collection middleware or adding effects to public auth. Existing ListUsers SHALL follow `iam-users-list-authorization`; its URL and query/response contract SHALL remain unchanged. Me, profile/password, lifecycle, self-session and admin-session URLs, contracts and authorization SHALL remain unchanged. GET `/api/v1/users/me` SHALL be an invalid numeric detail target rather than a self alias. No unversioned detail alias SHALL be introduced.

#### Scenario: Public and protected route coexistence

- **WHEN** public Register/Login, non-admin permission-only detail, ListUsers, and both session families run after route registration
- **THEN** public auth remains zero-Me, detail uses its own exact permission, ListUsers applies its own collection permission, and each session endpoint retains its existing policy/order

#### Scenario: No self alias or implicit migration

- **WHEN** a caller requests `/api/v1/users/me`, an unversioned user detail path, or `/api/v1/me`
- **THEN** literal me fails numeric detail validation after authentication, the unversioned path remains unavailable, and Me retains its independent response and restricted-user policy
