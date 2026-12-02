# Tasks

## 1. Roles domain and usecase

- [x] 1.1 Add domain-owned permission-set/body/command/result types and a small replacement gateway contract, preserving explicit set presence and independently owned normalized codes; document presence on the types and verify domain scenarios for absent/null intent, present `{}`/null codes/[] clear, full-set intent, wrong types/null elements, ignored fields, sorted trimmed deduplication and more than 20 codes.
- [x] 1.2 Add replacement validation using existing numeric role ID, required key/version and compatible Unicode reason primitives without changing earlier exports; add only missing safe local validation dictionary entries and verify boundary/error-accumulation EN/ID/ZH scenarios for `permissions`, `permissions.codes`, reason, 150-byte grammar, 3–500 runes, large int64 versions and opaque/repeated headers without input echo or caller mutation.
- [x] 1.3 Implement the replacement usecase with constructor/context/actor guards, exact iam.role.permission.update before semantic validation and one gateway call; document the backend-owned eligibility/effect boundary and verify unrestricted non-admin success without read/update/create/selected grants, restriction/missing/false/wildcard denial, error identity, original target and independent input/result ownership in roles usecase scenarios.

## 2. Reusable authservice RoleService client

- [x] 2.1 Add the one-method RolePermissionReplacementService seam, Client.ReplaceRolePermissions wrapper and narrow registered infrastructure guards; verify client scenarios for nil context/request/response, one call, unchanged protobuf presence/values, dependency error identity and cleanup using the established runner/mocks.
- [x] 2.2 Add NewWithRolePermissionReplacementService composed on NewWithRoleStatusService and install the default generated client on the existing connection; document additive injection behavior and verify all earlier constructor signatures/injections/default services and guard precedence remain compatible, with no second dial or expanded old interface.
- [x] 2.3 Verify the new client preserves original request context, safe metadata, earlier parent/client deadline and cancellation without retries or wire dispatch for ended contexts; add focused deterministic client scenarios alongside existing role status/update tests and ensure constructor/default-client regressions pass.

## 3. Roles authservice gateway

- [x] 3.1 Add replace_role_permissions.go with direct-consumer validation, captured original target/canonical set, separately owned present PermissionSet/codes/version payload and copied metadata stripping inherited version/key before installing one required selected key; verify gateway request/call-count scenarios for clear, canonical nonempty sets, precise versions and opaque comma/internal-space keys.
- [x] 3.2 Map the original role/permissions/changed result using safeRole and safe same-application permission validation, exact original selected-set equality and unique IDs/codes; verify changed false, [] empty sets, nullable/historical/DISABLED metadata, preserved order/counts, versions above 2^53 and whole-result rejection of nil/wrong-target/malformed/cross-app/duplicate/missing/extra results without creation-only checks.
- [x] 3.3 Document the possibly committed failure/no-refetch boundary and verify gateway dependency-error identity, one-command behavior and mutation isolation of original set/target/version/reason, outbound payload/metadata, parent input and mapped results under dependency/caller mutation and deterministic concurrent scenarios.

## 4. HTTP endpoint composition and browser policy

- [x] 4.1 Add the handler directly under roles/handler with path-only target, copied PeekAll key values before Version, strict root/known-type JSON handling, semantic delegation and exact HTTP 200/SS role-permissions-changed envelope; verify standalone handler scenarios for syntax/presence/clear, header duplication/bounds, forged fields, safe failures, no-store and no cookies/tokens.
- [x] 4.2 Wire only PUT /roles/:role_id/permissions through the existing role composition and shared test app with one authentication middleware; update affected app route inventories and README endpoint/body/clear/response plus exact grant/header matrix, then verify HTTP integration for independent read/create/update/status/replacement grants and preconditions, options-before-detail, legacy envelopes and absent aliases.
- [x] 4.3 Extend LifecycleNoStore only for the exact nested target/permissions path and document cache/CORS/bearer behavior in README; verify production and standalone success/no-op/replay plus early Origin/auth/path/header/body/dependency errors, configured prefix/case/trailing slash, zero-RPC allowed PUT preflight, cookie-only denial and unchanged unrelated-descendant/ListUsers cache policy.

## 5. Controlled HTTP and generated-SDK integration

- [x] 5.1 Extend the existing single RoleService registration and replacement fixtures in the verified TLS bufconn harness; verify exact generated ReplaceRolePermissions full method/four-field payload, nonnil empty PermissionSet and expected version, one configured service credential/original bearer, locale/request ID, selected key, stripped inherited mutation metadata, one Me and one command on one shared dial.
- [x] 5.2 Add controlled HTTP/TLS scenarios for effective replacement/clear, current same-set/empty-on-empty no-op, stale-before-no-op, protected roles, disabled business applications, unknown/cross-app set rejection, retained original replay after later changes, changed-intent conflict, independent target scope, current denial and busy/uncertain outcomes; verify shared registered/fallback/structured/Retry-After/499/504 errors and malformed-result 500 without retry/refetch/partial success or assignment/access/session side effects.
- [x] 5.3 Add deterministic mixed replacement/clear/no-op/replay/conflict concurrency alongside role catalog/creation/information/status, permission/application reads and existing user/assignment/access/public flows; verify no cross-request set/presence/reason/version/key/authority/metadata/locale/result/error/cookie leakage, correct Me/business call counts and one connection, and document the focused integration/race commands and backend-policy prerequisite in README.

## 6. Cross-feature verification and review

- [x] 6.1 Format changed Go files, run affected domain/usecase/gateway/client/handler/app/auth-browser/role-integration/TLS-integration scenarios, then run `rtk go test ./...`; completion requires passing checks or an explicit diagnosis of any environment/pre-existing failure without hiding a regression.
- [x] 6.2 Run `rtk go build ./...`, `rtk go vet ./...` and race checks for affected roles, authservice client, auth/browser, app and integration packages; verify concurrent request ownership and existing routes on the shared transport without Docker or live backend dependencies.
- [x] 6.3 Run `openspec validate add-role-permission-replacement --strict` and whitespace/diff checks; review task/spec/README coherence, absence of generated/dependency/config/sibling edits and preservation of unrelated working-tree changes, then report actual check outcomes and any material limitations before completing apply.
