# my-password-change Delta

## MODIFIED Requirements

### Requirement: Preserve the existing auth and users endpoints

The password operation SHALL retain its existing URL, envelope, credential validation, RPC counts, and restricted-user eligibility. Me/UpdateProfile SHALL retain existing URLs, responses, validation and access policies. ListUsers SHALL retain its URL, response and validation and follow `iam-users-list-authorization`. Public Register/Login SHALL retain their legacy URLs, unchanged credential validation, and zero-Me single-business-RPC behavior while adopting the explicit auth-session-lifecycle response/browser-policy migration. Refresh/Logout/CSRF SHALL exist only at their documented versioned auth paths and SHALL NOT become password aliases or change its authentication pipeline. No confirmation field SHALL become required.

#### Scenario: Existing endpoint regression

- **WHEN** public Register/Login, restricted/nonrestricted GET Me, PATCH profile, admin/non-admin ListUsers, or ChangePassword requests execute
- **THEN** each retains its specified role/restriction policy and ordered RPC counts
- **AND** public Register/Login have lifecycle responses, Register emits no cookie, Login emits its session cookies, and password cleanup emits two deletions only on confirmed login-required success

#### Scenario: Password route ownership and isolation

- **WHEN** POST /api/v1/me/password and the lifecycle routes are registered
- **THEN** password remains auth-owned on the shared authenticated /me group while profile updates retain their own restricted-user policy
- **AND** no unversioned /me/password, /users/password, /users/me/password, or /auth/password alias is introduced
