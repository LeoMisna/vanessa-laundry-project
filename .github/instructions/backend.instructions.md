---
applyTo: "**/*.{php,js,ts,py,go,java,cs}"
---
# Backend
- Ikuti arsitektur dan konvensi repository.
- Validasi input di server.
- Gunakan transaksi saat membuat order/detail/status awal, pembayaran, dan perubahan status/histori.
- Nomor order unik format `VL-YYMMDD-NNN`; tangani benturan nomor.
- Estimasi selesai = tanggal masuk + durasi layanan. Nilai awal reguler 3 hari, kilat 1 hari; durasi dapat diubah.
- Status berurutan: Diterima → Dicuci → Dijemur/Disetrika → Siap Diambil/Diantar → Selesai.
- Status hanya maju berurutan. Pembatalan melalui catatan pemilik; tanyakan detail jika belum ditetapkan.
- Jangan simpan password plaintext.
- Jangan implementasikan WhatsApp otomatis atau portal pelanggan.
