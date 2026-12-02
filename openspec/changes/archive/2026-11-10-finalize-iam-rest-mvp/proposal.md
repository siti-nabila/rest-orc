# Proposal

## Why

The IAM REST feature increments are implemented and archived, but their contracts and evidence are scattered across feature documentation and isolated scenarios. A consolidated inventory, connected acceptance flows and consumer-readiness handoff are needed to close local REST work without mistaking controlled tests for live deployment readiness.

## What Changes

- Reconcile the existing 40 primary IAM HTTP operations with 36 business RPCs from the pinned 37-method contract, explicitly accounting for derived options, local CSRF bootstrap, protected HEAD/preflight and separate liveness. TesRPC remains an intentionally unexposed diagnostic method.
- Publish a source-linked API/contract matrix covering identity, exact permissions, request sources, version/idempotency requirements, precise response/error shapes, browser effects and test evidence. Correct stale documentation against approved specs/current source without changing runtime behavior.
- Add connected scripted acceptance through existing HTTP and generated-SDK TLS harnesses: registration/activation/login, admin-created restricted-user password recovery, role/application-access/effective-permission/evaluation/revocation/audit, and browser refresh/logout. Preserve exact call budgets, current-authority/error boundaries and one reusable connection.
- Record reproducible local checks and a separate consumer-readiness checklist with owners, evidence needed and unresolved external gates. Actual TLS/caller rotation, trusted proxy/IP, browser implementation, backend database/admin readiness and deployment approval remain unverified until separately evidenced; DEP-01 is not closed by this work.
- Keep production code, all public/downstream contracts, dependencies, configuration, 4 KiB HTTP limits, main specs, archives, Graphify and unrelated working-tree changes intact. Behavior gaps found during reconciliation are reported for a separately authorized change rather than fixed or waived here.

## Capabilities

### New Capabilities

None. This change adds documentation and verification of already specified behavior. `.openspec.yaml` declares `skip_specs: true`; no delta or new main capability is created.

### Modified Capabilities

None. The 25 existing main specs remain authoritative and unchanged, including deliberate legacy REST boundaries such as ListUsers' additional local role gate.

## Impact

- Add consolidated documents under docs/ for the REST contract matrix, consumer readiness and actual local evidence; update README and the historical validation guide where statements no longer match implemented contracts.
- Extend only root test/ app/integration/scenario/fixture code needed for exhaustive route reconciliation and connected acceptance, reusing the existing nine-service TLS bufconn harness. No production test hooks, new server/framework or backend policy/database emulator.
- Planned apply verification includes focused/full Go tests, build, vet, affected race checks, unchanged-production/scope review and strict OpenSpec validation. Previously reported 5,888 full-suite tests are historical baseline evidence, not checks run by this planning workflow.
- No deployment, actual-environment probes, credential provisioning/rotation, migrations/seeds, Docker, sibling edits, frontend implementation, Git mutations or network-backed acceptance are authorized. Completing this local handoff does not declare the overall live MVP or backend DEP-01 PASS.
