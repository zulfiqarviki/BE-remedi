# Toko Mini API

REST API sederhana untuk studi kasus **Toko Mini** menggunakan Go (`net/http`) dan PostgreSQL.

## Fitur & Aturan

- `GET /products` — Menampilkan daftar produk beserta stok saat ini.
- `POST /orders` — Membuat pesanan baru dan mengurangi stok produk. Pesanan yang melebihi stok yang tersedia akan ditolak (`409 Conflict`).
- `GET /orders/{id}` — Menampilkan detail pesanan berdasarkan ID.

## Struktur Proyek

```text
.
├── cmd/
│   └── api/                # Entry point aplikasi (main.go)
├── internal/
│   ├── handler/            # HTTP handler (parsing request & response)
│   ├── service/            # Business logic & validasi aturan stok
│   ├── repository/         # Akses database PostgreSQL
│   └── model/              # Definisi struct model (Product, Order)
├── sql/
│   └── init.sql            # Skema tabel products & orders + data awal
├── docker-compose.yml      # Layanan PostgreSQL lokal
├── .env.example            # Contoh konfigurasi environment
└── go.mod
```

## Prasyarat

- Go 1.22 atau lebih baru
- Docker & Docker Compose

## Cara Menjalankan

### 1. Jalankan PostgreSQL dengan Docker Compose

```bash
docker compose up -d
```

Perintah ini akan membuat container PostgreSQL dan otomatis menjalankan `sql/init.sql` saat pertama kali volume dibuat.

Untuk mereset database ke kondisi awal:

```bash
docker compose down -v
docker compose up -d
```

### 2. Siapkan Environment Variable

Salin `.env.example` menjadi `.env` (opsional, atau ekspor langsung di shell):

```bash
cp .env.example .env
export DATABASE_URL="postgres://postgres:postgres@localhost:5433/toko_mini?sslmode=disable"
export PORT=8080
```

### 3. Jalankan Server API

```bash
go run ./cmd/api
```

## Contoh Pengujian (`curl`)

### Melihat daftar produk

```bash
curl -i http://localhost:8080/products
```

### Membuat pesanan berhasil (`201 Created`)

```bash
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": 1, "quantity": 2}'
```

### Produk tidak ditemukan (`404 Not Found`)

```bash
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": 999, "quantity": 1}'
```

### Stok tidak mencukupi (`409 Conflict`)

```bash
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": 4, "quantity": 5}'
```

### Melihat detail pesanan

```bash
curl -i http://localhost:8080/orders/1
```
