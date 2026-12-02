# admin-session-management Delta

## MODIFIED Requirements

### Requirement: Coexist with legacy users and self-session authorization

New target-session routes SHALL belong to the users feature and SHALL authenticate exactly once without using the Users collection permission. Existing ListUsers SHALL follow `iam-users-list-authorization` and retain its response contract. Existing public Register/Login SHALL remain public, and self-session /me URLs, permission eligibility, header requirements and cleanup behavior SHALL remain unchanged. Target-session routes SHALL NOT be registered as aliases of self-session or unversioned endpoints; a literal me target SHALL be invalid user_id rather than selecting self authority. Route composition SHALL not add authentication/permission middleware effects to unrelated routes.

#### Scenario: Route policies remain distinct

- **WHEN** a non-admin with iam.session.read requests target sessions, the same caller requests ListUsers, or public Register/Login is called without bearer
- **THEN** target-session exact permission is honored, ListUsers applies its own collection permission, and public auth is not intercepted by protected middleware

#### Scenario: Self-session still uses its own policy

- **WHEN** an unrestricted bearer without admin session permissions/headers uses /api/v1/me/sessions
- **THEN** self-session retains its original one-Me ordering and eligibility, while /api/v1/users/me/sessions cannot become a self alias
