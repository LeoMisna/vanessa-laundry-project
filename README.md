# Vanessa Laundry — Panduan Struktur Proyek

Repository ini adalah starter aplikasi Sistem Informasi Manajemen Vanessa Laundry berbasis Go, `net/http`, `html/template`, dan MySQL/MariaDB.

> **Penting:** Struktur `internal/` di bawah disiapkan sebagai kerangka pemisahan kode. Tidak semua file implementasi sudah tersedia. Jangan menganggap folder kosong berarti fiturnya sudah selesai.

## 1. Struktur folder

```text
vanessa-laundry/
├── cmd/
│   ├── server/
│   │   └── main.go              # Entry point: merangkai dependency dan menjalankan HTTP server
│   └── seed-admin/
│       └── main.go              # Membuat/memperbarui akun pemilik
├── internal/
│   ├── config/                  # Membaca dan memvalidasi konfigurasi aplikasi
│   ├── database/                # Inisialisasi koneksi dan utilitas database
│   ├── middleware/              # Autentikasi, session, security headers, dll.
│   ├── handler/                 # HTTP handler: menerima request dan mengirim response
│   ├── service/                 # Aturan bisnis dan validasi proses
│   ├── repository/              # Query SQL dan akses data
│   ├── model/                   # Struct/model data yang dipakai antar-layer
│   └── helper/                  # Fungsi bantuan umum yang benar-benar reusable
├── migrations/
│   └── 001_schema.sql           # Skema awal database dan data master awal
├── static/
│   ├── css/                     # File stylesheet
│   ├── js/                      # JavaScript sisi browser
│   └── images/                  # Gambar/logo
├── templates/
│   ├── layouts/                 # Template dasar, misalnya base.html
│   ├── pages/                   # Halaman, misalnya dashboard.html dan orders.html
│   └── partials/                # Komponen HTML berulang: header, sidebar, footer
├── .env.example                 # Contoh konfigurasi; aman untuk dibagikan
├── .gitignore
├── go.mod
└── README.md
```

## 2. Tanggung jawab setiap layer

Alur request yang disarankan:

```text
Browser
   |
   v
Handler  -> membaca request, validasi format dasar, menentukan HTTP response
   |
   v
Service  -> menjalankan aturan bisnis dan validasi proses
   |
   v
Repository -> menjalankan query SQL
   |
   v
MySQL/MariaDB
```

Model dipakai sebagai bentuk data yang dipertukarkan antar-layer. Middleware berjalan sebelum handler untuk kebutuhan seperti autentikasi dan security headers.

### `cmd/server`
Hanya untuk merangkai aplikasi:
- membaca konfigurasi;
- membuka koneksi database;
- memuat template;
- membuat repository, service, dan handler;
- mendaftarkan route;
- menjalankan HTTP server.

Hindari menaruh query SQL atau aturan bisnis di `main.go`.

### `internal/handler`
Satu file atau kelompok file untuk satu area fitur. Contoh:
- `order_handler.go`: daftar/detail order dan perubahan status;
- `payment_handler.go`: halaman dan pencatatan pembayaran;
- `report_handler.go`: laporan harian.

Handler tidak seharusnya menulis query SQL langsung.

### `internal/service`
Tempat aturan bisnis. Contoh:
- memastikan status laundry hanya maju sesuai urutan;
- memastikan jumlah pembayaran tidak melebihi sisa tagihan;
- menghitung sisa tagihan dari total order dikurangi seluruh pembayaran.

### `internal/repository`
Tempat query SQL. Contoh:
- mengambil daftar order;
- mengambil riwayat status;
- menyimpan pembayaran;
- mengambil data laporan.

Repository tidak mengurus tampilan HTML atau membaca HTTP request.

### `internal/model`
Berisi struct seperti `Order`, `Payment`, `StatusHistory`, dan `DailyReport`. Sesuaikan field dengan skema database yang disepakati.

### `internal/config` dan `internal/database`
`config` mengelola konfigurasi aplikasi. `database` mengelola koneksi database. Pilih satu tempat sebagai pemilik fungsi koneksi agar tidak ada implementasi koneksi ganda.

### `internal/middleware`
Berisi fungsi pembungkus handler, misalnya pemeriksaan login dan security headers.

### `internal/helper`
Hanya untuk fungsi umum yang dipakai lintas fitur. Jangan menjadikan folder ini tempat menaruh semua fungsi yang belum jelas lokasinya.

## 3. Aturan dependensi

Ikuti arah dependensi berikut:

- Handler boleh memanggil Service.
- Service boleh memanggil Repository.
- Repository boleh memakai koneksi `*sql.DB`.
- Model boleh dipakai oleh Handler, Service, dan Repository.
- Repository tidak boleh mengimpor Handler.
- Service tidak boleh mengimpor Handler.
- Hindari siklus import antar-package.

Karena setiap folder `internal/...` adalah package Go yang terpisah, gunakan nama yang diawali huruf kapital untuk tipe/fungsi yang perlu diakses package lain. Contoh: `type OrderService`, `func NewOrderService(...)`.

Contoh pola constructor (ilustrasi, bukan implementasi siap pakai):

```go
orderRepo := repository.NewOrderRepository(db)
orderService := service.NewOrderService(orderRepo)
orderHandler := handler.NewOrderHandler(orderService)
```

Sesuaikan nama constructor dan parameter dengan implementasi tim.

## 4. Migration database

Migration yang tersedia saat ini:

- `migrations/001_schema.sql`: membuat database `vanessa_laundry`, 10 tabel utama, kategori pengeluaran, dan dua layanan awal.

Jalankan MySQL/MariaDB terlebih dahulu, kemudian buka phpMyAdmin → tab **SQL**, lalu jalankan isi `migrations/001_schema.sql`.

Alternatif melalui terminal MySQL (sesuaikan port, user, dan password):

```powershell
mysql -h 127.0.0.1 -P 3308 -u root < migrations/001_schema.sql
```

Jika menggunakan port XAMPP standar, biasanya port-nya `3306`; pada komputer tertentu bisa berbeda.

### Aturan menambah migration

Jangan mengubah migration lama setelah dipakai bersama oleh anggota tim atau sudah dijalankan pada database masing-masing. Untuk perubahan skema berikutnya, buat file baru dengan nomor berurutan, misalnya:

```text
migrations/
├── 001_schema.sql
├── 002_add_order_indexes.sql
└── 003_add_new_column.sql
```

Nama di atas hanya contoh penamaan. Isi migration harus berasal dari perubahan skema yang benar-benar disepakati. Catat perubahan dan urutan eksekusinya di Pull Request.

## 5. Konfigurasi dan menjalankan aplikasi

1. Pastikan Go dan MySQL/MariaDB sudah terpasang.
2. Aktifkan MySQL dari XAMPP.
3. Buat database menggunakan migration.
4. Salin `.env.example` menjadi `.env` jika diperlukan untuk dokumentasi konfigurasi lokal.
5. Periksa `README` dan kode `cmd/server` untuk mengetahui environment variable yang benar-benar dibaca program.

Pada starter saat ini, `.env` **belum otomatis dimuat**. Program membaca environment variable proses. Contoh PowerShell (sesuaikan port dan kredensial):

```powershell
$env:DB_DSN = "root:@tcp(127.0.0.1:3308)/vanessa_laundry?parseTime=true&charset=utf8mb4"
$env:APP_ADDR = ":8080"

go mod tidy
go run ./cmd/server
```

Buka `http://localhost:8080`.

Untuk membuat akun pemilik, ikuti petunjuk di `README` sebelumnya atau periksa variabel yang dibaca oleh `cmd/seed-admin`. Jangan menaruh password asli di README, source code, atau GitHub.

## 6. Cara bekerja bersama tim

Sebelum mulai mengerjakan fitur:

1. Tarik perubahan terbaru dari `main`.
2. Buat branch untuk pekerjaan sendiri.
3. Pastikan nama route, nama tabel/kolom, model, dan aturan bisnis disepakati.
4. Implementasikan fitur sesuai layer.
5. Jalankan formatter dan test.
6. Push branch dan buat Pull Request ke `main`.

Contoh:

```powershell
git switch main
git pull origin main
git switch -c feature/nama-fitur

# setelah coding
gofmt -w .
go test ./...
git add .
git commit -m "feat: deskripsi fitur"
git push -u origin feature/nama-fitur
```

Jangan mengerjakan langsung di branch `main`. Jangan commit `.env`, kredensial database, password admin, atau data pelanggan asli.

## 7. Pembagian tanggung jawab fitur

| Anggota | Area pekerjaan |
|---|---|
| Leo (koordinator) | Fondasi proyek, login, master layanan dan mesin, laporan biaya mesin, integrasi |
| Fachreza | Order baru, cetak nota/label, dashboard, laporan cucian belum selesai |
| Caesar | Daftar order, perubahan status dan riwayat, pembayaran, laporan harian |
| Hilal | Master pelanggan, pengeluaran, laporan laba bulanan dan pelanggan langganan, data contoh, uji pemilik |

Setiap anggota sebaiknya membuat perubahan pada file milik fiturnya. Jika perlu mengubah file bersama seperti `main.go`, route, model bersama, atau migration, koordinasikan terlebih dahulu.

## 8. Aturan bisnis penting

- Status laundry: `Diterima` → `Dicuci` → `Dijemur/Disetrika` → `Siap Diambil/Diantar` → `Selesai`.
- Setiap perubahan status harus dicatat di `riwayat_status`, termasuk waktu dan pengguna.
- Harga layanan disalin ke detail transaksi saat order dibuat agar perubahan harga master tidak mengubah transaksi lama.
- Sisa tagihan dihitung dari total tagihan dikurangi akumulasi pembayaran.
- Pemasukan harian dihitung berdasarkan tanggal pembayaran (`pembayaran.tgl_bayar`), bukan tanggal order.
- Pengeluaran servis mesin harus dikaitkan dengan mesin.
- Biaya servis mesin yang melebihi 50% harga beli menjadi tanda untuk mempertimbangkan pembelian mesin baru.

## 9. Status struktur

Folder `internal/` merupakan kerangka organisasi kode. File implementasi perlu dibuat bertahap dan disepakati tim. Setelah pemindahan file atau perubahan package, jalankan `go test ./...` dan pastikan aplikasi tetap dapat dijalankan. Jangan memindahkan seluruh kode sekaligus tanpa mengubah deklarasi package dan import path yang terkait.

## 10. Integrasi UC07 — Daftar Order

Komponen UC07 tersedia di `internal/model`, `internal/repository`,
`internal/service`, dan `internal/handler`. Template daftar dan detail ada di
`templates/pages`; stylesheet ada di `static/css/orders.css`.

Saat entry point server tersedia, buat repository dengan koneksi MySQL/MariaDB
yang mengaktifkan `parseTime=true`, lalu rangkai service dan handler. Muat kedua
template dan daftarkan route dengan middleware autentikasi pemilik yang sudah
digunakan aplikasi:

```go
handler.RegisterOrderRoutes(mux, orderHandler, ownerAuthMiddleware)
```

`RegisterOrderRoutes` sengaja mewajibkan middleware dari pemanggil untuk kedua
route (`GET /orders` dan `GET /orders/detail`). Implementasi UC07 tidak
mendefinisikan autentikasi baru. Kerangka saat ini belum menyediakan
`cmd/server/main.go`, middleware autentikasi, atau server file statis, sehingga
pemasangan ke server dan uji browser perlu dilakukan setelah fondasi tersebut
tersedia. Filter daftar memakai `q`, `status`, `from`, dan `to`; rentang tanggal
menyaring berdasarkan tanggal masuk order.
