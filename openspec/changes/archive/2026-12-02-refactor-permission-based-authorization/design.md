# Design

## Context

[`internal/app/routes.go:33–38`](../../../../internal/app/routes.go#L33) installs an authenticated group with `RequireRole(RoleAdmin)`; [`users_routes.go:68`](../../../../internal/app/users_routes.go#L68) is its only production caller. `RequireRole` even ignores its argument and checks role `2`. Most other routes already require exact `/me` permissions and ownership or lifecycle as applicable. See the [cross-repository endpoint inventory](../../../../../mini-frontend/openspec/changes/implement-authentication-and-access-control/authorization-discovery.md). Producer ListUsers already has a primary-snapshot `iam.user.read` check.

## Goals / Non-Goals

One permission-only ListUsers entry without coarsening auth on any sibling route. No new generic middleware library, role lookup, proxy, endpoint, wire shape or public browser policy. Preserve target role restrictions and privilege delegation in the producer.

## Decisions

- Replace broad admin-prefix authorization with explicit existing authentication on Users collection GET and its standard HEAD; use the same unrestricted/principal/exact-grant pattern as other Users features. One Me per applicable request; no ListUsers RPC on known missing/false grant or restricted actor, and propagate downstream deny when the current state changes after Me. Valid dependency errors do not become visible user data. AuthN and useful authorization remain separate. Remove private role middleware and helper only if no callers remain; preserve response `role_codes` and numeric list filter. Keep public Register/Login paths and method separation from POST `/users`, dynamic target paths, OPTIONS and scope/trailing-slash behavior.
- Keep BFF as transport and early isolation boundary. All mutation keys, Version/Idempotency-Key, self-service and restricted policy remain independent. Do not add a read requirement to a command. Existing role route adapters already validate namespace-shaped syntax without rejecting `iam`; forward eligible request once, retain producer result/error; no local guess from role code or namespace about target mutability or assignability. Role mutations remain exclusively authorized by the producer's existing locked path and its [new custom IAM rules](../../../../../grpc-auth/openspec/changes/archive/2026-12-02-refactor-permission-based-authorization/design.md).
- Replace normative coexistence text that freezes old ListUsers admin behavior. Keep same wire format, query semantics, CORS, cookies, standard HEAD, existing list/preflight cache headers, locale and request metadata. Intentional compatibility change: a verified non-admin `iam.user.read` holder now receives whatever ListUsers returns for the same request and resource constraints; only the absence of the role is no longer a reason for HTTP 403. No reversion to authorization by numeric role in the frontend.

Unsupported methods on registered Users paths use Fiber's `Allow` header and a localized HTTP 405 / `MNA` envelope. This replaces the accidental legacy prefix-gate result without authenticating an unsupported method. Unmatched paths remain 404; other features keep their current routing behavior.

## Risks / Trade-offs

Some existing auditors or custom identities can gain collection access by design from already granted `iam.user.read`. Review existing grants and data shape on an approved dataset, never rewrite grants during automated verification. A still-running old REST instance can reject a valid reader; frontend MVP 2–3 must verify the aligned BFF, not add a temporary role check. Frontend MVP 1 remains independent if it leaves Users under backend-authoritative rendering/error handling after session verification, and does not advertise the final permission-only navigation.

## Migration Plan

No DDL, seed, protobuf or API version. Verify existing downstream service scope and unchanged ListUsers response on an approved fixture. Run REST route, integration and producer-coupled acceptance, then release-gate the frontend. Preserve the existing CORS/TLS/session deployment topology; no deployment or data changes in this proposal.
