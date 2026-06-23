# Database Schema: Coffee Shop POS

## 1. Daftar Tabel
- **users**: Menyimpan data pengguna sistem (Owner dan Cashier) beserta otorisasi perannya.
- **categories**: Menyimpan klasifikasi dari produk (misal: Coffee, Non-Coffee, Pastry).
- **products**: Menyimpan daftar menu yang dijual, termasuk harga dan kuantitas stok terkini.
- **stock_movements**: Mencatat riwayat mutasi stok (masuk/keluar) per produk untuk *audit trail* (Stock Card).
- **tables**: Menyimpan data meja yang tersedia untuk melayani pesanan *dine-in*.
- **promos**: Menyimpan data promosi dan diskon yang dapat diterapkan pada transaksi.
- **shifts**: Menyimpan log sesi kerja kasir, termasuk pencatatan uang modal kas dan penerimaan tunai.
- **orders**: Menyimpan data induk pesanan dari pelanggan.
- **order_items**: Menyimpan detail produk apa saja yang dibeli pada sebuah pesanan (order details).

## 2. Struktur Tabel

### 2.1. users
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| role | ENUM | NOT NULL | 'OWNER' atau 'CASHIER' |
| username | VARCHAR(50) | UNIQUE, NOT NULL | Username untuk login |
| email | VARCHAR(100) | UNIQUE, NOT NULL | Email pengguna |
| full_name | VARCHAR(100) | NOT NULL | Nama lengkap pengguna |
| password_hash | VARCHAR(255)| NOT NULL | Hash password dari algoritma spt bcrypt |
| is_active | BOOLEAN | DEFAULT TRUE | Status aktif |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |
| deleted_at | TIMESTAMP | NULL | Soft delete flag |

### 2.2. categories
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| name | VARCHAR(100) | UNIQUE, NOT NULL | Nama kategori (cth: Coffee) |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |
| deleted_at | TIMESTAMP | NULL | Soft delete flag |

### 2.3. products
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| category_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel categories |
| name | VARCHAR(100) | NOT NULL | Nama produk |
| sku | VARCHAR(50) | UNIQUE, NOT NULL | Stock Keeping Unit / Kode unik barang |
| description | TEXT | NULL | Penjelasan produk |
| price | BIGINT | NOT NULL | Harga dalam satuan sen (rupiah terkecil) |
| image_url | VARCHAR(255)| NULL | URL foto produk |
| status | ENUM | NOT NULL DEFAULT 'ACTIVE'| 'ACTIVE' atau 'INACTIVE' |
| stock | INT | NOT NULL DEFAULT 0 | Sisa kuantitas stok terkini |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |
| deleted_at | TIMESTAMP | NULL | Soft delete flag |

### 2.4. stock_movements
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| product_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel products |
| created_by | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel users (siapa yang trigger) |
| type | ENUM | NOT NULL | 'IN' atau 'OUT' |
| quantity | INT | NOT NULL | Jumlah item yang ditambahkan / dikurangkan |
| reason | VARCHAR(255)| NOT NULL | Alasan mutasi (misal: "Manual Penyesuaian", "Terjual") |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |

*(Tabel audit trail tidak menggunakan soft delete karena mutasi bersifat final)*

### 2.5. tables
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| name | VARCHAR(50) | NOT NULL | Nama atau nomor meja (misal: "Meja 12") |
| status | ENUM | NOT NULL DEFAULT 'ACTIVE'| 'ACTIVE' atau 'INACTIVE' |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |
| deleted_at | TIMESTAMP | NULL | Soft delete flag |

### 2.6. promos
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| name | VARCHAR(100) | NOT NULL | Nama promo (misal: "Diskon Akhir Tahun") |
| type | ENUM | NOT NULL | 'PERCENTAGE' atau 'FIXED' |
| value | BIGINT | NOT NULL | Persentase (10=10%) atau nominal uang dalam sen |
| start_date | DATETIME | NOT NULL | Kapan promo mulai berlaku |
| end_date | DATETIME | NOT NULL | Kapan promo kedaluwarsa |
| status | ENUM | NOT NULL DEFAULT 'ACTIVE'| 'ACTIVE' atau 'INACTIVE' |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |
| deleted_at | TIMESTAMP | NULL | Soft delete flag |

### 2.7. shifts
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| cashier_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel users (Kasir yang bertugas) |
| start_time | TIMESTAMP | NOT NULL | Waktu shift dibuka |
| end_time | TIMESTAMP | NULL | Waktu shift ditutup |
| starting_cash | BIGINT | NOT NULL | Modal awal/petty cash dalam laci (satuan sen) |
| total_sales | BIGINT | NOT NULL DEFAULT 0 | Akumulasi total penjualan dalam shift ini (satuan sen) |
| expected_ending_cash | BIGINT | NOT NULL DEFAULT 0 | starting_cash + total_sales (satuan sen) |
| status | ENUM | NOT NULL DEFAULT 'OPEN'| 'OPEN' atau 'CLOSED' |
| opened_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu shift dibuka |
| closed_at | TIMESTAMP | NULL | Waktu shift ditutup |

### 2.8. orders
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| shift_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel shifts (Keterkaitan dengan shift yg buka) |
| cashier_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel users |
| table_id | VARCHAR(36) | NULL, FOREIGN KEY | FK ke tabel tables, NULL jika pesanan Takeaway |
| promo_id | VARCHAR(36) | NULL, FOREIGN KEY | FK ke tabel promos jika ada diskon, NULL jika tak ada |
| subtotal | BIGINT | NOT NULL | Subtotal harga semua item dalam sen |
| discount_amount | BIGINT | NOT NULL DEFAULT 0 | Nominal potongan diskon dalam sen |
| grand_total | BIGINT | NOT NULL | subtotal - discount_amount (dalam sen) |
| payment_method | ENUM | NULL | 'CASH' atau 'NON_CASH' (Bisa NULL jika PENDING) |
| status | ENUM | NOT NULL DEFAULT 'PENDING'| 'PENDING', 'PAID', 'FAILED', 'CANCELED' |
| midtrans_order_id | VARCHAR(100) | NULL | Unique ID transaksi Midtrans |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |
| deleted_at | TIMESTAMP | NULL | Soft delete flag |

### 2.9. order_items
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| order_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel orders |
| product_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel products |
| quantity | INT | NOT NULL | Jumlah kuantitas barang yang dipesan |
| price | BIGINT | NOT NULL | harga saat transaksi, bukan harga sekarang |
| subtotal | BIGINT | NOT NULL | quantity * price (dalam sen) |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |

### 2.10. payments
| nama_kolom | tipe_data | constraint | keterangan |
| --- | --- | --- | --- |
| id | VARCHAR(36) | PRIMARY KEY | UUID v4 |
| order_id | VARCHAR(36) | NOT NULL, FOREIGN KEY | FK ke tabel orders |
| midtrans_order_id | VARCHAR(100) | NOT NULL | Unique ID transaksi Midtrans |
| midtrans_transaction_id | VARCHAR(100) | NULL | Unique ID transaksi Midtrans |
| status | ENUM('pending','paid','failed','expired') | NOT NULL | Status transaksi Midtrans |
| amount | BIGINT | NOT NULL | Jumlah pembayaran dalam sen |
| payment_type | VARCHAR(50) | NULL | Metode pembayaran (misal: 'BANK_TRANSFER') |
| raw_notification | JSON | NULL | Notifikasi mentah dari Midtrans |
| paid_at | TIMESTAMP | NULL | Waktu pembayaran berhasil |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Waktu pembuatan record |
| updated_at | TIMESTAMP | ON UPDATE CURRENT_TIMESTAMP | Waktu update terakhir |

## 3. Relasi Antar Tabel (Foreign Keys)
- `[users.id] → [orders.cashier_id]` | Kasir yang menangani pesanan
- `[users.id] → [shifts.cashier_id]` | Kasir yang bertugas pada shift
- `[users.id] → [stock_movements.created_by]` | User yang memicu mutasi stok
- `[categories.id] → [products.category_id]` | Kategori dari suatu produk
- `[products.id] → [order_items.product_id]` | Produk yang dibeli dalam pesanan
- `[products.id] → [stock_movements.product_id]` | Produk yang mengalami mutasi stok
- `[orders.id] → [order_items.order_id]` | Induk pesanan dari detail item
- `[orders.id] → [payments.order_id]` | Induk pesanan dari pembayaran
- `[shifts.id] → [orders.shift_id]` | Shift di mana pesanan dibuat
- `[tables.id] → [orders.table_id]` | Meja tempat pesanan dilakukan
- `[promos.id] → [orders.promo_id]` | Promo yang diterapkan pada pesanan

*(Catatan: Dalam penerapan soft delete, foreign key `ON DELETE CASCADE` biasanya tidak direkomendasikan karena kita hanya menggunakan flag `deleted_at`, bukan delete fisik query. Integritas data akan di-handle via kode Go backend).*

## 4. Keputusan Desain yang Penting

1. **Primary Key UUID v4 (`VARCHAR(36)`)**:
   - Memenuhi kebutuhan keamanan di mana ID tidak terprediksi karena bukan *auto-increment sequential ID*. Ini menjamin kerahasiaan URL atau ID transaksi.
   - Sangat aman untuk distributed system atau horizontal scaling bila diperlukan di masa datang.
   - UUID bisa di-generate di layer kode aplikasi (Go) maupun di level database.

2. **Penyimpanan Uang Menggunakan `BIGINT` (Satuan Sen)**:
   - Data keuangan sangat rentan terhadap eror presisi pada proses aritmatika tipe `DECIMAL` maupun `FLOAT`. Dengan mengonversinya ke integer terkecil (sen), perhitungan di level CPU menjadi *integer math* yang solid dan 100% akurat. Contohnya: Rp 50.000,00 akan di-store sebagai `5000000`.

3. **Snapshot Harga `price`**:
   - Di dalam tabel `order_items`, terdapat kolom yang menyimpan harga saat pesanan dibuat. Ini krusial karena jika suatu saat Owner menaikkan/menurunkan harga suatu produk di master tabel `products`, laporan rekap harga penjualan pesanan yang sudah lampau tetap aman dan nominalnya tidak akan berubah.

4. **Tabel Denormalisasi Stok `products.stock` vs `stock_movements`**:
   - Idealnya nilai kuantitas inventarisasi dihitung real-time berdasarkan `SUM` dari log tabel `stock_movements`. Namun karena kasir sangat sering membaca stok saat proses order, tabel `products` ditambahkan field *cache* berupa kolom `stock` (denormalisasi) untuk alasan performa (lebih cepat daripada nge-JOIN saat *read request*). Setiap ada baris baru ter-insert di `stock_movements`, kolom `stock` ini harus ikut di-update (lewat code backend / database trigger).

5. **Isolasi Shift Melalui Foreign Key `shift_id`**:
   - Tabel `orders` secara wajib berelasi dengan `shifts` dan `users` sekaligus. Ini untuk men-enforce *business rule* yang mengharuskan setiap pesanan hanya dapat terjadi jika ada sesi shift yang terbuka.

6. **Logika Soft Delete (`deleted_at`)**:
   - Menghindari query `DELETE FROM` pada semua entitas referensial, melainkan memakai query `UPDATE table SET deleted_at = NOW()`. Desain ini menjamin laporan historis pada tabel `orders` tidak akan rusak meski sebuah produk, meja, promo, kategori, atau bahkan akun user dihapus.
