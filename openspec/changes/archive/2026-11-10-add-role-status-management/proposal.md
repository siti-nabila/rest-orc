# Proposal

## Why

REST sudah dapat membaca, membuat dan mengubah informasi role, tetapi belum dapat mengaktifkan atau menonaktifkan definisinya. RPC ChangeRoleStatus existing menyediakan operasi tersebut dengan concurrency control, audit dan retained replay sehingga endpoint dapat ditambahkan tanpa dependency atau penyimpanan baru.

## What Changes

- Tambahkan hanya `PATCH /api/v1/roles/{role_id}/status` untuk unrestricted bearer dengan exact `iam.role.update=true`: satu Me lalu satu ChangeRoleStatus, tanpa admin-role/read/create gate atau lookup tambahan.
- Terima required string status persis ACTIVE/DISABLED tanpa trim/case folding, serta required reason yang di-trim Unicode whitespace dan divalidasi 3–500 rune, valid UTF-8 dan tanpa NUL. Body/query tidak memilih identity, authority atau backend-owned state lainnya.
- Wajibkan satu Version positive int64 dan satu opaque Idempotency-Key sesuai batas transport REST existing; kirim expected_role_version sebagai present payload field dan key sebagai metadata tersalin. Pertahankan backend protection, version conflict sebelum no-op baru, fresh authority sebelum replay dan original retained response tanpa local retry/refetch.
- Kembalikan HTTP 200/code SS/message `Role status changed successfully.` dengan data tepat role_id numeric, status, version decimal string dan changed termasuk false; reason audit-only tidak dikembalikan.
- Tambahkan early no-store untuk path role status sebelum CORS/auth, pertahankan no-store standalone, exact-origin policy, nol efek cookie/token serta semua read/create/information-update contracts. Permission replacement, assignment/access changes, provisioning dan deployment di luar scope.

## Capabilities

### New Capabilities

- `role-status-management`: Perubahan status definisi role melalui satu command existing, dengan exact authority, required version/key, safe compact response dan backend-owned replay/no-op semantics.

### Modified Capabilities

- `role-catalog`: Nyatakan coexistence status PATCH yang independen tanpa mengubah query, read authority, envelope atau read-only behavior.
- `role-update`: Batasi larangan status mutation pada operasi information update agar status PATCH dapat coexist; information body tetap hanya name/description, Version wajib dan key opsional.

## Impact

- Tambahkan domain/usecase/handler langsung di handler/ dan gateway/authservice pada feature roles, composition di roles_routes.go, serta additive one-method SDK seam/default pada role_client.go menggunakan shared connection existing dan mempertahankan seluruh constructor signatures/injections.
- Perluas LifecycleNoStore khusus path role status; dictionary validation/guards hanya bila belum tersedia; README serta root test/ untuk unit, app inventory, fake HTTP, secure generated-SDK wire dan deterministic concurrent isolation.
- Workflow ini hanya menulis planning artifacts di change baru. Apply kelak mempertahankan seluruh uncommitted permission/catalog/creation/update baseline; main specs/archive/Graphify, dependency/env, sibling repositories dan Git state tidak diubah. Sync/archive adalah workflow terpisah.
