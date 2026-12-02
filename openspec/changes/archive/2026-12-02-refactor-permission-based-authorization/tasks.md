# Tasks

Proceed only after approval. Use the [cross-repository acceptance ledger](../../../../../mini-frontend/openspec/changes/implement-authentication-and-access-control/authorization-discovery.md) for A–I results; producer owns IAM delegation and PostgreSQL guarantees.

See [current REST verification evidence](evidence.md).

## 1. REST collection policy

- [x] 1.1 Apply existing bearer authentication and exact `iam.user.read` to explicit ListUsers GET and standard HEAD. Remove unused role middleware/helper only after verifying all callers. Keep response/query/cursor/cache, public auth, POST `/users`, target routes, CORS and cookie/session behavior independent.
- [x] 1.2 Update shared app fixtures and REST inventories with permission-only actor, different roles and equal grants, false/missing grant even with role 2, restricted, dependency error and backend denial following successful Me. Verify one eligible Me then ListUsers, no business RPC on local denial, and zero-RPC allowed preflight.
- [x] 1.3 Verify existing role endpoints forward valid custom IAM payloads and preserve safe downstream denial/error/version/key behavior. Update affected docs; no extra local role or delegation check. Use approved aligned producer for real custom-role outcomes.

## 2. Regression and handoff

- [x] 2.1 Run targeted app/auth/users/catalog/role/integration and full repo suites, relevant concurrency checks, strict OpenSpec and diff whitespace checks. Preserve existing other endpoint policies using the authoritative REST matrix.
- [x] 2.2 Verify both backend components against A–I on approved fixtures. Capture browser-direct non-admin reads with the aligned contract, audit count and cases not tested live. Keep transport and mixed-version rollout separate; no live grant/account changes or deployment under this proposal. Confirm frontend MVP 2–3 prerequisite only after acceptance.
