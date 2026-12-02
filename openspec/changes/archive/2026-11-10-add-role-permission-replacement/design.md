# Design

## Context

See proposal.md for motivation. The roles feature already has small read, creation, information-update and status flows, composed in `internal/app/roles_routes.go`. Handlers live directly in `internal/features/roles/handler/`; owning-domain HTTP DTOs contain no Fiber/protobuf/client dependencies. Each protected role route uses the existing authentication middleware once, followed by a feature usecase and authservice gateway.

The pinned `api-contracts` version `v0.0.0-20261023084653-d32fd5c1bab4` already provides `PermissionSet`, `ReplaceRolePermissionsRequest`, `ReplaceRolePermissionsResponse` and the generated RoleService method. Its request has four fields: role_id, permissions, reason and optional expected_role_version. Message presence distinguishes absent intent from an empty repeated code set. The response has role, permissions and changed.

Read-only verification against the companion contract document and grpc-auth domain/handler/`features/role/permissions.go` confirms exact `iam.role.permission.update`, mandatory key/version, normalized canonical sets, same-application registered membership, protected-role rules and backend-owned replay/version/audit/outbox semantics. No sibling change is required. Graphify's extracted role dependency links were used for routing; its recorded revision does not capture the whole working tree, so current source was checked directly.

The existing status flow supplies the required-header and audit-reason conventions; creation supplies the permission grammar and final-set response validation example. Creation's safe result checks additionally require ACTIVE/nonsystem/version 1 and therefore cannot be reused wholesale for an existing role. `safeRole` provides the compatible common 13-field mapping.

## Goals / Non-Goals

**Goals:** Keep explicit set presence and full replacement semantics through every boundary; add one independently injectable command on the existing connection; validate original command results without losing retained snapshots; extend exact-path early browser policy and prove compatibility under concurrent requests.

**Non-Goals:** No local role store, effective-permission calculation, replay engine, version arithmetic, retry mechanism, generated-contract changes or general constructor refactor. This change owns neither user-role assignment nor application access and will not orchestrate those operations. No catalog, creation, information or status request/response shape changes are needed.

## Decisions

### 1. Preserve backend message presence with a nested permission-set DTO

Use a domain-owned request body with `Permissions *PermissionSet` and `Reason *string`; the set owns `Codes []string`. The typed command carries numeric RoleID/Version and the selected key separately. A normalized request owns a new set, code slice and reason value so caller input cannot be mutated. A present set with nil/empty codes stays present in protobuf.

Representative bodies:

```json
{"permissions":{"codes":["clm.contract.read","clm.contract.approve"]},"reason":"Review policy revised"}
```

```json
{"permissions":{"codes":[]},"reason":"Remove obsolete role grants"}
```

Missing/null permissions is invalid. `{}`, `{"codes":null}` and `{"codes":[]}` inside a present permissions object are equivalent empty sets, matching the backend repeated-field contract. Root `permission_codes` remains an ignored unknown field, as does caller-supplied state. Nonstring/null elements must fail; Go JSON decoding of a null string element must never accidentally turn a nonempty invalid selection into a valid empty set. Unknown set members are ignored. No new Content-Type condition is introduced.

A flat optional array modeled after creation was considered; its omitted/null default would lose required set intent. The nested message maps that intent directly to the existing RPC. No grant/revoke/merge alternative is introduced.

### 2. Keep authority and local validation in the established order

The handler parses target/header/JSON syntax. The usecase rejects nil context/zero actor, restriction or lack of the exact permission-update grant before semantic body validation. It then normalizes/validates an owned request and dispatches once through a small domain gateway interface. Reuse ParseRoleID and compatible header/text primitives inside the roles package while preserving existing exported signatures and behavior.

Canonicalize codes with Unicode edge trim, lowercase ASCII grammar validation, copy/sort/deduplication and no count cap. Do not enforce a target application prefix locally: the request contains no trusted application identity. grpc-auth checks both namespace and application ID against the target and registered permission catalog. Requiring a role or permission read grant, caller ownership of selected grants, or pre-reading the role would add unauthorized coupling and race with the command.

Reuse the existing reason bounds and Unicode/no-NUL behavior. Accumulate safe fields `permissions`, `permissions.codes` and `reason` independently. Add only missing local dictionary entries for explicit presence/code syntax and the narrow client infrastructure guards; keep the shared business-error registry unchanged. Existing creation messages include application-specific semantics and should not falsely suggest REST knows the target application here.

### 3. Add a separate generated-SDK seam on the existing transport

Extend `internal/client/authservice/role_client.go` with a one-method `RolePermissionReplacementService`, a Client method named `ReplaceRolePermissions`, and an additive `NewWithRolePermissionReplacementService` constructor composed on `NewWithRoleStatusService`. Keep every earlier interface, constructor signature, injection and guard compatible. Default construction initializes the generated RoleService client on the existing transport connection, alongside the other role seams. Add the corresponding field in `auth_client.go` and default installation in `self_session_client.go`.

The wrapper follows the existing nil-context/request/response checks, bounded RequestContext and deferred cancellation. It forwards dependency errors unchanged. No new client connection, retry policy, service credential or environment key is needed. Expanding read/update/status interfaces was considered and would force existing independent consumers to implement an unrelated mutation.

### 4. Map one authoritative command and validate its original final set

Add `gateway/authservice/replace_role_permissions.go` with a small consumer-owned client interface. Direct gateway consumers receive the same typed validation protection. Capture original numeric target and canonical selected set before calling dependencies; build a separately owned protobuf PermissionSet/code slice and expected-version pointer. Copy outgoing metadata, delete inherited version/idempotency-key and set exactly one selected HTTP key. Keep reason only in the request payload.

Invoke only `/role.v1.RoleService/ReplaceRolePermissions`. Validate the response using `safeRole`, original target equality, safe five-field permissions, role-application ID/code equality, unique permission IDs/codes and exact original canonical code membership/cardinality. Preserve backend order and historical safe text. An empty set maps to a nonnil empty REST slice. Copy nullable role strings and collections at ownership boundaries. Preserve changed=false explicitly.

Do not apply creation's initial-state checks or compare returned version to expected+1; a retained result can be older than current state, and a valid no-op has no increment. No GetRole recovery is allowed. Reusing the whole creation mapper or rebuilding a result from current catalog data would corrupt legitimate original command results. Nil/mismatched/malformed success fails wholly through the shared internal-error path, even when the command might already have committed.

### 5. Keep backend mutation semantics authoritative

REST represents the full set and audit reason only. grpc-auth owns current authority, protected-role checks, eligible custom roles in disabled applications, registered same-app resolution, stale-version-before-no-op, mapping differences and one-step effective role version changes. Mapping/version/audit/outbox/key persistence remains atomic downstream. No-op and retained replay must still dispatch once; there is no local set comparison shortcut.

Backend fingerprinting includes canonical codes, normalized reason, expected version and required presence. Current authority is evaluated before retained replay; replay is before current version comparison. Replays within the backend's 24-hour retention return the exact original safe role/set/changed. Different retained intent returns a conflict. REST neither computes fingerprints nor caches responses and never retries a possibly committed command. Changes to next authoritative effective permission do not imply session revocation, assignment/access edits or removal of contributions from overlapping roles.

### 6. Add exact route wiring and early cache coverage

Create `handler/role_permission_replacement_handler.go` and `usecase/replace_role_permissions.go`, with feature DTO/contract/validation files under roles/domain. Register PUT `/roles/:role_id/permissions` in the existing role composition after the established routes, using the same authentication handler once. The standalone handler retains no-store and shared response writer behavior.

Copy all parsed Idempotency-Key values before reading Version: fasthttp PeekAll reuses the result slice, so reading both before copying risks replacing the key with the version. Keep parsed key bytes opaque, including commas/internal spaces. Expected version goes only into payload, never metadata.

Extend `LifecycleNoStore` with the exact two-segment target/permissions matcher alongside target/status, including configured prefix and existing case/trailing-slash handling. Do not match arbitrary role descendants. CORS already supports PUT and both technical headers; no CORS list or cookie-auth change is needed. Verify zero-RPC allowed preflight and no-store even before CORS/auth failures. The role-catalog/update/status deltas explicitly permit coexistence. Creation's existing prohibition concerns PUT creation operations, so it requires no spec delta.

### 7. Verify through the existing scenario and TLS harnesses

Keep every test under root `test/` and use existing runner/scenario conventions. Add owned request/result fixtures and focused mocks for domain/usecase/handler/gateway/client. Reconcile role-method inventories in existing app creation/update/status scenarios and extend the shared app fixture with the new command.

Extend the single RoleService registration in the integration TLS bufconn harness, covering exact generated full method, four-field payload, present empty PermissionSet and expected version, configured credential/original bearer, key/metadata isolation, earlier deadlines/cancellation, safe errors and malformed result rejection. Backend-behavior tests use controlled original/no-op/replay/conflict outcomes; they verify forwarding and safe return, without claiming to test grpc-auth's database transaction here.

Use deterministic barriers or testing/synctest for mixed replacement/clear/no-op/replay/conflict alongside reads, creation, information/status changes and existing public/user/assignment/access flows. Assert one shared dial, one Me per protected request, zero public/preflight Me, no follow-up business RPC, independent code slices/presence/reason/key/version/locale/results and no races. Focused checks precede full test/build/vet and affected-package race checks.

## Risks / Trade-offs

- [Accidental clear from absent intent] → Pointer presence must survive normalization and protobuf mapping; test absent/null separately from all present-empty forms at HTTP and wire levels.
- [Grant confusion with iam.role.update or selected permissions] → Test each exact grant independently across all role operations and keep the usecase check before semantic validation.
- [Caller/dependency mutation changes the comparison set or key] → Clone normalization input, outgoing slices/pointers and metadata, capture original target/set, and exercise mutation plus concurrency scenarios.
- [Shared constructor and route inventories regress] → Add one composed seam without expanding old ones; run old seam/default-client and all role-route regressions.
- [Successful command followed by invalid result or timeout] → Return the existing safe error without retry/refetch/compensation or a rollback claim; backend owns reconciliation/idempotency.
- [No live downstream verification in this repository] → Pin mapping to the existing contract and controlled generated-SDK tests; operational method/IAM allowlisting remains a deployment prerequisite.

## Migration Plan

Apply is additive and requires no dependency, schema, storage or runtime-key migration. After repository checks pass, deployment must permit Me and the exact ReplaceRolePermissions full method for the configured service/IAM namespace and the actor's exact grant. This proposal does not perform deployment or alter that policy.

Rollback removes the additive REST wiring and client/feature additions while retaining prior routes. It does not undo mappings/version/audit already committed downstream; callers retain their original required keys for backend-supported retries through an available authorized endpoint.
