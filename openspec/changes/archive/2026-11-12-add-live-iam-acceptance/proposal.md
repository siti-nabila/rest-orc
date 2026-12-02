# Proposal

## Current execution decision — 12 November 2026

The user explicitly requested resuming the remaining tasks through Postman CLI only, using Postman MCP for collection inspection/synchronization and without operating Postman Apps. Execute the existing IAM scenarios against the same real local services/database. The run-owned restricted-account password change is part of this authorized CLI flow; the earlier GUI handoff rule applies only to computer-use execution. Do not change operator credentials or other prerequisite/security boundaries. Independent manual requests now use `execution_mode=manual`; ordered Send uses `acceptance`, and CLI uses `runner`.

## Why

Existing IAM acceptance exercises REST against controlled gRPC fixtures, so it does not establish behavior through running local `rest-orc`, real `grpc-auth`, and persistent data. The user wants user-like Postman requests against both live applications, using the local database already selected by normal `grpc-auth` configuration.

## What Changes

- Deliver an importable Postman collection, blank local environment template, and step-by-step runbook for manual requests and ordered Collection Runner execution against the real REST listener.
- Use the user-selected IAM system profile (`application_code=iam`, `permission_code=iam.user.read`, approved 12 November 2026): 91 visible requests covering 35 primary operations. Cover account/profile/session flows, catalogs, effective permissions, operator ALLOWED / subject PERMISSION_MISSING, protected custom-role creation and protected IAM application-access changes, audit, validation, owned-profile idempotency/stale-Version and CSRF cases. Explicitly exclude role metadata/status/permission mutations and user-role grant/revoke; retain all 40 operations in the coverage matrix with five OUT_OF_SCOPE rows. This supersedes the earlier full business-application journey.
- Bind execution to the user's existing local setup: `grpc-auth` reads its normal `env.yaml` and uses that configured database without replacement, reset, migration, seed or direct SQL writes. Changes occur through public REST operations on newly created run-owned users and sessions; existing roles remain read-only references; existing admin/catalog data serve as prerequisites.
- Keep actor credentials and cookies separate, capture real IDs/versions from responses, stop dependent mutations on unexpected failures, and retain run-owned records for inspection and repeatable diagnosis.
- Add offline artifact checks under root `test/` and a sanitized live-evidence template distinguishing artifact validation, actual HTTP observations and unverified browser/deployment behavior. Later apply prepares artifacts and executes the bounded local scenarios when prerequisites are available; missing prerequisites remain BLOCKED with a specific reason.

## Capabilities

### New Capabilities

None. This is acceptance tooling and documentation for existing APIs, not a new product capability. `.openspec.yaml` declares `skip_specs: true`.

### Modified Capabilities

None. Existing main specs remain authoritative. Contract disagreements discovered during live acceptance are reported without changing runtime behavior or relaxing expected results.

## Impact

User-authorized local prerequisite exception (11 November 2026): add the missing private `CommandFingerprint` to normal `grpc-auth/env.yaml`, complete the private REST service-token/Origin/CSRF configuration using the existing matching service credential, start both current services and register a new bootstrap-admin candidate through REST. The account starts PENDING; the user will perform activation/admin assignment with a separately reviewed account-specific SQL file. No backend source, dependency, caller allowlist or existing account is changed. Record this provisioning separately from acceptance.

Subsequent explicit user approvals on the same date also cover local/private credential storage in the user's Postman, importing only the existing CA into Postman trust, ensuring all 36 business caller grants (the full list was already present when rechecked, so no duplicate grant edit), and executing the reviewed bootstrap SQL for account 43 only. That transaction activates the account, assigns the existing platform-admin role/IAM access and replaces its initial password. These are prerequisite exceptions, not assertions that SQL/bootstrap provisioning itself passes API acceptance. Global macOS trust, other accounts and application contracts remain unchanged.

- Planned artifacts: `test/acceptance/postman/` collection/environment, `test/integration/iam_acceptance_artifacts/` offline checks, `docs/iam-live-acceptance.md`, and `docs/iam-live-acceptance-evidence.md`; scoped README/readiness links and ignore rules for private local outputs if needed.
- A later live run creates persistent data in the existing local database and operator login sessions. It does not mutate the operator's profile/status/password/roles or revoke their other sessions. No automatic data deletion or broad cleanup is included.
- No production Go, public/downstream contract, dependency, runtime configuration format, sibling repository, Graphify or deployment change. No Docker or live service/database access during this proposal. Service startup and local HTTPS prerequisites are documented without weakening TLS or cookie policy.

12 November 2026 Login-only authorization: the user explicitly approved running the existing grpc-auth docs/sql/session-lifecycle/01_session_generation.sql against the same normal local database to resolve the missing sessions.auth_version column. The reviewed migration committed with UPDATE 0 and no source/config/dependency edits. Postman CLI then passed only LIVE-00.01 and LIVE-00.02 (200/SS Login; 2 requests, 2 assertions, exit 0). Me/catalogs and all later requests remain unexecuted by user scope; full live tasks remain open. This named migration is an exception to earlier no-migration language, not permission for other migrations or SQL writes.
