# user-role-management Delta

## MODIFIED Requirements

### Requirement: Apply no-store browser isolation and preserve existing routes

All assignment paths SHALL emit Cache-Control no-store on success, early CORS/auth/input/dependency failures, malformed IDs and OPTIONS. Allowed GET/POST preflight SHALL follow existing exact-origin CORS with zero RPCs. Neither list, command, replay, no-op, failure nor target=self SHALL issue/delete cookies, return tokens, require new Origin/CSRF proof or use cookie authentication; supplied Origin SHALL retain existing validation. Only the three versioned routes SHALL be added; standard HEAD can follow the protected GET policy, without custom self/unversioned/PUT/PATCH/DELETE aliases. Public auth, ListUsers query/cache policy, detail's short role view, role catalog and all existing profile/password/session/status/creation contracts SHALL remain unchanged. Concurrent operations SHALL isolate actor, target, query/cursor, IDs/reason/key/version, nullable results, locale, errors and browser effects on the shared connection.

#### Scenario: Early failures standalone handlers and preflight

- **WHEN** a malformed target, missing bearer, denied Origin, failed Me, invalid input, standalone handler result or allowed preflight reaches an assignment path
- **THEN** no-store and no Set-Cookie apply without unauthorized business dispatch, and allowed preflight invokes zero RPCs

#### Scenario: Route coexistence and permission separation

- **WHEN** assignment routes coexist with public auth, ListUsers, detail, role options/catalog and other user operations, or unsupported aliases are requested
- **THEN** each registered request keeps its existing route/permission/call policy, public auth remains zero-Me and no assignment aliases or implicit permission grants appear

#### Scenario: Mixed concurrent requests

- **WHEN** controlled concurrent assignment reads/grants/revokes and existing requests use different actors, targets, preconditions, filters, results and contexts
- **THEN** each receives only its own metadata/payload/outcome with one Me, correct business method ordering, independent collections and no cookie effects or data race
