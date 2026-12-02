# Proposal

## Why

REST sudah menyediakan katalog role beserta permission yang terpasang, tetapi belum menyediakan katalog permission untuk memilih set permission pada alur pengelolaan role berikutnya. SDK yang dipakai sudah memiliki `PermissionService/ListPermissions`, sehingga katalog baca dan options dapat ditambahkan tanpa perubahan dependency atau backend.

## What Changes

- Tambahkan `GET /api/v1/permissions` dan `GET /api/v1/permissions/options` sebagai feature permissions, dengan bearer unrestricted dan exact `iam.permission.read=true`. Setiap request yang memenuhi syarat menjalankan satu Me lalu satu ListPermissions.
- Dukung page, limit, opaque last_id, keyword, dan optional application_code. Gunakan urutan eksplisit id DESC, full safe projection, dan logical keyword FULL_TEXT_TRIGRAM yang saat ini mencari kode permission; jangan menjanjikan pencarian description atau relevance ranking.
- Kembalikan lima field katalog: id, application_id, application_code, code, description, beserta delapan field pagination dengan total int64 utuh dan array kosong `[]`. Permission tidak memiliki status, version, timestamp, atau name; kontrol statuses dan kontrol sort/projection/search/date/exact-code yang belum didukung ditolak.
- Bentuk options dari halaman yang sama: value adalah kode permission yang tidak diubah, sesuai `PermissionSet.codes` pada kontrak role; label adalah `code - description` tanpa fallback name. Pemilihan tidak mengubah role atau memberikan authority.
- Pertahankan no-store sebelum CORS/auth, metadata baca yang aman, error/locale/Retry-After/context existing, dan nol efek cookie/token. Tambahkan cakupan test deterministik dan dokumentasi saat implementasi.
- Batasi perubahan pada dua operasi baca tersebut. Permission detail/mutation, role create/update/status/permission replacement, effective permissions, frontend, provisioning, migrasi, dan deployment tetap di luar scope.

## Capabilities

### New Capabilities

- `permission-catalog`: Katalog permission dan options berhalaman dengan application scope, safe metadata, code identity, exact read grant, dan kompatibilitas transport/browser existing.

### Modified Capabilities

Tidak ada. Role/application catalog dan operasi user-role/application-access mempertahankan kontrak serta grant masing-masing.

## Impact

- Rencana implementasi menyentuh `internal/features/permissions/{domain,usecase,handler,gateway/authservice}`, composition `internal/app/permissions_routes.go`, shared SDK wrapper `internal/client/authservice/permission_client.go`, dan pencocokan no-store pada browser policy.
- Tambahkan seam ListPermissions dengan default generated SDK pada koneksi yang sudah ada, sambil mempertahankan seluruh signature constructor existing. Tidak perlu SDK upgrade, koneksi baru, environment key, atau state lokal.
- Test baru di root `test/` mengikuti runner/scenario existing, termasuk HTTP fake SDK, verified TLS bufconn, constructor compatibility, error mapping, dan isolasi request bersamaan. README mendokumentasikan query, JSON, code-valued options, dan batas pencarian.
- Identitas service existing harus sudah diizinkan memanggil exact PermissionService method pada namespace IAM; grant actor tetap backend-owned. Pemeriksaan kontrak sibling hanya read-only; proposal ini tidak mengubah kode aplikasi maupun sibling repository.
