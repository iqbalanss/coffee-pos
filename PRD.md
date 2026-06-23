# Product Requirements Document (PRD): Coffee Shop Point of Sales

## 1. Deskripsi Produk
Sistem Point of Sales (POS) ini dirancang khusus untuk operasional coffee shop skala menengah. Sistem ini berfungsi untuk memfasilitasi pencatatan transaksi penjualan harian, manajemen inventaris produk, pengelolaan kasir, serta pelaporan keuangan dasar. Dibangun dengan backend menggunakan **Go** dan database **MySQL** untuk memastikan performa yang cepat, reliabel, dan skalabel. Sistem ini juga terintegrasi dengan **Midtrans Snap** untuk mempermudah proses pembayaran digital (cashless). Target pengguna utama dari sistem ini adalah pemilik coffee shop (Owner) dan kasir (Cashier).

## 2. User Roles
Sistem ini memfasilitasi dua peran utama dengan tingkat otorisasi yang berbeda:
*   **Owner**: Administrator utama yang memiliki hak akses penuh terhadap seluruh modul sistem. Owner bertanggung jawab mengatur master data (produk, kategori, meja, user, promo) serta memantau kinerja bisnis melalui dashboard laporan.
*   **Cashier**: Pengguna operasional yang bertugas melayani pelanggan. Aksesnya dibatasi pada fitur manajemen shift, pembuatan transaksi pesanan, pemrosesan pembayaran, dan melihat riwayat transaksi pada shift yang sedang ia jalankan.

## 3. Fitur Owner

### 3.1. Manajemen Kategori Produk
*   **Deskripsi**: Modul untuk mengelola pengelompokan produk (misal: Coffee, Non-Coffee, Pastry, Add-ons).
*   **Acceptance Criteria**:
    *   Owner dapat membuat kategori baru dengan nama yang unik.
    *   Owner dapat mengubah nama kategori yang sudah ada.
    *   Owner dapat menghapus kategori (secara soft delete). Kategori yang terhapus tidak akan muncul lagi di menu kasir, namun data transaksi historis yang menggunakan kategori tersebut tetap valid.

### 3.2. Manajemen Produk
*   **Deskripsi**: Modul untuk mengelola item menu yang dijual beserta detail harganya.
*   **Acceptance Criteria**:
    *   Owner dapat menambah produk baru dengan atribut: Nama, Foto, Harga, SKU, Deskripsi, dan Kategori.
    *   Owner dapat mengubah detail produk (update).
    *   Owner dapat mengubah status produk menjadi "Aktif" atau "Nonaktif". Produk nonaktif tidak dapat ditambahkan ke pesanan oleh kasir.
    *   Owner dapat menghapus produk (soft delete).

### 3.3. Manajemen Stok
*   **Deskripsi**: Modul untuk memantau ketersediaan barang dan melacak mutasi stok.
*   **Acceptance Criteria**:
    *   Owner dapat melihat jumlah stok terkini (current stock) dari setiap produk.
    *   Owner dapat melakukan penyesuaian stok manual (Stock In / Stock Out) dengan wajib menyertakan alasan (misal: "Barang rusak", "Restock supplier").
    *   Sistem memiliki halaman riwayat pergerakan stok (Stock Card) yang menampilkan log in/out setiap produk beserta timestamp dan referensinya (contoh referensi: ID Transaksi Penjualan atau Penyesuaian Manual).

### 3.4. Manajemen Meja
*   **Deskripsi**: Modul pengelolaan titik layanan (dine-in table) di area coffee shop.
*   **Acceptance Criteria**:
    *   Owner dapat menambahkan meja baru beserta nomor/nama meja.
    *   Owner dapat mengubah nomor/nama meja atau menghapus meja.
    *   Owner dapat menonaktifkan meja tertentu (misalnya sedang rusak/dibersihkan).

### 3.5. Manajemen User Cashier
*   **Deskripsi**: Modul pembuatan dan pengelolaan kredensial pegawai (kasir).
*   **Acceptance Criteria**:
    *   Owner dapat membuat akun kasir baru dengan input Username, Email, Nama Lengkap, dan Password.
    *   Owner dapat mereset password akun kasir.
    *   Owner dapat menonaktifkan/mengaktifkan akun kasir (blokir akses login).

### 3.6. Manajemen Promo dan Diskon
*   **Deskripsi**: Pengaturan program promosi untuk meningkatkan penjualan.
*   **Acceptance Criteria**:
    *   Owner dapat membuat promo baru berbasis persentase (misal: Diskon 15%) atau nominal tetap (misal: Potongan Rp 10.000).
    *   Owner dapat menetapkan periode validitas promo (Tanggal Mulai dan Tanggal Berakhir).
    *   Owner dapat menghentikan promo lebih awal secara manual (force inactive).

### 3.7. Dashboard Laporan
*   **Deskripsi**: Halaman ringkasan eksekutif untuk memantau performa penjualan.
*   **Acceptance Criteria**:
    *   Sistem menampilkan grafik/angka total pendapatan (revenue) harian, mingguan, dan bulanan.
    *   Sistem menampilkan daftar "Top 5 Produk Terlaris" berdasarkan kuantitas penjualan dalam periode tertentu.
    *   Sistem menampilkan rekap jumlah transaksi dan total revenue yang dihasilkan oleh masing-masing kasir (kinerja kasir).

### 3.8. Export Laporan CSV
*   **Deskripsi**: Fitur pengunduhan data mentah untuk kebutuhan rekonsiliasi atau akuntansi eksternal.
*   **Acceptance Criteria**:
    *   Owner dapat memfilter rentang tanggal laporan.
    *   Owner dapat mengunduh daftar transaksi pada rentang waktu tersebut ke dalam format file `.csv`.

## 4. Fitur Cashier

### 4.1. Manajemen Shift
*   **Deskripsi**: Sistem kontrol sesi kerja kasir beserta aliran uang kasir.
*   **Acceptance Criteria**:
    *   Setelah login, kasir diwajibkan mengisi form "Buka Shift" dengan memasukkan nominal modal kas awal (petty cash di laci). Kasir tidak bisa mengakses halaman transaksi sebelum shift dibuka.
    *   Di akhir jam kerja, kasir menekan tombol "Tutup Shift".
    *   Saat tutup shift, sistem akan menampilkan rekapitulasi: Saldo Awal, Total Penerimaan Tunai, dan Saldo Akhir yang Seharusnya Ada di laci.

### 4.2. Buat Transaksi Baru
*   **Deskripsi**: Antarmuka utama (Point of Sales) untuk menerima pesanan pelanggan.
*   **Acceptance Criteria**:
    *   Kasir dapat memilih pesanan ini untuk meja nomor berapa (Dine-in) atau Takeaway.
    *   Kasir dapat mencari dan memilih produk aktif untuk dimasukkan ke keranjang belanja (cart).
    *   Kasir dapat menambah atau mengurangi kuantitas item di keranjang.
    *   Sistem menghitung subtotal secara real-time berdasarkan isi keranjang.

### 4.3. Apply Promo
*   **Deskripsi**: Penerapan diskon pada pesanan pelanggan.
*   **Acceptance Criteria**:
    *   Kasir dapat memilih dan menerapkan satu kode/nama promo yang statusnya sedang aktif.
    *   Sistem otomatis menghitung dan mengurangi Grand Total transaksi sesuai dengan aturan promo yang dipilih.

### 4.4. Checkout dengan Midtrans Snap
*   **Deskripsi**: Integrasi gerbang pembayaran (Payment Gateway) untuk memfasilitasi transaksi non-tunai seperti QRIS, E-Wallet, atau Virtual Account.
*   **Acceptance Criteria**:
    *   Saat kasir mengonfirmasi pesanan dengan metode pembayaran non-tunai, sistem di backend memanggil API Midtrans untuk mendapatkan Snap Token.
    *   Frontend (aplikasi POS) menampilkan halaman pop-up/overlay Midtrans Snap agar pelanggan bisa melakukan scan QRIS/memilih channel pembayaran.
    *   Setelah pelanggan membayar, webhook Midtrans (callback) mengirim konfirmasi ke backend, dan status transaksi otomatis berubah menjadi "Paid".

### 4.5. Riwayat Transaksi Shift Ini
*   **Deskripsi**: Visibilitas riwayat pekerjaan kasir yang bersangkutan.
*   **Acceptance Criteria**:
    *   Kasir dapat melihat daftar seluruh transaksi yang ia buat *hanya* pada shift yang sedang berjalan saat itu.
    *   Kasir dapat melihat status tiap transaksi (Pending, Paid, Failed).

## 5. Business Rules
*   **Validasi Stok (Stock Constraint)**: Transaksi tidak dapat diproses (checkout/bayar) apabila kuantitas salah satu barang di keranjang melebihi stok yang tercatat di database pada saat itu.
*   **Pengurangan Stok**: Stok produk baru akan berkurang (otomatis tercatat di riwayat mutasi sebagai pengurang) **hanya setelah webhook Midtrans confirmed diterima** dan status pembayaran menjadi "Paid" (berhasil).
*   **Wajib Buka Shift**: Cashier diwajibkan untuk **membuka shift** terlebih dahulu sebelum bisa membuat transaksi baru. Transaksi tidak dapat dilakukan di luar shift yang aktif.
*   **Satu Promo Per Transaksi**: Satu transaksi **hanya bisa menggunakan satu promo**. Aturan promo bersifat *mutually exclusive* (tidak bisa ditumpuk).
*   **Kunci Order Setelah Checkout**: Order yang **sudah masuk proses checkout** (misal: token Midtrans sudah digenerate) tidak bisa diubah lagi itemnya. Kasir harus membatalkan (cancel) order tersebut jika ada perubahan, dan membuat order baru.
*   **Data Integrity (Soft Delete)**: Entitas data krusial seperti Produk, Kategori, Transaksi, dan User tidak akan pernah dihapus secara permanen (`DELETE` query) dari sistem. Data tersebut hanya akan ditandai dengan field `deleted_at`, untuk menjaga keutuhan laporan historis.
*   **Isolasi Shift & Transaksi**: Setiap transaksi yang terjadi dicatat secara permanen dengan ID Kasir yang membuat dan ID Shift yang sedang berjalan.
*   **Pemisahan Akses (Access Control List)**: Kasir dilarang keras dapat mengakses menu manajemen produk/stok, memodifikasi promo, dan melihat dashboard analitik. Akses mereka ketat terbatas pada rute operasional.

## 6. Out of Scope
Fitur-fitur berikut disepakati **TIDAK** termasuk dalam lingkup pengembangan untuk rilis versi pertama ini:
*   Frontend — kelas ini fokus ke backend
*   Manajemen karyawan selain user cashier
*   Integrasi hardware printer kasir (Bluetooth/USB Thermal Printer) untuk pencetakan struk fisik.
*   Manajemen bahan baku/resep (Raw Material Inventory & Recipe/BOM management).
*   Sistem keanggotaan pelanggan dan poin loyalitas (CRM / Membership / Point Reward).
*   Fitur *Split Bill* (pembayaran terpisah untuk satu nota pemesanan pada meja yang sama).
*   Aplikasi pemesanan mandiri oleh pelanggan (Self-order melalui Mobile App atau QR di meja).
*   Dukungan banyak cabang (Multi-outlet / Franchise management). Versi ini dirancang untuk satu lokasi toko.
