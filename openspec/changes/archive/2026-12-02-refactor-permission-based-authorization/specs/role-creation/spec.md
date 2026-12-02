# Role Creation Delta

## MODIFIED Requirements

### Requirement: Normalize role definition text according to the backend contract

Creation SHALL trim surrounding Unicode whitespace from application_code, code, name and each present description, without lowercasing codes, collapsing internal whitespace or applying profile ASCII-only rules. Normalized application_code SHALL match `[a-z][a-z0-9_]*` in 1–50 ASCII bytes. Normalized role code SHALL match `[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*`, have exactly two segments, start with the selected application_code plus dot and be at most 100 ASCII bytes. Name SHALL contain 1–50 Unicode code points after trimming; present description SHALL contain 0–100. Text SHALL be valid UTF-8 and contain no NUL; internal valid Unicode and non-NUL characters SHALL remain unchanged. Limits on name/description SHALL count runes, not UTF-8 bytes. Local syntax validation SHALL NOT claim that an application exists, is ACTIVE or can host custom roles. Independent business-field failures SHALL accumulate using safe EN/ID/ZH messages without echoing private input.

#### Scenario: Unicode names and normalized code boundaries

- **WHEN** surrounding whitespace is supplied with a valid application/role code, a 50-rune non-ASCII name and a 100-rune description
- **THEN** those normalized values remain valid even when their UTF-8 byte lengths exceed the rune limits, and internal text is preserved

#### Scenario: Invalid definition syntax and limits

- **WHEN** codes are uppercase, cross-application, overlong or have extra/missing segments, or name/description exceed rune bounds or contain NUL/invalid UTF-8
- **THEN** safe localized field errors return without CreateRole and no case folding or character removal hides invalid business input

#### Scenario: Application eligibility remains downstream-owned

- **WHEN** a syntactically valid application code refers to a missing or disabled application, or a protected system application other than IAM
- **THEN** REST performs no eligibility read and preserves the backend creation decision without activating or replacing the application

### Requirement: Preserve backend atomic creation and retained replay semantics

Backend SHALL remain authoritative for current actor/method/IAM checks, eligibility of the selected application including eligible ACTIVE IAM, uniqueness, registered same-application permissions, database IDs/numeric role_code and atomic role/mapping/audit/outbox/idempotency persistence. REST SHALL forward one command per eligible request, including caller retries, without local fingerprints/records/replay caches, automatic retries, fallback commands or rollback writes. Equivalent canonical payload/key retries SHALL preserve backend replay behavior after fresh Me/current authority, including the original safe response rather than current mutable role state. Changed retained payload or description presence SHALL preserve the backend idempotency conflict. Expiry, resource-busy, duplicate code and ambiguous commit outcomes SHALL NOT trigger key replacement, hidden retries, GetRole recovery or automatic resubmission. Creation SHALL NOT assign the role, grant application access or change users/sessions.

#### Scenario: New creation and replay

- **WHEN** the backend creates a role or returns a retained original result for an equivalent canonical payload/key
- **THEN** REST returns that command result after one fresh Me and one CreateRole without another write or a refetch of current role state

#### Scenario: Changed intent or current authority

- **WHEN** a retained key is reused with changed content/description presence or the backend denies current authority after Me
- **THEN** the safe conflict/denial returns without replaying local success, changing keys, applying alternate mutations or bypassing authority

#### Scenario: Uncertain commit duplicate or busy resource

- **WHEN** the command returns commit/dependency failure, duplicate-code or resource-busy errors
- **THEN** REST does not retry, inspect the catalog to declare success, compensate mappings or alter user/application state
