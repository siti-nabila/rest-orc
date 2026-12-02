# Spec Delta

## MODIFIED Requirements

### Requirement: Retain browser policy no-store and independent route contracts

POST `/api/v1/roles` SHALL emit Cache-Control no-store on success, replay and early CORS/auth/header/body/dependency failures; allowed POST preflight SHALL finish with zero RPCs. Existing exact-origin CORS SHALL validate supplied Origin without a new mandatory Origin or CSRF proof. Cookies SHALL NOT authenticate the command, be issued/deleted or appear with access/refresh tokens in its result. Standalone creation handlers SHALL have the same cache/cookie policy. POST collection SHALL remain the only versioned creation operation; PUT/PATCH/DELETE creation operations, `/roles/create`, self and unversioned creation aliases SHALL NOT be introduced. Independently authorized PATCH `/api/v1/roles/{role_id}` SHALL update information only, SHALL NOT create roles and SHALL NOT alter POST's exact create grant, required Idempotency-Key or ignored Version behavior. Existing role GET/options/detail permissions, envelopes, ordering, cache and method-specific validation SHALL remain unchanged, as shall permission/application/user/access/assignment/auth/session flows. Concurrent creation/replay/conflict and existing requests SHALL isolate actors, keys, optional presence, normalized sets, metadata, results, locale, failures and cookies on the shared connection.

#### Scenario: Early failures preflight and standalone handling

- **WHEN** a creation request fails early, returns success/replay, or sends an allowed POST preflight, with or without Origin/CSRF/cookie proof
- **THEN** no-store and zero cookie/token effects apply, allowed preflight invokes zero RPCs and no new browser proof is required

#### Scenario: Catalog and absent alias coexistence

- **WHEN** creation coexists with roles GET/options/detail and independent PATCH information update or an unsupported creation method/alias is requested
- **THEN** only POST collection creates roles, PATCH target performs only UpdateRole and existing reads remain independently authorized and read-only

#### Scenario: Mixed concurrent commands and reads

- **WHEN** controlled creation, replay/conflict and existing catalog/user/access/assignment/public requests execute concurrently with distinct inputs and outcomes
- **THEN** each receives only its own data, key/presence/set, authority, metadata, errors and browser effects with correct call order and no data race

#### Scenario: Creation and update preconditions are independent

- **WHEN** POST creation and PATCH update use create-only/update-only actors and omitted, supplied or invalid Version/key headers
- **THEN** creation requires its create grant and one key while ignoring Version, update requires its update grant and one Version with optional valid key, and neither route infers the other's grant or preconditions
