# Design

## Context

See [proposal.md](proposal.md) for motivation and scope. Observable requirements live in [role-creation](specs/role-creation/spec.md) and the [role-catalog delta](specs/role-catalog/spec.md). This design is required because the command crosses authorization, Unicode validation, shared SDK construction, optional field presence, backend idempotency and response mapping.

Discovery on 2026-11-08 used current source rather than assuming that catalog input rules also apply to commands:

| Source | Evidence |
| --- | --- |
| `go.mod`; pinned `api-contracts@v0.0.0-20261023084653-d32fd5c1bab4/proto/role/v1/role.{payload,service}.proto` | CreateRole already exists. Payload is application_code/code/name/optional description/repeated permission_codes. Exact grant is iam.role.create; key is required metadata. There is no reason, expected version, status or caller-assigned numeric role_code field. |
| `../grpc-auth/internal/handler/role_management.go` | Checks principal/key, normalizes/validates input, invokes CreateRole, returns role plus permissions and binds returned role/application code to input. |
| `../grpc-auth/internal/repositories/domain/{role_inputs,user_management}.go` and domain role input scenarios | Surrounding whitespace is trimmed; codes remain lowercase-pattern validated without case folding; name 1–50 and description 0–100 valid UTF-8 runes, no NUL. Permission codes are trimmed/sorted/deduplicated, same-application and at most 150 ASCII characters, with no count cap. Backend userText permits Unicode and internal non-NUL characters. |
| `../grpc-auth/internal/features/role/{create,transaction}.go`; `internal/features/common/idempotency.go` | Application must exist, be ACTIVE and permit custom roles; permission registration and atomic persistence are backend-owned. Current actor/method/IAM authority is checked before replay. Key scope is actor/full-method/canonical role-code; canonical sets and description presence affect fingerprint. Retained response is returned without querying mutable role state. |
| `../grpc-auth/internal/repositories/{domain/role_result,writer/role_management}.go` | Creation inserts ACTIVE/nonsystem/version 1; the database assigns IDs/numeric role_code/timestamps. Safe result retains nullable metadata/count and same-application distinct permissions, ordered by code by the backend outcome. |
| `internal/features/roles/{domain/role.go,gateway/authservice/{gateway,role}.go,handler/roles_handler.go,usecase/reads.go}` | Existing Actor, Role, Permission, Detail and Role.Clone cover the new safe response. `safeRole` validates numeric metadata and timestamps. Catalog readContext removes mutation metadata and cannot be used unchanged for a keyed command. |
| `internal/features/users/{domain/user_creation*,handler/user_creation_handler.go,usecase/create_user.go,gateway/authservice/create_user.go}` | A nearby independent POST command already uses object JSON, required key, use-case authorization before semantic validation, copied metadata and HTTP 200. |
| `internal/client/authservice/{role_client,self_session_client,permission_client}.go`; root test catalog/creation scenarios | Read-only role seam and stable constructor signatures coexist with newer permission/application-access seams on one connection. Tests use scenario runners, fake SDKs and verified TLS bufconn. |

Sibling inspection is read-only contract discovery; it does not authorize edits, deployments, migrations or live database verification. Graphify currently records commit `c17cc07` and routes to role/client/composition hubs; permission-catalog working-tree additions are newer and were verified in source. Existing uncommitted permission-catalog implementation/spec/archive files must remain byte-for-byte unchanged by this planning workflow.

One actual spec conflict was found: the last requirement of main role-catalog prohibits custom role mutations across its route inventory. Requested POST creation needs a narrow MODIFIED delta that scopes the prohibition to **catalog reads**. All original scenarios stay, and a new scenario verifies read/create grant independence. No other catalog requirement changes.

## Goals / Non-Goals

**Goals:**

- Add one traceable roles-owned creation flow, preserving the current list/get/options constructors and contracts.
- Match actual backend normalization, including Unicode rune bounds and duplicate-as-set semantics, while retaining the existing printable-ASCII HTTP key policy.
- Keep backend atomicity, eligibility, numeric allocation and retained replay authoritative; REST owns only HTTP adaptation, safe validation/mapping and request lifecycle.
- Make command and read paths coexist without treating a shared URL prefix as shared permission.

**Non-Goals:**

- No generalized role-mutation framework, catalog executor, constructor redesign, local replay store or SDK upgrade.
- No frontend implementation, application/permission definition creation, role updates/status/replacement, user assignment, access grant or deployment work.
- No tightening of historical read text or permission validation through a new command mapper.

## Decisions

### 1. Extend the existing roles feature with a separate creation adapter

Add `domain/role_creation.go`, `domain/role_creation_validation.go`, `usecase/create_role.go`, `handler/role_creation_handler.go` and `gateway/authservice/create_role.go` under `internal/features/roles`. Reuse Actor and Detail instead of duplicate actor/response DTOs. Body fields requiring presence use pointers; description pointer ownership and permission slices are copied during normalization. Domain DTOs/contracts stay free of Fiber, protobuf and concrete clients; handler remains directly in `handler/`.

Create a small consumer-owned CreateRole gateway interface, a use case with constructor guards and one gateway call, and a separate creation-handler constructor/register method. Keep existing catalog `New(list,get,writer)` unchanged. In `internal/app/roles_routes.go`, assemble creation using the existing client and register POST collection through the authenticated version group, independently of the GET catalog handlers. No admin group or second Me is introduced. This follows existing user-creation adapters; adding creation to read interfaces would enlarge unrelated consumers and mocks.

### 2. Keep transport parsing and semantic normalization distinct

Handler obtains the existing principal, collects all Idempotency-Key values without comma splitting, validates the required technical header using the established key rules, checks object JSON and known-field types, and forwards request context. No new Content-Type/Origin/CSRF requirement is introduced. Null/scalar/array/empty roots fail safe 400. Required string pointers distinguish missing/null from actual values. Description omitted/null becomes nil; explicit empty remains a nonnil empty pointer. `permission_codes` omitted/null/[] becomes an empty semantic set. Unknown fields remain ignored as in nearby user creation; query never supplies creation values.

Use case checks context/identity and exact create grant/restriction before semantic validation. Technical key/JSON syntax failures can occur first in the handler, matching existing command behavior. Normalize copies with strings.TrimSpace, then validate application/role patterns, prefixes and lengths. For name/description use utf8 validity, NUL rejection and utf8.RuneCountInString after trimming, preserving internal text and allowing backend-compatible Unicode. Reject invalid raw UTF-8 JSON before decoding rather than silently replacing invalid byte sequences; direct domain inputs must also reject invalid UTF-8. JSON escape decoding follows the established decoder behavior.

Permission codes are cloned, individually trimmed, validated for syntax/length/application prefix, sorted and deduplicated. Empty is valid. Do not copy the selected-user-role command's 20-item bound or catalog pagination bound: the backend has no corresponding permission-count cap. Existing body/message limits still apply. Accumulate independent business-field errors using feature-appropriate entries in `pkg/dictionary/validation_errors.{go,yaml}`, reusing applicable technical-header errors; add only necessary infrastructure guards in the established local dictionary. Do not register new global role/application mappings just to change shared error responses.

Alternative rejected: reusing catalog ParseListQuery or profile ASCII validators. Catalog application filters deliberately reject surrounding spaces and query keywords use byte limits; these differ from CreateRole's trimmed content and Unicode-rune rules. Exact code patterns remain ASCII; Unicode support does not imply automatic case folding or Unicode code identities.

### 3. Preserve opaque key and optional description intent on the wire

Creation requires one printable-ASCII, nonblank 1–200-byte key as exposed after HTTP parsing, preserved exactly including commas and internal spaces. HTTP clients/parsers can normalize outer optional whitespace before the handler; application code does not trim/collapse the parsed value or reconstruct raw wire whitespace. Limits apply to the parsed value. Backend accepts a broader valid-UTF-8 key contract; the HTTP boundary intentionally follows the already-established REST command header subset. Keep Version unused even when malformed/repeated, ignore body/query keys and do not generate replacements.

Gateway maps only the five CreateRole protobuf fields. Copy outgoing metadata, delete inherited version/key and set exactly the selected idempotency-key. Copy description and permission codes into the request. Save normalized expected role/application codes and selected permission set independently before handing the payload to a dependency; mutation of that payload cannot change response-validation expectations. Catalog readContext deletes the selected key, so creation needs its own focused metadata handling.

Description omitted/null and selected empty may persist as the same SQL null, but selected presence is part of the backend fingerprint. Therefore keep an empty pointer on the protobuf request; never canonicalize it to nil. Permission reorder/duplicates and empty list representations normalize to one set. Backend current authority is checked again before replay. REST does not implement hash/TTL/locks, recognize replay through a cache or auto-retry a failed/uncertain command. A caller retry runs fresh Me and one CreateRole; retained response stays the original creation snapshot even after later role changes.

### 4. Add one small SDK creation seam while preserving all constructors

Extend `internal/client/authservice/role_client.go` with RoleCreationService containing only CreateRole, a guarded wrapper and an additive NewWithRoleCreationService constructor. Add its field to Client; initialize the generated RoleService client on the existing connection among defaults in NewWithSelfSessionService. Keep RoleCatalogService read-only and preserve every existing signature/guard/default, including the latest PermissionCatalogService and application-access injections. The additive constructor extends the current complete constructor chain rather than skipping newer seams.

Wrapper derives the bounded context through the existing transport and defers cancellation; nil context/request/response and dependency error identity follow current wrapper patterns. No new network connection, env credential or dependency is needed. Constructor tests must prove old constructor defaults and retention of injected catalog/access/assignment services. Avoid a constructor refactor during a one-command feature addition.

### 5. Reuse safe views with command-specific response checks

Return the existing Detail shape through the shared writer as HTTP 200/SS/`Role created successfully.`, consistent with current command endpoints. Choosing 201/Location or adding changed/replay flags would introduce conventions the current adapters/backend do not provide.

Reuse `safeRole` for shared numeric/timestamp/null handling and Role.Clone for ownership. Apply creation-only checks for matching normalized role/application code and ACTIVE/nonsystem/version 1. Backend creation and retained replay both return the original initial snapshot; REST validates rather than invents those values. Preserve backend name/description/count/timestamps/order and do not compare returned role ID to actor ID or numeric role_code.

Map the five-field permissions with same-application IDs/codes, distinct IDs/codes and exact set equality against the independently saved normalized requested codes. Empty permissions become []. Missing/extra/duplicate/cross-application mappings or malformed metadata fail the entire result as safe 500; this cannot undo a possibly committed backend command. No GetRole/ListRoles/catalog lookup, partial-row omission or repair occurs. A small private shared mapping function is acceptable only if it preserves the current read validation; command-only state/set checks must not tighten reads or alter read DTOs.

### 6. Preserve early no-store and explicitly reconcile route inventory

LifecycleNoStore already recognizes `/api/v1/roles`, including methods and preflight, so no browser-policy edit is expected unless source verification exposes a concrete gap. Add regression coverage for POST success/replay/failures and allowed preflight, plus standalone handler no-store. Existing supplied-Origin validation remains; no cookies authenticate or change and no tokens return. Shared safe errors/locale/Retry-After/499/504 stay centralized and untouched.

Extend the existing catalog route-inventory tests to check **only** the separately authorized POST collection addition alongside their current GET/HEAD inventory. Preserve options-before-detail, all three GETs and HEAD, their independent read grant, ignored read mutation headers, zero side effects and existing no-store. Unsupported methods and aliases remain absent. The MODIFIED role-catalog requirement makes this coexistence explicit without changing its remaining 11 requirements.

### 7. Verify contracts locally and over the generated SDK

Extend root `test/features/roles/{domain,usecase,gateway/authservice,handler}` runners/scenarios, client tests, app inventory and shared fixtures. HTTP integration stays under `test/integration/roles`; add creation cases without weakening existing reads. Extend existing RoleServer registration under `test/integration/authservice` with CreateRole rather than registering RoleService twice.

Cover Unicode-rune boundaries versus byte length, invalid raw/direct UTF-8/NUL, code prefix/segment bounds, optional description presence, canonical permission duplicates/empty/>20 sets, key bounds/source and ignored backend-owned fields. Verify exact permission before business validation, one Me/one CreateRole, header metadata copies, constructor defaults/injections, exact response shape/nulls/initial snapshot, set binding, malformed success and input/result isolation. Exercise creation/replay/conflict/current denial/duplicate/system/inactive/unregistered-permission outcomes and safe encoded EN/ID/ZH fields/unknown Reasons/Retry-After plus 499/504.

Verified TLS bufconn checks exact RoleService method/payload, one shared connection/credential, bounded context/cancellation and no retry. A controlled barrier mixes creation/replay/conflict with role/application/permission catalogs, assignments/access and public auth. Use the affected-package race detector, then full tests/build/vet and strict OpenSpec validation. These tests prove REST and wire behavior, not live backend transaction/replay/audit persistence or deployment readiness.

## Risks / Trade-offs

- [Creation normalization differs from catalog and profile inputs] → Keep a roles-owned command validator, document trimmed Unicode semantics and test rune/byte/presence cases explicitly.
- [Empty description changes replay intent despite null storage] → Preserve pointer presence through normalized input and protobuf; never replace backend fingerprints or hide conflicts.
- [No independent permission-count cap] → Respect backend semantics and existing transport size limits; test more than 20 selected codes and avoid silent truncation.
- [Backend failure or malformed success may follow a committed write] → Return safe failure without retry/refetch/compensation; document caller-managed retry using the original intent/key.
- [Original replay can differ from current mutable role] → Validate the original snapshot and do not run GetRole or refresh counters/version locally.
- [Catalog route inventory assumes reads only] → Carry one explicit MODIFIED delta and targeted regression tests for independent read/create authorization.
- [Existing constructor chain is long] → Add only the required seam and preserve all signatures/injections, including uncommitted permission-catalog work.

## Migration Plan

This workflow creates planning artifacts only. Later implementation is additive in rest-orc, with no dependency/env/database migration. Before a separately authorized rollout, the configured service must already have Me and exact `/role.v1.RoleService/CreateRole` permission in IAM, the actor must retain iam.role.create, and eligible business application/registered permissions must already exist. No provisioning is performed by REST or these tasks.

Rollback removes the additive POST route and creation wiring while retaining catalog reads; it does not delete backend roles or undo committed permission mappings/audit/outbox. Any cleanup of previously created definitions is a separate authorized backend operation. Main specs are updated through the later sync/archive workflow; they are not edited during proposal or implementation.
