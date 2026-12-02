# role-status-management Delta

## MODIFIED Requirements

### Requirement: Preserve backend protection version ordering and status effects

Backend SHALL remain authoritative for current actor/method/IAM checks, target existence, protected system and legacy roles, custom IAM role eligibility and system application protection, eligibility, locks and version comparison. REST SHALL not deny a custom role solely because its business application is DISABLED, or perform an eligibility pre-read. A new stale request SHALL preserve VERSION_CONFLICT before no-op, including same-status input. Valid same-status requests SHALL still perform one command and return backend changed=false with no local shortcut; backend SHALL own NO_OP audit and no version/event changes. Effective status mutation SHALL retain exactly one backend role-version increment and atomic status/version/audit/outbox/key persistence. REST SHALL NOT change role-permission mappings, user/auth versions, sessions/refresh, assignments or application access. Disable's effect on next authoritative permission evaluation, overlapping eligible roles and enable not restoring revoked assignments SHALL remain backend-owned; response SHALL NOT promise global logout or identify affected users.

#### Scenario: New effective change same-status no-op and stale request

- **WHEN** backend accepts an effective status change or same-status current-version command, or rejects a new stale same-status request
- **THEN** REST returns the backend changed true/false compact result or safe version conflict respectively after one command, with no local increment/no-op decision

#### Scenario: Protected role and disabled business application

- **WHEN** a protected system or legacy role is targeted even for a no-op or a custom role belongs to a disabled business application
- **THEN** backend protection/eligibility is preserved without REST bypass, invented ACTIVE-application gate, pre-read or activation fallback

#### Scenario: Access effects remain authoritative

- **WHEN** a role is disabled or re-enabled while users have overlapping or revoked assignments
- **THEN** REST issues only ChangeRoleStatus and does not revoke sessions, restore assignments, replace permissions, grant access or calculate affected/effective users
