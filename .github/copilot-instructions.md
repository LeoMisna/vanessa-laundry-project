# Copilot Instructions — Vanessa Laundry

Baca `AGENTS.md`, `README_MASTER_GUIDE.md`, dan `docs/PROJECT_CONTEXT.md`.

Konteks: aplikasi web Vanessa Laundry dengan pendekatan TPS + MIS. Dua pemilik menggunakan sistem. Pelanggan tidak login. Fitur inti: master pelanggan/layanan/mesin, order, nota/label, antrean/status, pembayaran, pengeluaran, dasbor, laporan.

Aturan:
1. Pertahankan stack repository.
2. Jangan menebak stack jika project kosong.
3. Jangan memperluas scope tanpa persetujuan.
4. Gunakan migration dan relasi database eksplisit.
5. Simpan snapshot harga layanan di detail order.
6. Status pembayaran dan sisa tagihan dihitung dari total tagihan dikurangi pembayaran.
7. Setiap perubahan status menyimpan waktu dan pengguna.
8. Kategori pengeluaran Servis Mesin wajib memilih mesin.
9. Pemasukan laporan memakai tanggal pembayaran, bukan tanggal order.
10. UI responsif laptop dan ponsel.
11. Tidak ada otomatisasi WhatsApp, portal pelanggan, stok bahan, atau modul piutang.

Laporkan file berubah, migration, hasil test, cara uji, dan keputusan yang masih diperlukan.
