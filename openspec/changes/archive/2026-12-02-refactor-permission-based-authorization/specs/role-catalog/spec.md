# role-catalog Delta

## MODIFIED Requirements

### Requirement: Preserve existing routes and isolate concurrent catalog reads

The role-catalog capability SHALL retain the three versioned role GET operations, with options matched before detail and framework-standard HEAD following the same protected read policy. Catalog reads SHALL NOT perform role mutations, permission replacement, user-role assignment or application-access provisioning; no catalog-specific unversioned or user-role assignment alias SHALL be added. Independently authorized POST collection role creation, PATCH `/api/v1/roles/{role_id}` information update, PATCH `/api/v1/roles/{role_id}/status` and PUT `/api/v1/roles/{role_id}/permissions` SHALL coexist without altering the catalog read grant, queries, envelopes, cache policy or call order. Public auth, Me, self/target profile/password/session, user creation/status/detail and the existing ListUsers query, response and cache contracts SHALL remain unchanged. ListUsers authorization SHALL follow `iam-users-list-authorization`. Concurrent list/detail/options and existing requests SHALL keep actor, filters/search/cursor, identities, nullable metadata, version/counts, labels, locale, errors and cookies isolated on the shared connection. Role definitions SHALL not imply user assignments, application access or effective permission grants.

#### Scenario: Route coexistence and regression

- **WHEN** options/detail/list coexist with independently authorized POST role creation, PATCH target information update, separate PATCH target/status and current public/user/session routes
- **THEN** options is not captured as an ID, each protected request has one Me and public auth retains zero-Me behavior without changed routes/envelopes

#### Scenario: Mixed simultaneous requests

- **WHEN** controlled concurrent catalog reads and existing public/user/session operations use distinct credentials, query/cursor values, targets, nullability and outcomes
- **THEN** each receives only its own payload/metadata/result/errors/cookies with correct method order and no data race

#### Scenario: Catalog is not access provisioning

- **WHEN** an operator lists or inspects a role or selects an option
- **THEN** no role creation/update, permission replacement, user assignment, application grant or activation operation occurs

#### Scenario: Read and create permissions remain independent

- **WHEN** an actor has only iam.role.read or only iam.role.create and invokes the other operation
- **THEN** the missing operation grant is not inferred from the shared prefix, role admin or the other grant, and role reads never issue CreateRole

#### Scenario: Update authority and preconditions remain independent

- **WHEN** an actor has only iam.role.read, iam.role.create or iam.role.update and invokes another role operation
- **THEN** its required grant is not inferred from the shared prefix, role admin or another grant, role reads issue no mutations and ignore unused HTTP Version/key while stripping inherited mutation metadata

#### Scenario: Status operation does not change catalog behavior

- **WHEN** role status management coexists with GET/options/detail/HEAD
- **THEN** reads retain exact iam.role.read and existing filters/envelopes, ignore unused Version/key, dispatch no status command and remain protected with one Me

#### Scenario: Permission replacement remains independently authorized

- **WHEN** an actor with only iam.role.permission.update submits PUT target/permissions or attempts a role read, or a reader attempts replacement
- **THEN** replacement uses its own exact grant, required Version/key and single ReplaceRolePermissions command, while reads retain iam.role.read, ignore unused Version/key and never issue a mutation; neither grant implies the other
