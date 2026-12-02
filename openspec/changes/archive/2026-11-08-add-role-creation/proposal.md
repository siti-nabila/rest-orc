# Proposal

## Why

Katalog role, application dan permission sudah tersedia, tetapi REST belum dapat membuat definisi role beserta permission awalnya. SDK/backend existing menyediakan CreateRole dengan transaksi serta idempotency, sehingga operasi tersebut dapat diekspos tanpa upgrade dependency atau penyimpanan lokal.

## What Changes

- Tambahkan `POST /api/v1/roles` dengan bearer unrestricted dan exact `iam.role.create=true`: satu Me lalu satu CreateRole, tanpa syarat catalog-read atau permission-update dan tanpa lookup pendahuluan.
- Terima application_code, code, name, optional description dan optional permission_codes. Ikuti normalisasi backend: trim whitespace; kode lowercase dengan namespace application; name/description memakai batas rune Unicode; permission codes diurutkan dan dideduplikasi sebagai set, termasuk set kosong.
- Wajibkan satu Idempotency-Key memakai batas transport REST existing dan pertahankan nilainya setelah parsing HTTP tanpa trim tambahan di aplikasi. Tidak ada Version, reason, generated key, local replay cache atau retry otomatis. Backend mengendalikan current authority, aplikasi ACTIVE nonsystem/non-IAM, permission terdaftar dalam aplikasi yang sama, uniqueness, numeric role_code, transaksi/audit/outbox dan retained replay.
- Kembalikan HTTP 200/code SS/message `Role created successfully.` dengan data role dan permissions, memakai safe view existing: 13 field role, lima field permission, nullable metadata dan version string. Backend membuat role ACTIVE/nonsystem/version 1; respons creation/replay tidak dibangun melalui GetRole.
- Pertahankan verified shared transport, metadata aman, error/locale/Retry-After/context, no-store sebelum CORS/auth dan nol efek cookie/token. Tambahkan test deterministik serta dokumentasi saat implementasi.
- Revisi batas inventory pada spec role-catalog agar command creation dapat berdampingan tanpa mengubah read contracts. Update/status/permission replacement, assignment/access provisioning, frontend, migrasi dan deployment tetap di luar scope.

## Capabilities

### New Capabilities

- `role-creation`: Command pembuatan definisi role dan permission awal melalui kontrak CreateRole existing, dengan validasi, exact authority, idempotency, safe response dan isolasi request.

### Modified Capabilities

- `role-catalog`: Batasi larangan mutasi pada operasi baca katalog, bukan pada seluruh prefix roles, agar POST creation yang terpisah dan berizin sendiri dapat coexist. Tiga GET, urutan options/detail, query, response, permission dan cache read tetap.

## Impact

- Tambahkan domain/usecase/handler/gateway creation pada feature roles serta composition di `internal/app/roles_routes.go`; handler tetap langsung di `handler/`.
- Perluas `internal/client/authservice/role_client.go` dengan seam CreateRole kecil dan default generated SDK pada koneksi existing; pertahankan constructor signatures serta seluruh injection termasuk permission catalog/application access.
- Gunakan dictionary validation/infrastructure existing, safe role mapper dan shared response boundary tanpa memperluas global downstream error registry. Root `test/` mencakup boundary rune/presence/set, constructor, HTTP, TLS wire, replay/failure dan concurrency; README menjelaskan payload dan readiness.
- Tidak ada dependency/env/local-state change atau sibling edit. Perubahan permission-catalog yang belum dicommit dan seluruh working tree existing dipertahankan; workflow ini hanya menulis artefak `add-role-creation`.
