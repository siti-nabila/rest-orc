# Design

## Context

Lihat proposal untuk motivasi. Feature roles saat ini memiliki tiga GET/HEAD, POST creation dan PATCH information update, dengan Actor/ID/header validation dan dependency injection yang dapat dipakai kembali. SDK pinned `api-contracts v0.0.0-20261023084653-d32fd5c1bab4` sudah mempunyai ChangeRoleStatus; payload empat field adalah role_id, optional status, reason dan optional expected_role_version. Respons empat field adalah role_id/status/version/changed. Tidak perlu upgrade dependency.

Perilaku producer diverifikasi read-only pada sibling grpc-auth: `internal/features/role/status.go`, `outcome.go`, `internal/repositories/domain/role_inputs.go` dan `internal/handler/role_management.go`. Normalized hanya men-trim reason, bukan status. editableRole melindungi system/IAM role dan system application, mengecek expected version, tetapi tidak menolak custom role karena business application DISABLED. Backend membandingkan current version sebelum no-op baru dan melakukan replay sesudah current authority. Kontrak dan sumber tersebut lebih kuat daripada menyalin validasi user-status yang menerima empat status dan alasan ASCII-only.

Graphify memiliki node role read/create/update tetapi built_at_commit masih c17cc07 dengan working tree uncommitted; source terkini menjadi dasar wiring/validation. Root AGENTS.md menetapkan handler langsung di handler/ dan semua authored tests di root test/.

LifecycleNoStore sekarang hanya mengenali collection/single-segment role targets; path `/roles/{id}/status` belum memperoleh no-store pada early error. CORS sudah mengizinkan PATCH serta Version/Idempotency-Key. App inventory saat ini mengizinkan satu role PATCH target dan empat PATCH global; extension harus exact agar endpoint existing tetap teruji.

## Goals / Non-Goals

**Goals:** Tambahkan command status terpisah dengan alur junior-readable handler → usecase → consumer-owned gateway → existing shared client. Pertahankan original request context, exact authority, required preconditions, safe compact response dan constructor compatibility.

**Non-Goals:** Tidak ada generic mutation abstraction, role/user repository baru, transport lifecycle baru, local state/cache/fingerprint/retry, perubahan producer, permission replacement atau provisioning. Planning hanya menulis change artifacts; implementasi memerlukan apply terpisah.

## Decisions

### 1. Status command memakai exact update authority dengan satu Me

Tambahkan `domain/role_status.go` beserta validation, `usecase/change_role_status.go`, `handler/role_status_handler.go` dan `gateway/authservice/change_role_status.go`; composition tetap pada `roles_routes.go`. Reuse roles Actor dan numeric ID validation. Body nullable string pointers status/reason memudahkan required/null/type checks tanpa Fiber atau protobuf di domain. Result DTO mempunyai RoleID, Status, Version string dan Changed tanpa omitempty.

Handler mengambil path, principal dan technical headers, memvalidasi raw UTF-8/non-null JSON object dan memanggil usecase. Usecase memeriksa ctx/actor/restriction/exact `iam.role.update` sebelum semantic fields, lalu satu gateway call. Syntax path/JSON/header dapat gagal lebih awal tanpa existence disclosure. Tidak ada role-admin middleware atau Me kedua, dan actor dengan update-only grant dapat memakai status maupun information update.

Alternatif memperluas information PATCH body ditolak: field status di endpoint itu tetap unknown/ignored dan version/key semantics-nya berbeda. `/enable` dan `/disable`, PUT atau POST action aliases juga tidak diperlukan.

### 2. Status literal dan reason Unicode, tanpa profile normalization

Status harus present string persis ACTIVE atau DISABLED; whitespace/case variants tidak dinormalisasi. Reason wajib present string, di-trim dengan Unicode whitespace lalu memiliki 3–500 rune, valid UTF-8 dan tanpa NUL; internal text/whitespace dan non-NUL Unicode dipertahankan seperti producer. Reason diteruskan audit-only, tidak dimasukkan hasil/error/log baru. Missing/null, empty/blank dan incorrect known types gagal aman. Unknown immutable/authority/technical fields diabaikan apa pun JSON type; query tidak mengisi body.

Reuse validasi UTF-8/rune roles yang cocok tanpa mengubah nama/kontrak creation/update existing. Tambahkan localized singular role-status/reason validation hanya yang belum tersedia. Jangan memakai role statuses CSV atau user-status ASCII/reason rules, mengimpor users/domain, atau membuat shared package baru untuk satu helper. Independent semantic errors status/reason diakumulasi EN/ID/ZH.

### 3. Dua required headers dengan metadata ownership

Numeric path 1–2147483647 dan Version 1–9223372036854775807 memakai ASCII decimal dengan leading zeros accepted. Version harus satu nilai parsed; signs, spaces, fractions, comma/duplicates dan overflow ditolak. Role version bukan user auth_version atau Me version. Key harus tepat satu nonblank printable ASCII 1–200 byte, opaque termasuk commas/internal spaces, mengikuti REST creation/update. Tidak men-trim lagi sesudah HTTP parsing; dokumentasikan edge OWS dapat sudah dinormalisasi parser. Missing key tidak boleh menjadi unkeyed command.

Gunakan helper role-owned yang menyusun validator Version/key existing dan required-key check tanpa mengubah optional-key API information update. Handler menyalin hasil PeekAll key sebelum PeekAll Version karena result slice digunakan ulang. Gateway menyalin outgoing metadata, menghapus inherited version/idempotency-key dan memasang satu selected key; expected_role_version dan status adalah pointer payload present, reason string. Tidak ada field mask, metadata version, key generator, parent mutation atau credential override.

### 4. Additive SDK seam tanpa mengubah consumer lama

Tambahkan one-method RoleStatusService, field Client, guarded ChangeRoleStatus wrapper dan additive constructor pada role_client.go. Constructor memperpanjang chain terbaru NewWithRoleUpdateService, mempertahankan semua signature/guard precedence serta injection creation/update/catalog/permission/access/assignment existing. Generated default dipasang di base-default shared transport path self_session_client.go, seperti role update.

Wrapper memakai RequestContext/defer cancel dan nil context/request/response guards existing. Memperbesar RoleUpdateService akan memaksa information-only consumers/mocks mengimplementasi status RPC; seam kecil menghindarinya tanpa transport baru. Jangan merombak constructor chain atau layer lain.

### 5. Compact command result, backend mengendalikan state dan replay

Gateway memegang salinan original numeric target dan requested status sebelum menyerahkan owned protobuf pointers. Respons harus nonnil, ID valid dan sama dengan target, status valid dan sama dengan requested status, serta version positive int64. Map version dengan decimal integer formatting, pertahankan Changed termasuk false. Nil/wrong target/wrong status/invalid version gagal seluruhnya safe 500; jangan membuat RoleSummary/Detail, mengambil GetRole, menghitung increment/changed, menambah affected count atau memperbaiki hasil command yang mungkin committed.

Expected version maksimum tetap valid input; backend menentukan apakah effective mutation dapat menaikkannya. Same-status valid tetap satu command untuk backend no-op audit; stale same-status baru tetap VC. Backend menjaga system/IAM/legacy protection meskipun nominal no-op, current eligibility, atomic role/version/audit/outbox/key persistence, resource-busy dan uncertain commits.

Key scope adalah actor + exact ChangeRoleStatus method + target + key. Fingerprint backend meliputi status/reason ternormalisasi dan expected version/presence. Fresh authority sebelum replay, replay sebelum current version comparison; original retained compact result 24 jam dikembalikan tanpa refresh meski current role berubah. Changed status/reason/version dengan retained key mempertahankan IC. Tidak ada local replay/cache/fingerprint, retry, compensation atau fallback command.

Disable memengaruhi next authoritative permission evaluation, tanpa REST mengubah user/auth versions, sessions/refresh, assignments, access atau role-permission mappings. Enable tidak memulihkan revoked assignments; overlap eligible roles tetap backend-owned. REST tidak menyimpulkan siapa yang kehilangan akses dari response empat field.

### 6. Early no-store, coexistence deltas dan tests

Perluas LifecycleNoStore untuk exact two-segment role target/status, termasuk invalid numeric targets, case/trailing-slash handling sesuai pola existing, dan configured API prefix. Jangan memperluas cache policy ke semua role descendant atau mengubah legacy ListUsers. Standalone handler tetap memakai actor helper no-store. CORS PATCH/header allowlist existing cukup; tidak ada config/env baru. Test missing bearer/cookie-only, Origin absent/allowed/denied, zero-RPC preflight dan standalone errors.

Delta role-catalog menyalin penuh coexistence requirement dan menambahkan status PATCH. Delta role-update menyalin penuh requirement transport/browser/routes, mempertahankan setiap scenario dan membatasi larangan status pada information operation. Requirement lain dan creation spec tidak berubah. App role inventories dan global PATCH inventory direkonsiliasi untuk hanya satu status route tambahan.

Tests di root mengikuti runners/scenarios roles/domain/usecase/gateway/handler, client/authservice, app, auth handler dan integration/roles/authservice. Extend satu TLS RoleServer registration untuk ChangeRoleStatus. Verifikasi empat-field payload/pointer/key/metadata, four-field response, localized safe errors RNF/SRP/SAP/VC/IC/RB serta shared fallback/Retry-After/499/504, context cleanup, constructor defaults/injection dan deterministic mixed barrier dengan status/new no-op/replay/conflict + existing role/user/catalog/access/public requests.

## Risks / Trade-offs

- [Early errors pada nested status path bisa cacheable] → Tambahkan matcher terarah sebelum CORS/auth beserta regression custom prefix, malformed target dan preflight.
- [Reason Unicode berbeda dari user-status rules] → Ikuti producer trim/rune/UTF-8/NUL, gunakan boundary dan locale tests; jangan menyalin validator user.
- [Shared update grant tetapi key semantics berbeda] → Uji information PATCH tanpa key tetap valid sedangkan status PATCH tanpa key gagal; POST/read header behavior tetap.
- [Retained result bukan current state dan post-dispatch errors tidak membuktikan rollback] → Dokumentasikan freshness/uncertain commit tanpa retry/refetch atau local success inference.
- [Long constructor chain rawan kehilangan injection lama] → Compatibility tests untuk defaults dan simultaneous injected consumers, tanpa refactor chain.
- [Controlled TLS/fakes tidak membuktikan backend persistence atau live IAM] → Pisahkan readiness checks/provisioning/deployment dari scope implementasi REST.

## Migration Plan

Apply menambahkan endpoint additive tanpa DB migration, dependency/env atau producer change. Rilis terpisah membutuhkan Me dan exact `/role.v1.RoleService/ChangeRoleStatus` already allowlisted untuk configured service/IAM serta actor update grant. Rollback aplikasi menghapus endpoint, tidak membatalkan status/version/audit backend yang committed. Sync main specs dan archive tetap workflow terpisah setelah apply selesai.
