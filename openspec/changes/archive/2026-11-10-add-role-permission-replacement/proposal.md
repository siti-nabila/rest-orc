# Proposal

## Why

Role definitions can already be read, created, edited and enabled/disabled through REST, but their permission mappings cannot be replaced after creation. Exposing the existing backend command completes that operator flow while preserving explicit clear intent, current authority, optimistic concurrency and retained idempotent outcomes.

## What Changes

- Add only PUT `/api/v1/roles/{role_id}/permissions`, authenticated with one current Me and exact `iam.role.permission.update`, followed by one existing `ReplaceRolePermissions` RPC.
- Require path role ID, Version, Idempotency-Key, an explicit `permissions` object with an optional `codes` string array, and a bounded audit reason. Missing/null permissions is invalid; a present empty set clears every mapping. Trim, sort and deduplicate codes without an invented item-count limit.
- Return the original safe backend role, permission set and explicit changed boolean, including no-op/replay results, without refetch or local replay/version logic.
- Preserve backend ownership of target protection, registered same-application membership, stale-version ordering, atomic mapping/version/audit/outbox effects and next authoritative effective-permission evaluation.
- Extend early no-store to the exact nested permissions path and retain existing bearer, CORS, shared TLS/context/error and cookie boundaries.
- Preserve catalog, creation, information update and status contracts. User-role assignment, application access, permission-definition changes and alternative mutation aliases remain outside this change.

## Capabilities

### New Capabilities

- `role-permission-replacement`: Explicit complete permission-set replacement and clear intent, exact authority, mandatory version/key, safe original results and backend-owned mutation semantics.

### Modified Capabilities

- `role-catalog`: Permit the independent PUT permissions route to coexist without changing reads, grants, headers or envelopes.
- `role-update`: Preserve information-only PATCH and optional-key semantics alongside independently authorized permission replacement.
- `role-status-management`: Scope its prohibition on permission replacement to the status operation, allowing the independent PUT route while retaining status-only behavior.

## Impact

- Add roles domain/usecase/handler/gateway contracts; extend `internal/app/roles_routes.go`, the reusable authservice RoleService wrapper and its additive injection seam, and exact-path browser no-store policy.
- Add scenario coverage under root `test/`, including HTTP integration, generated-SDK TLS/metadata/context checks and concurrent coexistence; document the body, clear examples and role-route authority/header matrix in README during apply.
- Use the pinned generated contract already containing `ReplaceRolePermissions`; no protobuf generation, dependency/configuration changes, local persistence, new connections, sibling edits or changes to existing endpoint payloads are required.
