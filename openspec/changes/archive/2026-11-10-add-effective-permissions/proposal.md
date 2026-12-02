# Proposal

## Why

REST exposes role definitions, assignments and application access, but callers cannot inspect the backend's dedicated permission view with contributing role sources. Exposing the two existing read RPCs completes that inspection flow while preserving independent self/target authorization and backend namespace boundaries.

## What Changes

- Add GET `/api/v1/me/effective-permissions` using verified self without an administrative grant, and GET `/api/v1/users/{user_id}/effective-permissions` requiring exact `iam.user.read`, including target=self. Both require an unrestricted bearer actor and perform one Me followed by one corresponding effective-permission RPC.
- Accept one optional `application_code` query value, trimmed with backend-compatible whitespace rules. Omitted/empty/whitespace-only means caller-allowed namespaces; a nonempty value uses the backend's lowercase application-code syntax. Backend retains exact-method/IAM/namespace and current-authority checks.
- Return a typed descriptive view containing numeric user_id, user_status, exact decimal-string entity version and the complete ordered permission/source-role arrays. Preserve authorized inactive-target views, empty arrays and overlapping role sources without computing permissions from Me or catalogs.
- Reuse shared TLS, credential, context and safe error handling; strip inherited mutation preconditions from business RPC metadata. Apply early no-store and retain bearer-only, zero-cookie browser behavior.
- Preserve existing Me, detail, catalogs, assignments, application access and mutation contracts. Do not expose EvaluateAccess, add permission mutations, implement a local resolver/cache or change backend policy.

## Capabilities

### New Capabilities

- `effective-permissions`: Self and selected-user descriptive permission reads, application filtering, exact authority, safe source-role projection, fresh downstream reads and browser/transport boundaries.

### Modified Capabilities

None. Existing endpoint requirements and response shapes remain unchanged; the new routes have their own capability.

## Impact

- Add users-owned domain/usecase/handler/gateway behavior and `internal/app` composition. Register self on the existing authenticated me router and target reads before the legacy role-admin users group, avoiding duplicate authentication.
- Extend the shared UserService wrapper with a narrow additive SDK seam/default on the existing connection; preserve all constructor signatures and injections. The pinned `api-contracts` module already contains both RPCs and their safe response types.
- Add root `test/` scenarios covering each layer, HTTP, generated-SDK TLS/context and concurrent coexistence; document endpoints and descriptive/version limits in README during implementation.
- Backend service provisioning must permit both exact methods and the intended namespaces; target reads additionally need IAM service namespace. No dependency/env changes, protobuf generation, local storage, sibling edits, Docker or deployment work are required.
