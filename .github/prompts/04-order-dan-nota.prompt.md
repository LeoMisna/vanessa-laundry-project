# Order Baru, Detail Order, Nota dan Label
Implementasikan UC05-UC06:
- Cari pelanggan via nama/telepon; pendaftaran cepat bila belum ada.
- Satu order dapat memiliki beberapa detail layanan.
- Isi jumlah, ambil harga dari master, hitung subtotal dan total.
- Simpan snapshot harga pada detail order.
- Metode serah Ambil/Antar; alamat wajib bila Antar.
- Estimasi = tanggal masuk + durasi layanan.
- Nomor unik `VL-YYMMDD-NNN`; status awal Diterima dan buat riwayat.
- Cetak nota dan label.
Nota: identitas Vanessa Laundry, nomor/tanggal/estimasi, pelanggan, rincian layanan, total, dibayar, sisa, status bayar, catatan. Kebijakan 30 hari pada contoh nota perlu persetujuan pemilik.
Gunakan transaksi; uji order satu/multi detail, nomor unik, estimasi, nota. Jangan membuat portal pelanggan.
