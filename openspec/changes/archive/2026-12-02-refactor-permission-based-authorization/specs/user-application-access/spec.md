# user-application-access Delta

## MODIFIED Requirements

### Requirement: Apply no-store browser isolation and preserve route coexistence

All access paths SHALL emit Cache-Control no-store on success, early CORS/auth/input/backend failure, malformed target/code and allowed GET/POST preflight, including standalone handlers. Exact-origin CORS SHALL complete allowed preflight with zero RPCs. Supplied Origin SHALL retain existing validation; no new mandatory Origin/CSRF proof, cookie authentication, cookie issuance/deletion or token response SHALL be introduced for list/commands/self/no-op/replay/failure. Only the three versioned operations SHALL be added; standard framework HEAD can follow GET policy, with no self/unversioned/PUT/PATCH/DELETE aliases. Existing application/role catalogs, selected-user-role commands, user-detail short access view, public auth, ListUsers query/cache behavior and other profile/password/session/status/creation contracts SHALL remain unchanged. Concurrent requests SHALL isolate actor, target, code, filters/search/cursors, role sets, key/version/reason, nullable results, locale, errors and browser effects on the shared connection.

#### Scenario: Early failure malformed identities and preflight

- **WHEN** missing bearer, denied Origin, failed Me, malformed target/code, invalid input, standalone failure or allowed preflight reaches an access path
- **THEN** no-store and no Set-Cookie apply without unauthorized business dispatch, while allowed preflight invokes zero RPCs

#### Scenario: Existing routes and independent permission sources

- **WHEN** new access routes coexist with catalog options, role assignments, detail, legacy users and public auth or unsupported aliases are attempted
- **THEN** each existing route retains its contract/authority/cache policy, catalog reads stay informational, public auth stays zero-Me and no extra access aliases or implicit grants appear

#### Scenario: Mixed simultaneous operations

- **WHEN** controlled access list/grant/revoke and existing user/catalog/assignment/public requests use distinct actors, targets, applications, inputs, contexts and results
- **THEN** each receives its own method/payload/metadata/output/error with correct one-Me/business ordering, independent collections, no cookies and no data race
