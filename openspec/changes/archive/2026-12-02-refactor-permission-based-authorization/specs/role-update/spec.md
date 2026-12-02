# role-update Delta

## MODIFIED Requirements

### Requirement: Preserve backend protection version checks and authoritative no-op behavior

Backend SHALL remain authoritative for current method/IAM/permission checks, target existence, protected system and legacy roles, custom IAM role eligibility and system application protection, eligibility and version comparison. REST SHALL allow syntactically valid updates to reach the backend without local ACTIVE-role/application restrictions; existing custom roles in DISABLED applications SHALL not be denied solely by REST. New stale requests SHALL preserve VERSION_CONFLICT before no-op, including same-value input. A valid same-value request SHALL still dispatch once and return backend changed=false; REST SHALL NOT short-circuit based on local comparisons. Effective writes, one-step role version increment, NO_OP audit without version/event changes, and no changes to user/auth versions, sessions, assignments, permissions or access SHALL remain backend-owned.

#### Scenario: New same-value and stale same-value requests

- **WHEN** the backend accepts an unkeyed same-value request with current version or rejects the same values with a stale version
- **THEN** REST returns changed=false with the original role or the safe version conflict respectively, after exactly one UpdateRole and without local no-op success

#### Scenario: Protected roles and disabled business state

- **WHEN** a protected system or legacy role is targeted even for a nominal no-op, or an eligible custom role belongs to a disabled business application or is DISABLED
- **THEN** REST preserves backend protection/eligibility decisions without a pre-read, invented ACTIVE requirement, activation or alternate mutation
