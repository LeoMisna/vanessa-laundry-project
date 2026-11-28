# Database Engineering
- Ikuti 10 entitas konseptual dalam `docs/PROJECT_CONTEXT.md`.
- Audit schema/migration sebelum mengubah.
- Pertahankan PK/FK, unique, nullability, dan relasi.
- Simpan snapshot harga pada detail order.
- Jangan menyimpan status bayar/sisa tagihan sebagai data redundan.
- Gunakan transaksi untuk operasi multi-tabel.
- Buat migration dan test integritas.
- Jangan reset/drop/truncate database.
