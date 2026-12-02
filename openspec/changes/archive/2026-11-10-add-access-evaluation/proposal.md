# Proposal

## Why

REST exposes descriptive effective permissions but cannot request the backend's current decision for one exact permission. Exposing EvaluateAccess gives verified users a fresh, namespace-scoped self decision without treating a permission list, role snapshot or cached result as authority.

## What Changes

- Add GET `/api/v1/me/access-evaluation` and protected HEAD, using required `application_code` and `permission_code` query values. Each eligible request performs one Me followed by one EvaluateAccess; no administrative grant or selected-user shortcut is added.
- Normalize surrounding whitespace, validate exact lowercase codes and matching namespace, and reject repeated supported query keys. Ignore unused body/query claims and mutation preconditions without letting them select identity or service authority.
- Return HTTP 200/code SS for all valid backend decisions, including `allowed=false`, with explicit safe reason and verified-self metadata. Keep authentication, namespace, dependency and malformed-success failures as safe errors rather than invented decisions.
- Reuse the existing TLS/credential/connection/context/error boundaries and exact-path no-store/browser policy. No local resolver, cache, automatic retry, resource-action authorization ticket or REST audit writer is introduced.
- Preserve the existing 4 KiB HTTP read buffer, public APIs, main specs, archived changes and unrelated working-tree changes. This increment does not provision caller credentials/namespaces or deploy either service.

## Capabilities

### New Capabilities

- `access-evaluation`: Verified-self exact permission evaluation, namespace-scoped backend authority, precise safe decisions, bounded fresh reads and HTTP/browser compatibility.

### Modified Capabilities

None. Effective-permission views remain descriptive and the shared HTTP error contract is reused unchanged.

## Impact

- Introduce `internal/features/authorization/{domain,usecase,handler,gateway/authservice}` and composition in `internal/app/authorization_routes.go`, sharing the existing authenticated me router. Handlers live directly under handler/.
- Add a one-method AuthorizationService SDK wrapper/default/additive injection constructor to the existing authservice client. Pinned `api-contracts v0.0.0-20261023084653-d32fd5c1bab4` already contains EvaluateAccess; no dependency, protobuf, environment or transport-limit change is needed.
- Extend root test/ domain/usecase/gateway/client/HTTP/app/browser/TLS/concurrency scenarios and README during implementation. Add one AuthorizationService registration to the existing TLS harness, preserving its single connection and lifecycle.
- Backend remains responsible for current session, service-method/namespace authority, primary snapshot, application/access/contribution policy, admission and independent failure-attempt auditing. Local controlled tests will not establish live SQL/storage/provisioning/deployment readiness. No Docker, sibling edits or Git mutations are included.
