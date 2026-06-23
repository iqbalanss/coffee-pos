# API Contract: Coffee Shop POS

Dokumen ini mendefinisikan spesifikasi API untuk sistem Point of Sales (POS) Coffee Shop, merujuk pada PRD dan Skema Database yang telah disepakati.

## 1. Base URL & Versioning
Semua request API di-prefix dengan base URL dan versi berikut:
```text
Base URL: https://api.coffeeshop.com/api/v1
```

## 2. Authentication
Aplikasi menggunakan **JSON Web Token (JWT)**. Setiap request ke protected endpoint wajib menyertakan token pada HTTP Header `Authorization`.

```http
Authorization: Bearer <your_jwt_token_here>
```

## 3. Standard Response Format
Sistem menggunakan struktur respons standar untuk menjamin konsistensi di sisi klien (frontend).

### 3.1. Success Response
**Sukses Umum (Object):**
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }
}
```

**Sukses dengan List (Array & Pagination):**
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": [ ... ],
  "meta": {
    "page": 1,
    "limit": 10,
    "total_data": 50,
    "total_pages": 5
  }
}
```

### 3.2. Error Response
**Error Umum:**
```json
{
  "success": false,
  "message": "Resource not found"
}
```

**Error Validasi (422):**
```json
{
  "success": false,
  "message": "Validation failed",
  "errors": {
    "email": "Email format is invalid",
    "password": "Password must be at least 8 characters"
  }
}
```

### 3.3. HTTP Status Codes
HTTP status code yang dipakai secara konsisten:
- **200**: Sukses untuk `GET` dan `PUT`
- **201**: Sukses untuk `POST` (create)
- **400**: Request tidak valid (Bad Request)
- **401**: Tidak ada token atau token expired (Unauthorized)
- **403**: Token valid tapi tidak punya akses (Forbidden)
- **404**: Data tidak ditemukan (Not Found)
- **422**: Validasi gagal (Unprocessable Entity)
- **429**: Terlalu banyak request (Too Many Requests / Rate limit)
- **500**: Server error (Internal Server Error)

---

## 4. Daftar Endpoints

### 4.1. Auth
#### `POST /auth/login`
- **Akses**: Public
- **Request Body**:
  ```json
  {
    "username": "cashier_john",
    "password": "secretpassword"
  }
  ```
- **Success Response** (200 OK):
  ```json
  {
    "success": true,
    "message": "Login successful",
    "data": {
      "token": "eyJhbGciOi...",
      "user": {
        "id": "uuid-v4",
        "role": "CASHIER",
        "username": "cashier_john",
        "full_name": "John Doe"
      }
    }
  }
  ```
- **Error**: `401 Unauthorized` (Invalid credentials), `403 Forbidden` (User is_active=false).

---

### 4.2. Categories
#### `GET /categories`
- **Akses**: Owner, Cashier
- **Response**: Array of categories.

#### `POST /categories`
- **Akses**: Owner
- **Request Body**:
  ```json
  {
    "name": "Coffee"
  }
  ```
- **Success Response** (201 Created): Mengembalikan data kategori.

#### `PUT /categories/:id`
- **Akses**: Owner
- **Request**: Update name.

#### `DELETE /categories/:id`
- **Akses**: Owner
- **Success Response** (200 OK): Soft delete kategori.
- **Error**: `404 Not Found`.

---

### 4.3. Products
#### `GET /products`
- **Akses**: Owner, Cashier
- **Query Params**: `?category_id=...&status=ACTIVE`

#### `POST /products`
- **Akses**: Owner
- **Request Body**:
  ```json
  {
    "category_id": "uuid-v4",
    "name": "Caffe Latte",
    "sku": "CF-LAT-01",
    "description": "Latte dingin",
    "price": 2500000, 
    "image_url": "https://img.url",
    "status": "ACTIVE"
  }
  ```
*(Catatan: Harga dalam sen)*

#### `PUT /products/:id`
- **Akses**: Owner
- **Request**: Update detail produk.

#### `PATCH /products/:id/status`
- **Akses**: Owner
- **Request Body**: `{"status": "INACTIVE"}`

#### `DELETE /products/:id`
- **Akses**: Owner
- **Success Response**: Soft delete produk.

---

### 4.4. Stock
#### `GET /stock-movements`
- **Akses**: Owner
- **Query Params**: `?product_id=...&start_date=...&end_date=...`
- **Response**: Array of stock movements (Stock Card).

#### `POST /stock-movements`
- **Akses**: Owner
- **Fungsi**: Penyesuaian stok manual (Stock In / Stock Out).
- **Request Body**:
  ```json
  {
    "product_id": "uuid-v4",
    "type": "IN",
    "quantity": 50,
    "reason": "Restock supplier"
  }
  ```
- **Success Response** (201 Created):
  - Sistem otomatis meng-update nilai `stock` di tabel `products`.

---

### 4.5. Tables
#### `GET /tables`
- **Akses**: Owner, Cashier

#### `POST /tables`
- **Akses**: Owner
- **Request Body**: `{"name": "Meja 1"}`

#### `PUT /tables/:id`
- **Akses**: Owner
- **Request Body**: `{"name": "Meja 1A"}`

#### `PATCH /tables/:id/status`
- **Akses**: Owner
- **Request Body**: `{"status": "INACTIVE"}`

#### `DELETE /tables/:id`
- **Akses**: Owner

---

### 4.6. Users / Cashier Management
#### `GET /users`
- **Akses**: Owner
- **Query Params**: `?role=CASHIER`

#### `POST /users`
- **Akses**: Owner
- **Request Body**:
  ```json
  {
    "role": "CASHIER",
    "username": "cashier_jane",
    "email": "jane@coffeeshop.com",
    "full_name": "Jane Smith",
    "password": "securepassword"
  }
  ```

#### `PATCH /users/:id/reset-password`
- **Akses**: Owner
- **Request Body**: `{"new_password": "newpassword123"}`

#### `PATCH /users/:id/status`
- **Akses**: Owner
- **Request Body**: `{"is_active": false}` (Blokir akses)

---

### 4.7. Promos
#### `GET /promos`
- **Akses**: Owner, Cashier
- **Query Params**: `?status=ACTIVE`

#### `POST /promos`
- **Akses**: Owner
- **Request Body**:
  ```json
  {
    "name": "Diskon Akhir Tahun",
    "type": "PERCENTAGE",
    "value": 15,
    "start_date": "2026-12-01T00:00:00Z",
    "end_date": "2026-12-31T23:59:59Z"
  }
  ```

#### `PUT /promos/:id`
- **Akses**: Owner

#### `PATCH /promos/:id/status`
- **Akses**: Owner
- **Request Body**: `{"status": "INACTIVE"}` (Force stop promo)

#### `DELETE /promos/:id`
- **Akses**: Owner

---

### 4.8. Reports
#### `GET /reports/dashboard`
- **Akses**: Owner
- **Query Params**: `?start_date=...&end_date=...`
- **Success Response** (200 OK):
  ```json
  {
    "success": true,
    "data": {
      "total_revenue": 1500000000,
      "total_transactions": 350,
      "top_products": [
        {"product_name": "Caffe Latte", "quantity_sold": 150}
      ],
      "cashier_performance": [
        {"cashier_name": "John Doe", "transactions": 200, "revenue": 800000000}
      ]
    }
  }
  ```

#### `GET /reports/export`
- **Akses**: Owner
- **Query Params**: `?start_date=...&end_date=...`
- **Response**: Mengembalikan file CSV mentah (Header: `Content-Type: text/csv`).

---

### 4.9. Shifts
#### `POST /shifts/open`
- **Akses**: Cashier
- **Request Body**:
  ```json
  {
    "starting_cash": 50000000
  }
  ```
*(Kasir input Rp 500.000 sebagai petty cash)*
- **Error**: `400 Bad Request` (Jika kasir sudah punya shift terbuka).

#### `GET /shifts/current`
- **Akses**: Cashier
- **Fungsi**: Mendapatkan status shift kasir yang login saat ini.

#### `POST /shifts/close`
- **Akses**: Cashier
- **Request Body**: Empty
- **Success Response** (200 OK):
  ```json
  {
    "success": true,
    "data": {
      "shift_id": "uuid-v4",
      "starting_cash": 50000000,
      "total_sales": 150000000,
      "expected_ending_cash": 200000000
    }
  }
  ```

---

### 4.10. Orders
#### `POST /orders`
- **Akses**: Cashier
- **Fungsi**: Membuat pesanan baru.
- **Request Body**:
  ```json
  {
    "table_id": "uuid-v4", 
    "promo_id": "uuid-v4", 
    "payment_method": "CASH", 
    "items": [
      {
        "product_id": "uuid-v4",
        "quantity": 2
      }
    ]
  }
  ```
- **Business Rule Validations**: 
  - Token JWT otomatis men-supply `cashier_id`.
  - Backend mengecek shift aktif kasir.
  - Backend mengecek stok mencukupi (HTTP 422 jika stok kurang).
  - Backend menghitung harga subtotal, promo, dan grand_total.
- **Success Response** (201 Created): Mengembalikan Order ID.

#### `GET /orders`
- **Akses**: Cashier
- **Fungsi**: Melihat riwayat transaksi (hanya pada shift yang aktif hari ini).
- **Response**: Array of orders.

#### `GET /orders/:id`
- **Akses**: Cashier
- **Response**: Detail transaksi lengkap beserta array items.

---

### 4.11. Payments
#### `POST /payments/checkout/:order_id`
- **Akses**: Cashier
- **Fungsi**: Menginisiasi pembayaran non-tunai (Midtrans). Order tidak bisa diubah lagi setelah ini dipanggil.
- **Success Response** (200 OK):
  ```json
  {
    "success": true,
    "data": {
      "midtrans_order_id": "ORDER-12345",
      "snap_token": "midtrans-snap-token-xyz123",
      "redirect_url": "https://app.midtrans.com/snap/v2/vtweb/xyz123"
    }
  }
  ```

#### `POST /payments/webhook`
- **Akses**: Public (Dipanggil oleh Server Midtrans)
- **Request Body**: Standar payload Midtrans Webhook Notification.
  ```json
  {
    "order_id": "ORDER-12345",
    "transaction_status": "settlement",
    "fraud_status": "accept",
    "gross_amount": "15000.00"
  }
  ```
- **Business Logic**: 
  - Verifikasi signature Midtrans.
  - Jika status `settlement` (Paid), ubah status `orders` jadi `PAID` dan update `payments`.
  - Kurangi stok barang (`products.stock`) sesuai `order_items` dan insert ke `stock_movements`.
- **Success Response**: `200 OK` (Standar keharusan untuk acknowledgement webhook Midtrans).
