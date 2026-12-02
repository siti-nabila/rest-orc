# Proposal

## Why

REST exposes IAM management actions but has no authorized audit-history read. Exposing the existing ListAuditLogs RPC lets operators inspect actor/action/target history and typed before/after snapshots without adding local audit storage or changing backend audit production.

## What Changes

- Add GET `/api/v1/audit-logs` and its protected HEAD behavior, requiring one current unrestricted bearer identity and exact `iam.audit.read=true`. Each eligible read performs one Me followed by one ListAuditLogs; historical actor filters never establish caller identity.
- Support backend-compatible page/limit defaults, opaque last_id cursor, exact actor_user_id/actor_service/action/target_type/target_id filters and inclusive occurred_from/exclusive occurred_before instants. Combine filters with AND and retain backend-owned newest-first ordering, cursor binding and complete filtered totals.
- Retain the existing 4 KiB HTTP read buffer. The decoded 4096-byte application/backend cursor ceiling is subject to the combined encoded request-line/header budget; oversized HTTP requests can fail before feature middleware and are not guaranteed an application envelope or no-store header.
- Return a typed safe page with decimal-string BIGINT audit IDs, precise UTC timestamps, explicit nullable historical actors/metadata and nullable typed snapshots. Preserve nil versus present-empty snapshots and the pinned country_code field; never expose arbitrary JSON or generated/private fields.
- Reuse existing TLS/credential/context/error boundaries and connection, remove inherited mutation preconditions from copied business metadata, and apply exact-path early no-store without cookies, new CSRF/Origin requirements or retries.
- Preserve existing APIs and main specs. Audit creation/repair/retention/export, audit detail/search/options, access evaluation, backend database work and deployment remain outside this change.

## Capabilities

### New Capabilities

- `audit-log-reads`: Exact-authority historical audit listing, minimal pagination and cursor controls, validated exact/time filters, safe typed historical snapshots and secure read/browser behavior.

### Modified Capabilities

None. The existing shared error and protected-read contracts are reused without changing their requirements.

## Impact

- Introduce the audit feature's domain/usecase/handler/gateway and `internal/app/audit_routes.go` composition, with handlers directly in `internal/features/audit/handler/`.
- Add a narrow AuditService wrapper/default/additive injection constructor in the shared authservice client on the existing connection. The pinned api-contracts dependency already contains ListAuditLogs and typed snapshot messages, including country_code; no dependency/protobuf/configuration change is needed.
- Add root test/ domain/usecase/gateway/client/HTTP/app/browser/TLS/concurrency scenarios and README documentation during implementation. Preserve unrelated uncommitted work and Graphify artifacts.
- Backend service provisioning must permit the exact AuditService method and IAM namespace; live snapshot/SQL policy, retention and deployment readiness remain separate evidence. No Docker, local database, sibling edits, Git mutation or new infrastructure is required.
