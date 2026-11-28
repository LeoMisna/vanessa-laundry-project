---
applyTo: "**/*.{sql,prisma,php,js,ts,py,go}"
---
# Database
- Ikuti 10 entitas konseptual di `docs/PROJECT_CONTEXT.md`.
- Pertahankan PK/FK, unique, nullability, dan relasi.
- Username dan nomor order unik.
- Harga pada DETAIL_ORDER adalah snapshot harga saat order.
- Total tagihan = jumlah subtotal detail.
- Sisa tagihan = total tagihan - akumulasi pembayaran.
- Status bayar dihitung, tidak disimpan sebagai sumber data kedua.
- Laporan pemasukan berdasarkan `tgl_bayar`.
- Pengeluaran kategori Servis Mesin wajib memiliki mesin.
- `id_mesin` boleh kosong untuk kategori pengeluaran lain.
- Riwayat status menyimpan waktu dan pengguna.
- Gunakan transaksi untuk operasi multi-tabel.
- Jangan reset/drop/truncate database.
- Buat migration dan test integritas.
