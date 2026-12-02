# role-permission-replacement Delta

## MODIFIED Requirements

### Requirement: Preserve authoritative protection stale ordering and mapping effects

Backend SHALL remain authoritative for current actor/method/IAM checks, role existence, protected system and legacy roles, custom IAM role eligibility and system application protection, registered same-application membership, eligibility, locks and version comparison. REST SHALL NOT deny an otherwise eligible custom role solely for DISABLED role/business-application status or apply creation-only ACTIVE/version-1 rules. New stale requests SHALL preserve VERSION_CONFLICT before no-op, including same-set/empty-on-empty intent. Valid new same-set requests SHALL still dispatch once and return backend changed=false, with backend-owned NO_OP audit and no version/event changes. Effective replacement/clear SHALL preserve one backend role-version increment and atomic mapping/version/audit/outbox/key persistence. REST SHALL issue no writes to users/auth versions, sessions/refresh, assignments, application access, role information/status or permission definitions. The next authoritative effective-permission evaluation and contributions from overlapping eligible roles SHALL remain backend-owned, without a promise of global logout or complete user access revocation.

#### Scenario: Effective replacement clear and same-set no-op

- **WHEN** backend accepts replacement/clear with changed=true or a current-version same-set/empty-on-empty command with changed=false
- **THEN** the original result returns after one command without local comparison, extra side effects or local version increment

#### Scenario: Stale no-op and protected target

- **WHEN** a new same-set request is stale, or a protected system or legacy role is targeted even with unchanged mappings
- **THEN** backend conflict/protection remains authoritative rather than local no-op success

#### Scenario: Disabled application and access boundary

- **WHEN** backend accepts an eligible custom role in a DISABLED business application or replaces mappings used by overlapping roles
- **THEN** REST preserves the result without activating state, changing assignments/access/sessions or computing effective user grants
