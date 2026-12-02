# Proposal

## Why

REST sudah menyediakan katalog dan pembuatan role, tetapi operator belum dapat mengubah nama atau deskripsinya. SDK dan backend existing menyediakan UpdateRole dengan optimistic concurrency dan idempotency opsional sehingga alur ini dapat ditambahkan tanpa dependency baru atau penyimpanan lokal.

## What Changes

- Tambahkan hanya `PATCH /api/v1/roles/{role_id}` untuk bearer unrestricted dengan exact `iam.role.update=true`: satu Me lalu satu UpdateRole, tanpa syarat read/create grant, admin-role gate atau lookup tambahan.
- Terima optional nullable string `name` dan `description`; omitted/null berarti tidak dipilih. Minimal satu string harus dipilih. Trim whitespace, validasi Unicode name 1–50 rune dan description 0–100 rune; selected empty description menghapus nilai menjadi SQL NULL. REST membangun field_mask dari presence, bukan dari input caller.
- Wajibkan satu header Version dalam positive int64 range dan petakan ke optional-present expected_role_version protobuf. Idempotency-Key opsional; jika disuplai wajib satu nilai nonblank sesuai batas transport REST existing. Body/query tidak memilih target, version, key atau immutable state.
- Kembalikan HTTP 200/code SS/message `Role updated successfully.` dengan data tepat `role` (13-field safe view existing) dan `changed`, termasuk false. Pertahankan original replay dan backend-owned protection, version conflict, no-op, atomicity dan retention tanpa local retry/refetch/replay cache.
- Pertahankan shared secure transport, safe errors/locales/Retry-After, context, no-store dan nol efek cookie/token. Status management, permission replacement, assignments, application access, frontend dan deployment di luar scope.

## Capabilities

### New Capabilities

- `role-update`: Partial update informasi role, presence-derived mask, exact authority, required role version, optional idempotency dan safe command result.

### Modified Capabilities

- `role-catalog`: Nyatakan coexistence PATCH target yang independen dari tiga GET dan POST creation tanpa mengubah read contract.
- `role-creation`: Batasi larangan PATCH pada operasi creation/aliasnya agar PATCH target untuk update dapat coexist, dengan create grant, required key dan no-Version behavior tetap.

## Impact

- Perluas feature roles/domain, usecase, handler langsung di `handler/`, gateway/authservice dan `internal/app/roles_routes.go`; reusable SDK wrapper tetap di `internal/client/authservice/role_client.go` dengan additive injection seam serta default shared connection yang kompatibel dengan seluruh constructor existing.
- Tambahkan dictionary guards/validation hanya jika belum tersedia, dokumentasi README dan root `test/` scenarios untuk domain/usecase/gateway/handler, client constructors, app inventory, HTTP, generated-SDK TLS dan concurrent request isolation.
- Planning hanya menulis `openspec/changes/add-role-update`. Apply kelak mempertahankan baseline permission-catalog/role-creation yang belum dicommit; tidak mengubah main specs/archive/Graphify, dependency/env, sibling repositories atau Git state. Sync/archive merupakan workflow terpisah.
