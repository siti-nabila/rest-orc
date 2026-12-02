# audit-log-reads Delta

## MODIFIED Requirements

### Requirement: Apply exact-path no-store and preserve route and browser contracts

The collection route and protected standard HEAD SHALL authenticate exactly once without inheriting Users collection authorization. Cache-Control no-store SHALL apply on success, early CORS/auth/query/backend errors and allowed zero-RPC GET preflight, including standalone handler use, configured prefix and existing case/trailing-slash handling. Supplied Origin SHALL retain exact-origin validation without new mandatory Origin/CSRF proof or changed CORS method/header allowlists. Cookies SHALL NOT authenticate the read, be issued/deleted, or trigger tokens/login/logout behavior. Unrelated descendants and existing ListUsers cache policy SHALL remain unchanged.

No audit detail, options, search, export, self/target shortcut, unversioned, collection-mutation or alternative audit-path alias SHALL be added. Existing auth/Me, users, roles, catalogs, assignment/access, effective permissions and sessions SHALL retain their independent contracts. Concurrent audit reads and existing operations SHALL isolate actor/grant, selectors/time/cursor, historical identity/snapshots, metadata, locale, errors and browser effects on the shared connection.

#### Scenario: Early failures and allowed preflight

- **WHEN** Origin is denied, bearer is missing/cookie-only, Me fails, queries are invalid or allowed GET preflight selects the collection
- **THEN** no-store and zero cookie effects hold; allowed preflight completes with zero RPCs and no unauthorized ListAuditLogs occurs

#### Scenario: Protected HEAD and unchanged endpoint inventory

- **WHEN** callers use HEAD on the collection or request detail/options/export/mutation/unversioned aliases
- **THEN** HEAD follows the same protected read policy without a response body and no new alias or mutation route is introduced

#### Scenario: Mixed concurrent existing operations

- **WHEN** audit queries with different provenance/snapshots/time/cursors/errors overlap effective-permission, role, assignment/access/catalog and public auth flows
- **THEN** each request keeps its own data and exact Me/business call order/count, public auth remains zero-Me and no extra connection, data race or browser effect is introduced
