# IAM REST consumer reference

This reference reconciles existing REST behavior to the pinned backend SDK; it does not change the contract. Read [local evidence](iam-rest-evidence.md) and [consumer readiness](iam-rest-readiness.md) separately. There are 40 primary operations: 36 business RPC operations, three derived option views and one local CSRF operation. The pinned nine services contain 37 RPCs; diagnostic `/user.v1.UserService/TesRPC` is intentionally unexposed.

## Operation inventory

Paths below use Fiber `:parameter` notation; replace each parameter before sending. Fiber materializes HEAD for every GET when routing initializes; effective-permission, evaluation and audit handlers also explicitly register it. HEAD runs the same authorization/downstream work and omits the body. `/livez` is local GET liveness, not a business/RPC readiness check. Allowed CORS OPTIONS is middleware-only, 204 with zero RPC, and not a separate IAM operation.

| ID | Method | Path | RPC | Kind |
| --- | --- | --- | --- | --- |
| register | POST | /api/v1/users/create | /user.v1.UserService/Register | business |
| login | POST | /api/v1/users/login | /user.v1.UserService/Login | business |
| me | GET | /api/v1/me | /user.v1.UserService/Me | business |
| password | POST | /api/v1/me/password | /auth.v1.AuthService/ChangePassword | business |
| refresh | POST | /api/v1/auth/refresh | /auth.v1.AuthService/RefreshSession | business |
| logout | POST | /api/v1/auth/logout | /auth.v1.AuthService/Logout | business |
| csrf | GET | /api/v1/auth/csrf | - | local |
| my-sessions | GET | /api/v1/me/sessions | /session.v1.SessionService/ListMySessions | business |
| my-session-revoke | DELETE | /api/v1/me/sessions/:session_id | /session.v1.SessionService/RevokeMySession | business |
| my-sessions-revoke-all | POST | /api/v1/me/sessions/revoke-all | /session.v1.SessionService/RevokeAllMySessions | business |
| my-profile | PATCH | /api/v1/me/profile | /profile.v1.ProfileService/UpdateProfile | business |
| users | GET | /api/v1/users | /user.v1.UserService/ListUsers | business |
| user | GET | /api/v1/users/:user_id | /user.v1.UserService/GetUser | business |
| user-create | POST | /api/v1/users | /user.v1.UserService/CreateUser | business |
| user-profile | PATCH | /api/v1/users/:user_id/profile | /user.v1.UserService/UpdateUser | business |
| user-status | PATCH | /api/v1/users/:user_id/status | /user.v1.UserService/ChangeUserStatus | business |
| user-sessions | GET | /api/v1/users/:user_id/sessions | /session.v1.SessionService/ListUserSessions | business |
| user-session-revoke | DELETE | /api/v1/users/:user_id/sessions/:session_id | /session.v1.SessionService/RevokeUserSession | business |
| user-sessions-revoke-all | POST | /api/v1/users/:user_id/sessions/revoke-all | /session.v1.SessionService/RevokeAllUserSessions | business |
| user-roles | GET | /api/v1/users/:user_id/roles | /user.v1.UserService/ListUserRoles | business |
| user-roles-grant | POST | /api/v1/users/:user_id/roles/grant | /user.v1.UserService/GrantUserRoles | business |
| user-roles-revoke | POST | /api/v1/users/:user_id/roles/revoke | /user.v1.UserService/RevokeUserRoles | business |
| user-applications | GET | /api/v1/users/:user_id/applications | /user.v1.UserService/ListUserApplicationAccess | business |
| user-application-grant | POST | /api/v1/users/:user_id/applications/:application_code/grant | /application.v1.ApplicationService/GrantApplicationAccess | business |
| user-application-revoke | POST | /api/v1/users/:user_id/applications/:application_code/revoke | /application.v1.ApplicationService/RevokeApplicationAccess | business |
| roles | GET | /api/v1/roles | /role.v1.RoleService/ListRoles | business |
| role-options | GET | /api/v1/roles/options | /role.v1.RoleService/ListRoles | derived |
| role | GET | /api/v1/roles/:role_id | /role.v1.RoleService/GetRole | business |
| role-create | POST | /api/v1/roles | /role.v1.RoleService/CreateRole | business |
| role-update | PATCH | /api/v1/roles/:role_id | /role.v1.RoleService/UpdateRole | business |
| role-status | PATCH | /api/v1/roles/:role_id/status | /role.v1.RoleService/ChangeRoleStatus | business |
| role-permissions | PUT | /api/v1/roles/:role_id/permissions | /role.v1.RoleService/ReplaceRolePermissions | business |
| applications | GET | /api/v1/applications | /application.v1.ApplicationService/ListApplications | business |
| application-options | GET | /api/v1/applications/options | /application.v1.ApplicationService/ListApplications | derived |
| permissions | GET | /api/v1/permissions | /permission.v1.PermissionService/ListPermissions | business |
| permission-options | GET | /api/v1/permissions/options | /permission.v1.PermissionService/ListPermissions | derived |
| my-effective | GET | /api/v1/me/effective-permissions | /user.v1.UserService/GetMyEffectivePermissions | business |
| user-effective | GET | /api/v1/users/:user_id/effective-permissions | /user.v1.UserService/GetUserEffectivePermissions | business |
| access-evaluation | GET | /api/v1/me/access-evaluation | /authorization.v1.AuthorizationService/EvaluateAccess | business |
| audit | GET | /api/v1/audit-logs | /audit.v1.AuditService/ListAuditLogs | business |

## Contract and acceptance references

Each operation links its authoritative main spec, HTTP adapter and existing TLS acceptance scenario. Group details and examples below refine input/output differences; they do not replace these sources.

| ID | Main spec | HTTP source | TLS scenarios |
| --- | --- | --- | --- |
| register | [spec](../openspec/specs/auth-session-lifecycle/spec.md) | [handler](../internal/features/auth/handler/auth_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/http.go) |
| login | [spec](../openspec/specs/auth-session-lifecycle/spec.md) | [handler](../internal/features/auth/handler/auth_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/http.go) |
| me | [spec](../openspec/specs/me-profile/spec.md) | [handler](../internal/features/auth/handler/auth_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/me.go) |
| password | [spec](../openspec/specs/my-password-change/spec.md) | [handler](../internal/features/auth/handler/auth_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/password.go) |
| refresh | [spec](../openspec/specs/auth-session-lifecycle/spec.md) | [handler](../internal/features/auth/handler/session_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/session.go) |
| logout | [spec](../openspec/specs/auth-session-lifecycle/spec.md) | [handler](../internal/features/auth/handler/session_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/session.go) |
| csrf | [spec](../openspec/specs/auth-session-lifecycle/spec.md) | [handler](../internal/features/auth/handler/session_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/session.go) |
| my-sessions | [spec](../openspec/specs/my-session-management/spec.md) | [handler](../internal/features/auth/handler/my_sessions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/my_sessions.go) |
| my-session-revoke | [spec](../openspec/specs/my-session-management/spec.md) | [handler](../internal/features/auth/handler/my_sessions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/my_sessions.go) |
| my-sessions-revoke-all | [spec](../openspec/specs/my-session-management/spec.md) | [handler](../internal/features/auth/handler/my_sessions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/my_sessions.go) |
| my-profile | [spec](../openspec/specs/my-profile-update/spec.md) | [handler](../internal/features/users/handler/users_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/profile.go) |
| users | [spec](../openspec/specs/auth-service-credentials/spec.md) | [handler](../internal/features/users/handler/users_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/http.go) |
| user | [spec](../openspec/specs/user-detail/spec.md) | [handler](../internal/features/users/handler/user_detail_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_detail.go) |
| user-create | [spec](../openspec/specs/admin-user-creation/spec.md) | [handler](../internal/features/users/handler/user_creation_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_creation.go) |
| user-profile | [spec](../openspec/specs/user-profile-update/spec.md) | [handler](../internal/features/users/handler/user_profile_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_profile.go) |
| user-status | [spec](../openspec/specs/user-status-management/spec.md) | [handler](../internal/features/users/handler/user_status_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_status.go) |
| user-sessions | [spec](../openspec/specs/admin-session-management/spec.md) | [handler](../internal/features/users/handler/admin_sessions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/admin_sessions.go) |
| user-session-revoke | [spec](../openspec/specs/admin-session-management/spec.md) | [handler](../internal/features/users/handler/admin_sessions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/admin_sessions.go) |
| user-sessions-revoke-all | [spec](../openspec/specs/admin-session-management/spec.md) | [handler](../internal/features/users/handler/admin_sessions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/admin_sessions.go) |
| user-roles | [spec](../openspec/specs/user-role-management/spec.md) | [handler](../internal/features/users/handler/user_roles_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_roles.go) |
| user-roles-grant | [spec](../openspec/specs/user-role-management/spec.md) | [handler](../internal/features/users/handler/user_roles_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_roles.go) |
| user-roles-revoke | [spec](../openspec/specs/user-role-management/spec.md) | [handler](../internal/features/users/handler/user_roles_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_roles.go) |
| user-applications | [spec](../openspec/specs/user-application-access/spec.md) | [handler](../internal/features/users/handler/user_application_access_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_application_access.go) |
| user-application-grant | [spec](../openspec/specs/user-application-access/spec.md) | [handler](../internal/features/users/handler/user_application_access_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_application_access.go) |
| user-application-revoke | [spec](../openspec/specs/user-application-access/spec.md) | [handler](../internal/features/users/handler/user_application_access_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/user_application_access.go) |
| roles | [spec](../openspec/specs/role-catalog/spec.md) | [handler](../internal/features/roles/handler/roles_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/role_catalog.go) |
| role-options | [spec](../openspec/specs/role-catalog/spec.md) | [handler](../internal/features/roles/handler/roles_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/role_catalog.go) |
| role | [spec](../openspec/specs/role-catalog/spec.md) | [handler](../internal/features/roles/handler/roles_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/role_catalog.go) |
| role-create | [spec](../openspec/specs/role-creation/spec.md) | [handler](../internal/features/roles/handler/role_creation_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/role_creation.go) |
| role-update | [spec](../openspec/specs/role-update/spec.md) | [handler](../internal/features/roles/handler/role_update_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/role_update.go) |
| role-status | [spec](../openspec/specs/role-status-management/spec.md) | [handler](../internal/features/roles/handler/role_status_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/role_status.go) |
| role-permissions | [spec](../openspec/specs/role-permission-replacement/spec.md) | [handler](../internal/features/roles/handler/role_permission_replacement_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/role_permissions.go) |
| applications | [spec](../openspec/specs/application-catalog/spec.md) | [handler](../internal/features/applications/handler/applications_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/application_catalog.go) |
| application-options | [spec](../openspec/specs/application-catalog/spec.md) | [handler](../internal/features/applications/handler/applications_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/application_catalog.go) |
| permissions | [spec](../openspec/specs/permission-catalog/spec.md) | [handler](../internal/features/permissions/handler/permissions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/permission_catalog.go) |
| permission-options | [spec](../openspec/specs/permission-catalog/spec.md) | [handler](../internal/features/permissions/handler/permissions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/permission_catalog.go) |
| my-effective | [spec](../openspec/specs/effective-permissions/spec.md) | [handler](../internal/features/users/handler/effective_permissions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/effective_permissions.go) |
| user-effective | [spec](../openspec/specs/effective-permissions/spec.md) | [handler](../internal/features/users/handler/effective_permissions_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/effective_permissions.go) |
| access-evaluation | [spec](../openspec/specs/access-evaluation/spec.md) | [handler](../internal/features/authorization/handler/evaluation_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/evaluation.go) |
| audit | [spec](../openspec/specs/audit-log-reads/spec.md) | [handler](../internal/features/audit/handler/audit_handler.go) | [scenarios](../test/integration/authservice/test_scenarios/audit.go) |

## Shared security, transport and error boundaries

All protected requests use `Authorization: Bearer <access-token>`. Cookie-only requests cannot replace a bearer outside the lifecycle endpoints. Missing bearer is 401 without Me. Authentication calls Me once; ordinary eligible business operations then call their one mapped RPC. Me itself totals one RPC. Public Register/Login, Refresh and Logout have zero Me; CSRF/liveness/preflight have zero RPC. Authenticated local no-op/rejection can total one Me and zero mutations. Unknown claims from body/query/headers do not grant service identity, namespace, role or permission.

Except Me/password and lifecycle exceptions below, the actor must be unrestricted. Management requires the exact permission marked true; wildcard/prefix/role-name/false grants do not substitute. Commands do not implicitly require catalog/user-read grants. ListUsers GET/HEAD and GetUser each require exact `iam.user.read=true` without a role prerequisite. Unsupported methods on registered Users paths return HTTP 405 with code `MNA` and `Allow`, without RPCs; unknown paths return 404. Backend rechecks current authority, method allowlist and namespace even after Me. Evaluation's service namespace follows the exact requested business application; IAM management and descriptive/audit methods require their backend IAM scope. [Caller contract](../openspec/specs/auth-service-credentials/spec.md) governs provisioning outside this repository.

All primary successes are HTTP 200 with `code:"SS"`, `message` and `data`. Values/empty arrays/nulls belong to each owning DTO. Ordinary IDs are bounded positive numeric IDs (1–2147483647). User/role versions and evaluation user_version are decimal strings (1–9223372036854775807); audit IDs are decimal strings too. Totals remain numeric (int64 for newer pages); consumers needing exact >2^53 totals must use a lossless JSON decoder. Legacy ListUsers uses its existing paginator. Never convert version strings through JavaScript Number. Timestamps use UTC RFC3339Nano except legacy date filters described below.

`Version` selects the target resource's version, not Me actor's version. It is parsed as a bounded unsigned decimal; header count/presence rules differ per operation. Expected versions go in protobuf payloads rather than forwarding a `version` metadata value for target commands. A required Idempotency-Key is one nonblank printable ASCII parsed header, 1–200 bytes; keep it opaque (internal spaces/commas allowed). An optional key must still validate if present. HTTP may normalize edge OWS before the handler. Only explicitly selected key metadata is forwarded by target command gateways. No client-generated default key, auto-incremented version, conflict refetch or automatic retry is performed. Retained replay, current authority, transaction/audit and no-op decisions belong to the backend. A local empty PATCH performs no target lookup, existence/version check, key reservation or backend audit.

GET/HEAD Me and legacy GET/HEAD ListUsers have no explicit no-store requirement in their current contracts. Other IAM routes retain their specified no-store policies; local/protected failures and CORS are included where LifecycleNoStore matches. Do not infer a blanket cache policy from nearby routes. Reads and management commands normally have no Set-Cookie effect; only designated lifecycle/self-session/password success branches change browser state. Failed/malformed dependency results never partially commit cookies. Origin, when present, must match the configured HTTPS allowlist. Login requires allowed Origin + application/json; cookie Refresh/Logout and CSRF bootstrap require allowed Origin and proof where applicable. Bearer Logout can omit Origin. Preflight returns 204 before authentication; it does not authenticate a session.

Error envelope: `{"code":"BR","errors":{"field":["safe message"]},"data":[]}` or a safe `description` error. Local validation is 400, missing identity 401, restricted/exact-grant failure 403. Valid structured downstream HTTP status takes precedence even when field errors exist (409 conflict, 429 quota, 503 dependency are preserved). Known dictionary/status fallbacks apply otherwise; unknown/raw/malformed success fails safely, usually 500. Cancellation maps 499 and deadline 504. Valid RetryInfo becomes bounded Retry-After (fractional seconds rounded up); no retry is initiated. EN/ID/ZH localization follows existing locale middleware; structured field descriptions are preserved. [Error contract](../openspec/specs/http-error-mapping/spec.md) remains authoritative.

The Fiber HTTP request-line/header read buffer remains **4096 bytes combined**. Semantic decoded cursor limits below are upper bounds, not a guarantee that any encoded value fits alongside credentials/headers. URL-encode a cursor once, preserve its decoded bytes, and reset it when selectors/order/limit change. Do not base64-decode, trim or reinterpret it as an ID. Oversized/malformed transport requests may fail before middleware and have no guaranteed JSON/localized/no-store envelope. No buffer expansion or chunking endpoint was added.

## Query families and mutation input details

| Family | Supported controls and defaults | Differences that consumers must retain |
| --- | --- | --- |
| Legacy users | page/limit omitted → 0 to backend; positive int32 when present; last_id; keyword; role CSV positive numeric legacy codes; created_from/created_to YYYY-MM-DD | Dates are Jakarta local day boundaries with inclusive end day converted to exclusive next-day instant; no modern shared 100/2048 validation implied; search fields/mode backend-owned. |
| Self/admin session lists | page=1, limit=20 (1–100), last_id ≤2048 decoded bytes | Duplicate supported controls rejected; unsupported projection/sort/search/keyword/status/application/date controls rejected; no caller sorting, created_at DESC/id DESC; bodies ignored. |
| Role catalogs/options | page=1, limit=20 (1–100), last_id ≤2048; keyword ≤200 raw ASCII printable/whitespace bytes normalized to single spaces; application_code; statuses ACTIVE/DISABLED CSV sorted/unique | Duplicate supported controls and projection/sort/search/date/code controls rejected; fixed created_at DESC/updated_at DESC/id DESC, FULL_TEXT_TRIGRAM keyword. |
| Application catalogs/options | Same page/limit/cursor/keyword bounds; statuses ACTIVE/DISABLED CSV | No application_code filter; fixed id DESC, FULL_TEXT_TRIGRAM keyword; unsupported controls rejected. |
| Permission catalogs/options | Same page/limit/cursor/keyword bounds; application_code | No statuses filter; fixed id DESC, FULL_TEXT_TRIGRAM keyword; unsupported controls rejected. |
| Target roles/access history | Same page/limit/cursor/keyword bounds; application_code; statuses ACTIVE/REVOKED CSV | Role search logical keyword/FULL_TEXT_TRIGRAM ordered id ASC; access search application_code/name CONTAINS ordered application_id ASC. Definition statuses are separate; no inferred membership. |
| Effective views | Optional once-only application_code; trim Unicode edge whitespace; empty means all; normalized 1–50 ASCII `[a-z][a-z0-9_]*` | No pagination; other controls ignored, even malformed bodies/precondition headers. Complete backend ordering/source contributions retained. |
| Evaluation | Exactly one nonempty application_code and permission_code; backend-compatible trim and exact selectors | App 1–50 ASCII code; permission 1–150 ASCII code with exact app namespace prefix; no wildcard expansion; unused controls ignored. |
| Audit | page=1/limit=20; explicit zero selects defaults; positive page≤int32/limit≤100; last_id≤4096 decoded bytes; actor_user_id, actor_service, action, target_type, target_id, occurred_from, occurred_before | Supported duplicates rejected; projection/sort/search/keyword rejected; exact selectors combine AND; target_id requires type. Instants RFC3339Nano normalized UTC, from inclusive/before exclusive. Fixed occurred_at DESC/id DESC and stable opaque cursor. |

Catalog/application code filters retain exact case/grammar and validation in the linked spec; unknown query keys do not establish authority. Catalog options use the same pagination as their list, not a fetch-all dropdown. Labels are display-only. Role option value is decimal role ID, application option value is application code, permission option value is permission code. No `/statuses/options`, user-dependent filter-options, export/search alias or diagnostic TesRPC endpoint exists.

Profile PATCH selects only non-null name/phone/country_code/address; omitted/null/unknown fields are ignored, selected empty values validate. Name: raw ASCII letters/spaces/apostrophe/hyphen, normalized title initials and collapsed spaces, 3–100 bytes. Phone: 12–20 final ASCII digits; country normalized to `+` calling code 1–3 digits/no leading zero; Indonesian prefix stripping applies only when +62 is explicitly supplied in the same request. Address: 3–200 ASCII printable bytes plus CR/LF, preserved. No local equality comparison: selected same values still dispatch. Admin CreateUser requires these profile fields except address, email/password and status omitted/PENDING; it does not accept ACTIVE creation. Public Register does not collect profile or force the admin-created password restriction.

Credential email validation uses the established ASCII pattern (no plus-address alias), 6–50 bytes after validation trim while forwarding raw input. Register/new password uses 6–50 printable ASCII without spaces; Login/current_password allows legacy spaces/non-ASCII with 6–50 byte bounds. No mandatory confirm_password field is exposed. Backend owns canonical email, password hashes and session authority.

Role create/update text follows backend Unicode validation/normalization, not the older generic ASCII-only proposal. Create selects application/code/name, optional nullable description and optional initial permission codes; mapping replacement requires a permissions object, with codes array (empty clears), reason and no local no-op even empty-on-empty. Permission codes trim/sort/deduplicate with no artificial 20-item cap; role ID commands apply their raw 20-item cap before deduplication (duplicates are rejected). Role information update requires Version with an optional key; empty/all-null selection is 400. Omitted/null description means unchanged; selected empty string requests clearing. Same-value selected updates still dispatch and backend changed=false is preserved. Role status exact ACTIVE/DISABLED and reason go to backend even for same-state. Protected/system eligibility and affected-user counts stay authoritative.

With the aligned producer, active IAM accepts non-system custom roles. For IAM, the producer checks held grants on nonempty creation (also requiring `iam.role.permission.update`), added or restored mappings, enabling a role, and newly active user assignments. REST forwards the request and preserves the producer result without duplicating those delegation checks.

Role grant/revoke and access grant require 1–20 role ID decimal **strings**, reject duplicates/raw over-limit lists and never accept numeric JSON IDs or labels. Access revoke ignores an extra role_ids field and revokes the whole application's active roles. Reasons use each owning feature's normalization/length rules (user/access ASCII + CR/LF 3–500; newer role commands support backend Unicode). Historical response text is not write-normalized. Read stored status/history separately from effective permissions and allowed/reason; none is a durable capability token.

Audit actor ID, if present, is 1–2147483647. String selectors trim Unicode edge whitespace, reject control/invalid UTF-8 and preserve case/internal text; rune bounds actor_service/action/target_type/target_id are 100/100/50/100. Unknown valid action/type values can return empty pages; no live entity lookup or local enum. Audit safe_before/after preserve null versus `{}`, sparse nullable field presence, explicit false/empty arrays where present, precise snapshot version/large role/application IDs, and backend text/order. Do not reconstruct credentials, raw payloads or arbitrary snapshot keys. [Audit spec](../openspec/specs/audit-log-reads/spec.md) details nested presence/precision.

## Per-operation request, authorization and outcome matrix

The grant column lists exact true permissions for unrestricted bearer actors unless it explicitly says public/self/restricted allowed. Every row has a source/spec/TLS scenario reference in the table above. Success column describes data; shared error rules apply independently to each row. Cookie/cache exceptions are explicit.

| ID | Required identity / authority | Input and preconditions | Success / effects |
| --- | --- | --- | --- |
| register | Public | JSON email/password; no key/version | PENDING registration; empty token; no cookies |
| login | Public + allowed Origin/JSON | JSON email/password; no key/version | Access JSON + two secure cookies; restriction retained |
| me | Verified bearer; restricted allowed | No target inputs; one Me total | Safe current identity; permission map; decimal version |
| password | Verified bearer; restricted allowed | JSON current_password/new_password; headers not preconditions | changed/login_required; confirmed login_required deletes cookies |
| refresh | Refresh cookie + bound CSRF/allowed Origin | Cookie-only proof; bearer/body/query credentials ignored | Access JSON + rotated secure cookies; zero Me |
| logout | Explicit bearer OR refresh+CSRF/allowed Origin | Explicit bearer wins with no fallback; body/query ignored | changed; confirmed success deletes both cookies; zero Me |
| csrf | Local refresh-cookie presence + allowed Origin | No credential verification/RPC; body/query ignored | csrf_token + CSRF cookie only; does not extend refresh |
| my-sessions | Unrestricted self | Session pagination; no key/version; body ignored | Safe session page; no cookie effects |
| my-session-revoke | Unrestricted self | Path canonical session UUID; key/version ignored; body ignored | changed; clears cookies only for confirmed current session |
| my-sessions-revoke-all | Unrestricted self | No body/precondition key/version | changed/login_required; confirmed login_required deletes cookies |
| my-profile | Unrestricted self | Partial JSON profile; Version/key ignored; no optimistic precondition | No selected fields: changed=false only; otherwise profile/version |
| users | Exact `iam.user.read` at REST and gRPC | Legacy user query; key/version ignored | Safe legacy list; existing cache behavior, no no-store promise |
| user | iam.user.read | Path user_id; body/query/key/version ignored | Safe target detail; version string; numeric IDs; no credentials |
| user-create | iam.user.create | Required email/password/name/phone/country_code; optional address/PENDING status; key required, Version ignored | Safe PENDING user; backend must_change_password; no session/credential echo |
| user-profile | iam.user.update | Path target; partial JSON profile; Version required; key optional (validate if present) | No selected fields: changed=false only; selected: safe user/changed |
| user-status | iam.user.status.update | Path target; JSON exact status + reason; Version/key required | user_id/status/version/changed; backend transition/replay authority |
| user-sessions | iam.session.read | Path user_id; session pagination; body/key/version ignored | Safe session page; no implicit user-read grant |
| user-session-revoke | iam.session.revoke | Path user_id/session UUID; key required; Version/body ignored | changed; no local cookie cleanup even target=self |
| user-sessions-revoke-all | iam.session.revoke | Path user_id; Version/key required; body ignored | changed/version; no local cookie cleanup even target=self |
| user-roles | iam.user.read | Path target; relationship query; body/key/version ignored | Stored assignment history + target version, not effective policy |
| user-roles-grant | iam.user.role.grant | Path target; JSON role_ids/reason; Version/key required | user_id/version/changed_role_ids/changed; additive command |
| user-roles-revoke | iam.user.role.revoke | Path target; JSON role_ids/reason; Version/key required | user_id/version/changed_role_ids/changed; selected-role command |
| user-applications | iam.user.read | Path target; relationship query; body/key/version ignored | Stored access history + target version |
| user-application-grant | iam.user.application.grant AND iam.user.role.grant | Path target/application_code; JSON role_ids/reason; Version/key required | Atomic access + selected roles; user_id/application_id/access_status/version/changed |
| user-application-revoke | iam.user.application.revoke AND iam.user.role.revoke | Path target/application_code; JSON reason; role_ids ignored; Version/key required | Whole application + all active application roles revoked; nullable access_status |
| roles | iam.role.read | Catalog query; optional application_code/statuses; body/key/version ignored | Role page with numeric IDs and string version |
| role-options | iam.role.read | Same query/RPC/page as roles | items value=decimal role ID; display label/code/legacy role_code; no GetRole fanout |
| role | iam.role.read | Path role_id; body/query/key/version ignored | role + permissions, empty array preserved |
| role-create | iam.role.create | JSON application_code/code/name; optional description/permission_codes; key required; Version ignored | Safe role + permissions; backend idempotent replay; no extra lookup |
| role-update | iam.role.update | Path role; partial JSON name/description; Version required; key optional (validate if present) | Empty selection is 400; selected safe role/changed |
| role-status | iam.role.update | Path role; JSON status ACTIVE/DISABLED + reason; Version/key required | role_id/status/version/changed; protected system roles remain backend-owned |
| role-permissions | iam.role.permission.update | Path role; JSON permissions.codes + reason; Version/key required | Final replacement role/permissions/changed; empty codes clears mapping |
| applications | iam.permission.read | Catalog query; statuses; body/key/version ignored | Application page; ACTIVE/DISABLED definitions retained |
| application-options | iam.permission.read | Same query/RPC/page as applications | value=application code; display label; no detail fetch |
| permissions | iam.permission.read | Catalog query; optional application_code, no statuses; body/key/version ignored | Permission page, exact application/code fields |
| permission-options | iam.permission.read | Same query/RPC/page as permissions | value=permission code; display label; no role grants implied |
| my-effective | Unrestricted self, no admin grant | Optional application_code only; body/other queries/key/version ignored | Complete sorted descriptive permission/source-role view; no decision/cache |
| user-effective | iam.user.read (also target=self) | Path target + optional application_code; body/other queries/key/version ignored | Descriptive target status/version/permissions; inactive users can be described |
| access-evaluation | Unrestricted self, no admin grant | Exactly one required application_code and permission_code query; body/unused/key/version ignored | allowed/reason/user_id/sid/user_version/evaluated_at; valid false is HTTP 200 |
| audit | iam.audit.read | Audit pagination + exact actor/action/target/time filters; body/key/version ignored | Safe audit page; decimal-string audit IDs, sparse before/after; read-only |

## Evaluation decisions

| allowed | reason | Consumer meaning |
| --- | --- | --- |
| true | ALLOWED | Exact selected action currently allowed. |
| false | PERMISSION_MISSING | No eligible contribution for the exact action. |
| false | APPLICATION_INACTIVE | Selected application is inactive. |
| false | APPLICATION_ACCESS_REQUIRED | Required application access is absent/revoked. |

All valid pairs return HTTP 200. Inconsistent/unknown pairs fail safely; REST does not infer the answer from Me or descriptive effective views. `sid` is informational, not a credential. `user_version` is an entity version, not a full policy revision: role/application changes can change allowed without changing it. Every call evaluates afresh.

## Inert examples for every operation

Each pair below is one independent HTTP request and a full illustrative HTTP 200 JSON response, not a lifecycle guarantee. IDs/versions/counts are examples, not provisioned state; empty read pages do not prove absence in a real system. `<...>` values are placeholders and must be supplied by the consumer; these blocks are never executed. Common headers: `Accept-Language: en`; JSON bodies use `Content-Type: application/json`. Add `Origin: https://app.example.test` only when it is actually configured; login/cookie lifecycle requires it. Bearer samples require `Authorization: Bearer <access-token>` except public register/login/CSRF/refresh. Refresh/CSRF/cookie Logout use `Cookie: __Secure-refresh=<opaque-proof>; __Secure-csrf=<bound-proof>` and `X-CSRF-Token: <bound-proof>` where required; Logout's sample uses bearer mode. Success data never includes refresh tokens.

Version/key lines appear only when selected; optional keys can be omitted. A response's version can stay the same for backend no-op/replay; do not derive it arithmetically from these examples. Browser cookies are described above and are not JSON fields.

### register

```http
POST /api/v1/users/create
Content-Type: application/json

{"email":"person@example.test","password":"<password>"}
```

```json
{"code":"SS","message":"Register Successfully","data":{"token":"","registration_id":23,"registration_status":"PENDING"}}
```

### login

```http
POST /api/v1/users/login
Content-Type: application/json

{"email":"person@example.test","password":"<password>"}
```

```json
{"code":"SS","message":"Login Successfully","data":{"token":"<access-token>","token_type":"Bearer","session_id":"00000000-0000-4000-8000-000000000017","access_expires_at":"2030-01-01T00:15:00Z","session_expires_at":"2030-01-02T00:00:00Z","must_change_password":false}}
```

### me

```http
GET /api/v1/me
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Profile retrieved successfully.","data":{"id":23,"email":"person@example.test","fullname":"Person User","address":"Jakarta","phone":"812345678901","country_code":"+62","created_at":"2026-10-20T08:09:10.123456789Z","status":"ACTIVE","version":"9007199254740993","must_change_password":false,"role_codes":[],"role_names":[],"roles":[],"application_access":[],"permissions":{}}}
```

### password

```http
POST /api/v1/me/password
Authorization: Bearer <access-token>
Content-Type: application/json

{"current_password":"<current-password>","new_password":"<new-password>"}
```

```json
{"code":"SS","message":"Password changed successfully.","data":{"changed":true,"login_required":true}}
```

### refresh

```http
POST /api/v1/auth/refresh

```

```json
{"code":"SS","message":"Session refreshed successfully.","data":{"token":"<access-token>","token_type":"Bearer","session_id":"00000000-0000-4000-8000-000000000017","access_expires_at":"2030-01-01T00:15:00Z","session_expires_at":"2030-01-02T00:00:00Z","must_change_password":false}}
```

### logout

```http
POST /api/v1/auth/logout
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Logout successfully.","data":{"changed":false}}
```

### csrf

```http
GET /api/v1/auth/csrf

```

```json
{"code":"SS","message":"CSRF token issued successfully.","data":{"csrf_token":"<bound-csrf-proof>"}}
```

### my-sessions

```http
GET /api/v1/me/sessions?page=1&limit=20
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Sessions retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### my-session-revoke

```http
DELETE /api/v1/me/sessions/00000000-0000-4000-8000-000000000017
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Session revoked successfully.","data":{"changed":false}}
```

### my-sessions-revoke-all

```http
POST /api/v1/me/sessions/revoke-all
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"All sessions revoked successfully.","data":{"changed":true,"login_required":true}}
```

### my-profile

```http
PATCH /api/v1/me/profile
Authorization: Bearer <access-token>
Content-Type: application/json

{"name":"Person User"}
```

```json
{"code":"SS","message":"Profile updated successfully.","data":{"changed":true,"version":"9007199254740994","profile":{"id":7,"user_id":23,"name":"Person User","address":"Jakarta","phone":"812345678901","country_code":"+62"}}}
```

### users

```http
GET /api/v1/users?page=1&limit=20&role=2&created_from=2026-10-01&created_to=2026-10-31
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Users retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### user

```http
GET /api/v1/users/23
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"User retrieved successfully.","data":{"id":23,"email":"person@example.test","name":"Person User","address":"Jakarta","phone":"812345678901","country_code":"+62","status":"ACTIVE","version":"9007199254740993","created_at":"2026-10-20T08:09:10.123456789Z","must_change_password":false,"roles":[],"application_access":[]}}
```

### user-create

```http
POST /api/v1/users
Authorization: Bearer <access-token>
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"email":"person@example.test","password":"<password>","name":"Person User","phone":"812345678901","country_code":"62"}
```

```json
{"code":"SS","message":"User created successfully.","data":{"user":{"id":23,"email":"person@example.test","name":"Person User","address":"Jakarta","phone":"812345678901","country_code":"+62","status":"PENDING","version":"9007199254740993","created_at":"2026-10-20T08:09:10.123456789Z","must_change_password":true,"roles":[],"application_access":[]}}}
```

### user-profile

```http
PATCH /api/v1/users/23/profile
Authorization: Bearer <access-token>
Version: 9007199254740993
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"name":"Person User"}
```

```json
{"code":"SS","message":"User profile updated successfully.","data":{"changed":false,"user":{"id":23,"email":"person@example.test","name":"Person User","address":"Jakarta","phone":"812345678901","country_code":"+62","status":"ACTIVE","version":"9007199254740993","created_at":"2026-10-20T08:09:10.123456789Z","must_change_password":false,"roles":[],"application_access":[]}}}
```

### user-status

```http
PATCH /api/v1/users/23/status
Authorization: Bearer <access-token>
Version: 9007199254740993
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"status":"ACTIVE","reason":"Approved registration"}
```

```json
{"code":"SS","message":"User status updated successfully.","data":{"user_id":23,"status":"ACTIVE","version":"9007199254740994","changed":true}}
```

### user-sessions

```http
GET /api/v1/users/23/sessions?page=1&limit=20
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"User sessions retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### user-session-revoke

```http
DELETE /api/v1/users/23/sessions/00000000-0000-4000-8000-000000000017
Authorization: Bearer <access-token>
Idempotency-Key: <one-command-key>
```

```json
{"code":"SS","message":"User session revoked successfully.","data":{"changed":false}}
```

### user-sessions-revoke-all

```http
POST /api/v1/users/23/sessions/revoke-all
Authorization: Bearer <access-token>
Version: 9007199254740993
Idempotency-Key: <one-command-key>
```

```json
{"code":"SS","message":"All user sessions revoked successfully.","data":{"changed":true,"version":"9007199254740994"}}
```

### user-roles

```http
GET /api/v1/users/23/roles?application_code=clm&statuses=ACTIVE,REVOKED
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"User roles retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":"","user_id":23,"version":"9007199254740993"}}
```

### user-roles-grant

```http
POST /api/v1/users/23/roles/grant
Authorization: Bearer <access-token>
Version: 9007199254740993
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"role_ids":["10"],"reason":"Approved assignment"}
```

```json
{"code":"SS","message":"User roles granted successfully.","data":{"user_id":23,"version":"9007199254740994","changed_role_ids":[10],"changed":true}}
```

### user-roles-revoke

```http
POST /api/v1/users/23/roles/revoke
Authorization: Bearer <access-token>
Version: 9007199254740993
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"role_ids":["10"],"reason":"Remove assignment"}
```

```json
{"code":"SS","message":"User roles revoked successfully.","data":{"user_id":23,"version":"9007199254740994","changed_role_ids":[10],"changed":true}}
```

### user-applications

```http
GET /api/v1/users/23/applications?application_code=clm&statuses=ACTIVE,REVOKED
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"User application access retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":"","user_id":23,"version":"9007199254740993"}}
```

### user-application-grant

```http
POST /api/v1/users/23/applications/clm/grant
Authorization: Bearer <access-token>
Version: 9007199254740993
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"role_ids":["10"],"reason":"Approved access"}
```

```json
{"code":"SS","message":"Application access granted successfully.","data":{"user_id":23,"application_id":5,"access_status":"ACTIVE","version":"9007199254740994","changed_role_ids":[10],"changed":true}}
```

### user-application-revoke

```http
POST /api/v1/users/23/applications/clm/revoke
Authorization: Bearer <access-token>
Version: 9007199254740993
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"reason":"Remove access"}
```

```json
{"code":"SS","message":"Application access revoked successfully.","data":{"user_id":23,"application_id":5,"access_status":null,"version":"9007199254740994","changed_role_ids":[],"changed":false}}
```

### roles

```http
GET /api/v1/roles?application_code=clm&statuses=ACTIVE
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Roles retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### role-options

```http
GET /api/v1/roles/options?application_code=clm&statuses=ACTIVE
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Role options retrieved successfully.","data":{"items":[{"value":"10","label":"clm.reviewer - Reviewer","code":"clm.reviewer","role_code":"3"}],"total":1,"page":1,"limit":20,"total_pages":1,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### role

```http
GET /api/v1/roles/10
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Role retrieved successfully.","data":{"role":{"id":10,"code":"clm.reviewer","name":"Reviewer","description":null,"application_id":5,"application_code":"clm","status":"ACTIVE","is_system":false,"version":"1","role_code":3,"created_at":"2026-10-20T08:09:10.123456789Z","updated_at":null,"affected_user_count":0},"permissions":[]}}
```

### role-create

```http
POST /api/v1/roles
Authorization: Bearer <access-token>
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"application_code":"clm","code":"clm.reviewer","name":"Reviewer","permission_codes":[]}
```

```json
{"code":"SS","message":"Role created successfully.","data":{"role":{"id":10,"code":"clm.reviewer","name":"Reviewer","description":null,"application_id":5,"application_code":"clm","status":"ACTIVE","is_system":false,"version":"1","role_code":3,"created_at":"2026-10-20T08:09:10.123456789Z","updated_at":null,"affected_user_count":0},"permissions":[]}}
```

### role-update

```http
PATCH /api/v1/roles/10
Authorization: Bearer <access-token>
Version: 1
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"description":""}
```

```json
{"code":"SS","message":"Role updated successfully.","data":{"role":{"id":10,"code":"clm.reviewer","name":"Reviewer","description":null,"application_id":5,"application_code":"clm","status":"ACTIVE","is_system":false,"version":"1","role_code":3,"created_at":"2026-10-20T08:09:10.123456789Z","updated_at":null,"affected_user_count":0},"changed":false}}
```

### role-status

```http
PATCH /api/v1/roles/10/status
Authorization: Bearer <access-token>
Version: 1
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"status":"DISABLED","reason":"Disable reviewer"}
```

```json
{"code":"SS","message":"Role status changed successfully.","data":{"role_id":10,"status":"DISABLED","version":"2","changed":true}}
```

### role-permissions

```http
PUT /api/v1/roles/10/permissions
Authorization: Bearer <access-token>
Version: 1
Idempotency-Key: <one-command-key>
Content-Type: application/json

{"permissions":{"codes":[]},"reason":"Clear mapping"}
```

```json
{"code":"SS","message":"Role permissions replaced successfully.","data":{"role":{"id":10,"code":"clm.reviewer","name":"Reviewer","description":null,"application_id":5,"application_code":"clm","status":"ACTIVE","is_system":false,"version":"1","role_code":3,"created_at":"2026-10-20T08:09:10.123456789Z","updated_at":null,"affected_user_count":0},"permissions":[],"changed":false}}
```

### applications

```http
GET /api/v1/applications?statuses=ACTIVE
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Applications retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### application-options

```http
GET /api/v1/applications/options?statuses=ACTIVE
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Application options retrieved successfully.","data":{"items":[{"value":"clm","label":"clm - CLM"}],"total":1,"page":1,"limit":20,"total_pages":1,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### permissions

```http
GET /api/v1/permissions?application_code=clm
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Permissions retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### permission-options

```http
GET /api/v1/permissions/options?application_code=clm
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Permission options retrieved successfully.","data":{"items":[{"value":"clm.document.read","label":"clm.document.read - Read documents"}],"total":1,"page":1,"limit":20,"total_pages":1,"has_next":false,"has_prev":false,"next_cursor":""}}
```

### my-effective

```http
GET /api/v1/me/effective-permissions?application_code=clm
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Effective permissions retrieved successfully.","data":{"user_id":23,"user_status":"ACTIVE","version":"9007199254740993","permissions":[]}}
```

### user-effective

```http
GET /api/v1/users/23/effective-permissions?application_code=clm
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Effective permissions retrieved successfully.","data":{"user_id":23,"user_status":"SUSPENDED","version":"9007199254740993","permissions":[]}}
```

### access-evaluation

```http
GET /api/v1/me/access-evaluation?application_code=clm&permission_code=clm.document.read
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Access evaluated successfully.","data":{"allowed":false,"reason":"PERMISSION_MISSING","user_id":23,"sid":"00000000-0000-4000-8000-000000000017","user_version":"9007199254740993","evaluated_at":"2026-11-10T08:09:10.123456789Z"}}
```

### audit

```http
GET /api/v1/audit-logs?actor_user_id=23&action=USER_STATUS_CHANGED&target_type=USER&target_id=23&occurred_from=2026-11-10T00%3A00%3A00Z&occurred_before=2026-11-11T00%3A00%3A00Z
Authorization: Bearer <access-token>
```

```json
{"code":"SS","message":"Audit logs retrieved successfully.","data":{"items":[],"total":0,"page":1,"limit":20,"total_pages":0,"has_next":false,"has_prev":false,"next_cursor":""}}
```
