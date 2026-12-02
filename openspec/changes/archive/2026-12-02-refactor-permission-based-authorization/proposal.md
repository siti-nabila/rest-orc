# Proposal

## Why

REST ListUsers still requires numeric role `2` even when `grpc-auth` grants `iam.user.read`. The seeded auditor and identically entitled custom roles must not receive different feature decisions because of role identity.

## What Changes

- Authorize existing `GET` and framework-standard `HEAD /api/v1/users` using the existing verified unrestricted Me principal and exact `iam.user.read`; retain current producer authorization and remove the legacy admin group gate. No new general authorization framework.
- Preserve response/query, pagination, numeric role filter, CORS and cookie contracts, public Register/Login and every other endpoint's existing command policy. Reconcile normative legacy ListUsers references and tests.
- Return HTTP 405 / `MNA` with `Allow` for an unsupported method on a registered Users path, without an authorization lookup. Unknown paths keep 404; other features are unchanged.
- Forward valid custom IAM role inputs using existing role routes and request/response shapes. The [producer change](../../../../../grpc-auth/openspec/changes/archive/2026-12-02-refactor-permission-based-authorization/proposal.md) owns IAM eligibility, delegation and system-role protection; REST does not compute them or assume all IAM targets are protected.

## Capabilities

### New Capabilities

- `iam-users-list-authorization`: explicit permission-only authorization of the existing REST Users collection and protected HEAD.

### Modified Capabilities

- `admin-session-management`, `admin-user-creation`, `audit-log-reads`, `effective-permissions`, `me-profile`, `my-password-change`, `my-profile-update`, `role-catalog`, `user-application-access`, `user-detail`, `user-profile-update`, `user-role-management`, `user-status-management`: reconcile ListUsers route coexistence and authorization references; preserve independent policies and wire behavior.
- `role-creation`, `role-permission-replacement`, `role-status-management`, `role-update`: preserve producer-owned system and legacy protection while forwarding eligible custom IAM operations.

## Impact

- `internal/app` Users route composition, ListUsers boundary, shared test wiring and REST operation inventory. Existing gRPC method, metadata, locale, timeout and error envelope remain. Related specs change only conflicting clauses, not unrelated endpoint policies.
- [Frontend change](../../../../../mini-frontend/openspec/changes/implement-authentication-and-access-control/proposal.md) depends on verified permission-only ListUsers for MVP 2–3; custom IAM scenarios require both backend components. No API version, protobuf, schema, seed, TLS, CORS or deployment changes.
