# Design

## Context

Lihat proposal untuk motivasi. Roles saat ini mempunyai tiga GET, POST creation, domain Actor/Role dengan Clone, shared safeRole mapper dan composition `internal/app/roles_routes.go`. `internal/client/authservice/role_client.go` memisahkan katalog dari creation, sementara constructor defaults dipasang melalui rantai constructor existing. Permission catalog dan creation masih uncommitted; keduanya adalah baseline yang harus dipertahankan.

Kontrak diverifikasi dari **module pinned** `api-contracts v0.0.0-20261023084653-d32fd5c1bab4`, khususnya `proto/role/v1/role.payload.proto` dan `role.service.proto`; tidak perlu upgrade. Sumber sibling dibaca hanya untuk memahami perilaku producer: `grpc-auth/internal/handler/role_management.go`, `internal/repositories/domain/role_inputs.go`, `internal/features/role/update.go` dan `outcome.go`. SDK UpdateRoleRequest mempunyai role_id, optional expected_role_version, optional name/description dan FieldMask; response hanya role dan changed. Backend menerima key opsional, melindungi system/IAM role, mengizinkan custom role pada aplikasi DISABLED, dan membandingkan version sebelum no-op baru. Replay sesudah fresh authority mendahului pemeriksaan current version.

Graphify pada commit c17cc07 hanya menunjukkan role reads; source working tree dipakai sebagai bukti terbaru untuk creation, client dan wiring. Nearby `users/handler/user_profile_handler.go` serta gateway/profile validation memberi pola PATCH, Version dan optional key, tetapi empty-profile shortcut dan batas teks profile tidak berlaku untuk role.

## Goals / Non-Goals

**Goals:** Pertahankan boundary handler → usecase → domain-owned gateway → shared SDK client; jaga field presence, exact grant, version precision dan satu command per eligible request. Gunakan pola constructor, writer, error mapping dan test runner existing agar alurnya mudah ditelusuri.

**Non-Goals:** Tidak ada generic mutation framework, repository/database lokal, lifecycle transport baru, replay storage, perubahan producer, ataupun operasi status/permission replacement. Main specs dan archive hanya berubah melalui workflow sync/archive terpisah.

## Decisions

### 1. PATCH target dengan authentication yang sama, grant terpisah

Tambahkan `handler/role_update_handler.go`, `usecase/update_role.go`, `domain/role_update.go` dan validation, serta `gateway/authservice/update_role.go`. Nama akhir mengikuti constructor nearby, tanpa memindahkan adapter ke internal/client. Reuse Actor, Role, Clone dan validasi role ID yang sudah ada. Domain DTO tetap bebas Fiber/protobuf/concrete client. UpdateRole domain gateway mengembalikan role dan boolean changed.

Handler memperoleh principal existing dan path; usecase memeriksa ctx/actor, restriction dan exact `iam.role.update` sebelum semantic body validation serta satu gateway call. Numeric path menerima leading zeros dalam 1–2147483647. Syntax JSON/path/header boleh gagal lebih awal; tidak ada existence lookup. Composition menambahkan satu PATCH `/roles/:role_id` di `roles_routes.go` dengan satu authentication middleware, tanpa group admin atau Me kedua. GET options tetap literal sebelum GET detail. Tidak perlu read/create/permission-update grant.

Alternatif PUT, `/roles/:id/profile` atau aksi `/update` ditolak karena PATCH resource sudah mewakili partial update informasi yang tersedia. Tidak ada kebutuhan endpoint tambahan untuk field mask atau status.

### 2. Presence dari optional text, bukan body field_mask

Body adalah non-null JSON object UTF-8, tanpa syarat Content-Type baru; known fields hanya nullable string name/description. Gunakan pointer untuk membedakan string terpilih dari omitted/null. Null sama dengan omitted, mengikuti DTO nullable existing; clear harus string kosong. `{}`, all-null dan unknown-only gagal 400 setelah authorization karena backend mewajibkan mask nonempty. Unknown fields diabaikan apa pun JSON type-nya, termasuk caller field_mask, IDs, code/application, status, is_system, permission_codes/permissions, version, reason, changed dan key. Tidak ada source dari query.

Trim Unicode whitespace pada selected text; validasi UTF-8/NUL dan rune bounds 1–50 untuk name, 0–100 untuk description. Internal Unicode/whitespace tetap. Reuse validCreationText dan entry dictionary role name/description jika cocok; jangan impor users/domain demi satu helper atau menerapkan ASCII profile validation. Tambahkan error field yang jelas untuk empty selection bila belum tersedia. Jangan refactor fitur lain hanya untuk DRY.

Gateway membangun FieldMask tepat `name` lalu `description` untuk pointer nonnil, membuat pointer payload independen; selected empty description tetap nonnil `""`. Backend melakukan clear ke SQL NULL. Alternatif caller-supplied masks menambah risiko mismatch/immutable intent; local empty-body success melewati required version/authority/no-op audit backend sehingga tidak dipakai.

### 3. Version wajib, key opsional, metadata disalin

Header Version harus tepat satu ASCII decimal positive 1–9223372036854775807; leading zeros diterima, signs/spaces/comma/fractions/overflow ditolak. Parsed uint64 dikirim sebagai nonnil ExpectedRoleVersion; version bukan metadata gRPC, bukan body/Me/user auth_version. Optional Idempotency-Key dibedakan nil (absent) dari supplied invalid blank. Satu nilai printable ASCII 1–200 byte dan nonblank mengikuti batas REST creation/profile existing; commas/internal spaces adalah bagian opaque key. Tidak split/trim tambahan sesudah HTTP parsing; dokumentasikan parser bisa menormalkan edge OWS. Batas REST ini lebih sempit daripada Unicode key producer dan sengaja konsisten dengan REST existing.

Implement helper kecil dalam roles/domain, reuse role creation key validation dan dictionary version/key existing; hindari cross-feature dependency atau public helper package baru. Gateway menyalin outgoing metadata, menghapus inherited version/idempotency-key, lalu memasang satu selected key hanya bila present. Tidak ada generated key, local fingerprint atau auto retry.

### 4. Additive SDK seam pada koneksi existing

Tambah satu-method RoleUpdateService, Client field, guarded UpdateRole wrapper dan additive constructor pada `internal/client/authservice/role_client.go`. Semua signature/guard precedence existing dipertahankan. Install generated default UpdateRole pada shared transport lewat base-default path yang sekarang memasang catalog/creation/permission defaults; constructor baru memperpanjang chain terbaru, bukan mem-bypass injection permission, creation, application access atau user-role. Wrapper menerapkan RequestContext/defer cancel dan nil context/request/response guards seperti CreateRole.

Alternatif memperbesar RoleCatalogService/RoleCreationService akan memaksa consumer/mocks lama mengimplementasi command baru; seam kecil menjaga compatibility. Tidak membuat connection atau service credential per request.

### 5. Safe response original tanpa refetch atau local state inference

Success HTTP 200/code SS/message `Role updated successfully.` berisi tepat `role` dan `changed`; false tidak di-omitempty. Role memakai safeRole existing, termasuk 13 field, nullable values/timestamps, numeric IDs/role_code dan positive int64 version sebagai decimal string. Tambahkan check target ID sama dengan path, simpan target asli sebelum dependency call dan clone response pointers untuk isolation. Tidak membangun Detail atau menambah permissions, replay flag, reason atau top-level version.

Jangan gunakan creation-only ACTIVE/version-1 checks atau normalisasi input pada response: update/replay dapat mengandung role DISABLED, historical unselected text/null metadata dan versi lebih besar dari 2^53. Pertahankan safe mapped backend state dan changed; jangan mengalkulasi changed, memaksa versi current, increment versi sendiri atau menambahkan GetRole. Nil/malformed success gagal 500 seluruhnya, tanpa retry atau kompensasi command yang mungkin sudah committed.

Backend memegang protection system/IAM/legacy IAM, current eligibility/authority, no-op audit, exact one-step version increment, retained original replay 24 jam, conflicts dan atomic role/version/audit/outbox/key persistence. REST meneruskan backend errors melalui response boundary existing (RNF/SRP/SAP/VC/IC/RB, authorization, dependency dan context errors) tanpa global registry expansion atau custom HTTP mapping di gateway.

### 6. Coexistence specs, browser policy dan verification

Delta role-catalog menyalin penuh requirement coexistence dan memperbolehkan independent PATCH target. Delta role-creation menyalin penuh requirement browser/routes dan membatasi larangan PATCH ke creation operation/aliases; POST collection tetap satu-satunya cara membuat role. Update route-inventory scenarios yang saat ini menerima hanya tiga GET/HEAD dan POST agar mengenali satu PATCH target tanpa melonggarkan route lain.

LifecycleNoStore existing sudah mencakup single-segment role targets; browsercors existing sudah mengizinkan PATCH, Version dan Idempotency-Key. Verifikasi perilakunya terlebih dahulu dan tidak ubah middleware/config bila coverage tersebut cukup. Standalone handler tetap no-store melalui actor helper. Allowed preflight harus nol RPC, denied supplied Origin tetap ditolak, absent Origin tidak menambah CSRF/cookie proof; tidak ada Set-Cookie/token output.

Perluas root role runners/scenarios, test/client/authservice, test/app, test/integration/roles dan TLS RoleServer/harness existing. Satu RoleService registration dipertahankan; tambah UpdateRole method pada mock yang sama. Test exact five-field request, optional pointer/mask/key ownership, authority/no-op/replay/conflict/error order, current method/IAM denial, deadlines, locale dan deterministic mixed concurrent requests dengan shared connection. Tidak ada live DB/Docker untuk proposal ataupun deterministic tests.

## Risks / Trade-offs

- [Empty PATCH berbeda dari empty user profile] → Jelaskan 400, minimal satu selected string dan backend-owned no-op; tes stale same-value request tetap conflict.
- [Null tidak menghapus description] → Dokumentasikan omitted/null unchanged dan `""` clear, dengan mask/pointer wire tests.
- [Kesalahan routing/spec inventory dapat memblokir fitur existing] → Delta lengkap dan regression GET/options/HEAD/POST beserta grant/key/Version yang independen; jangan mengubah main specs saat apply.
- [Constructor chain panjang dapat menghilangkan injection lama] → Test constructor defaults serta injected role creation, permission, assignment dan access tetap aktif bersamaan dengan update.
- [Retained snapshot bukan state terbaru; error mungkin sesudah commit] → Kembalikan original response, tanpa refetch/retry; README menjelaskan freshness dan uncertain outcome.
- [Fake/TLS tests tidak membuktikan transaction/replay persistence atau live IAM] → Pisahkan bukti transport dari kesiapan backend; provisioning/deployment memerlukan workflow lain.

## Migration Plan

Apply kelak menambahkan endpoint secara additive tanpa schema migration, dependency/env change atau perubahan producer. Sebelum rilis oleh workflow terpisah, exact UpdateRole method/IAM allowlist dan actor iam.role.update perlu sudah tersedia; keberadaan RPC tidak membuktikan live readiness. Rollback aplikasi menghapus endpoint update tetapi tidak membalikkan perubahan role yang telah committed. User meminta planning saja; tidak ada deployment/provisioning/rollback execution pada change ini.
