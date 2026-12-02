# admin-user-creation Delta

## MODIFIED Requirements

### Requirement: Preserve existing routes and independent follow-up permissions

Only versioned POST users collection SHALL be added. Public Register/Login SHALL retain existing URLs, input/credential rules, zero-Me behavior, status/envelopes and browser effects. GET ListUsers SHALL follow `iam-users-list-authorization` and retain validation and envelope/cache behavior including GET preflight; all self/target profile, detail/status, password and session contracts SHALL remain unchanged. No unversioned or admin-create alias SHALL be registered. Create grant SHALL NOT imply read/update/status/session grants. Follow-up detail/profile/activation SHALL be caller-controlled separately authorized requests; creation SHALL not activate or promise current state/version for a later mutation.

#### Scenario: Separate creation and follow-up operations

- **WHEN** a creator later reads/edits/activates the returned user ID or lacks the corresponding follow-up grant
- **THEN** each endpoint performs its own existing authentication/permission flow or denies its missing grant, without hidden operations inside CreateUser

#### Scenario: Collection and public route coexistence

- **WHEN** public users/create or users/login, collection POST, collection GET/preflight and target-user/session operations coexist
- **THEN** each keeps its own method/policy/envelope/call count/cache/cookie behavior without duplicate Me, role-gate bypass on GET or making public registration protected

#### Scenario: Concurrent creation and existing calls

- **WHEN** concurrent creations/replays/conflicts and public/list/profile/detail/status/session requests use distinct actors, credentials, keys, normalized profiles, metadata and outcomes
- **THEN** values, returned IDs/versions/membership, field errors and cookies remain isolated on the shared connection with no local credential/replay state or cross-request authority
