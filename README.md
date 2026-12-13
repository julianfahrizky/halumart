<div align="center">

# 🛒 HaluMart

**Platform Marketplace Grosir / B2B Parodi Full-Stack dengan Mesin *Append-Only Ledger* Saldo Halu**

![Go](https://img.shields.io/badge/Go-Chi%20%2B%20pgx-00ADD8?style=flat-square&logo=go&logoColor=white)
![Nuxt 3](https://img.shields.io/badge/Nuxt-3-00DC82?style=flat-square&logo=nuxt.js&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=flat-square&logo=redis&logoColor=white)
![WebSocket](https://img.shields.io/badge/Realtime-WebSocket-4B5563?style=flat-square)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker&logoColor=white)

</div>

> **Disclaimer:** Proyek ini adalah **situs simulasi/parodi** untuk tujuan pembelajaran dan pengembangan sistem. Tidak ada transaksi uang nyata, tidak terhubung dengan *payment gateway* asli, tidak ada pengiriman barang fisik, dan **Saldo Halu** tidak memiliki nilai tukar uang nyata.

---

## ✨ Fitur Utama

- **Mesin Saldo Halu (*Append-Only Ledger*):** Pencatatan mutasi saldo yang konsisten, *auditable*, dan mendukung rekonsiliasi harian otomatis.
- **Realtime Seller Chat (WebSocket):** Komunikasi langsung antar pengguna/penjual melalui WebSocket hub di backend (`internal/ws/chat_hub.go`) dan composable `useSellerChatWs.ts` di frontend.
- **Arsitektur Hybrid Nuxt 3:** *Server-Side Rendering* (SSR) untuk halaman katalog publik dan *Single Page Application* (SPA) untuk dasbor *wallet*, *seller*, dan *admin*.
- **Background Worker & Scheduler:** Simulasi pelacakan pengiriman, rekonsiliasi *ledger*, serta pembersihan token/kunci *idempotency* kedaluwarsa secara aman menggunakan `pg_advisory_lock`.
- **Alur E-Commerce Lengkap:** Katalog & pencarian produk, detail produk, keranjang, *checkout*, riwayat & detail pesanan, *wishlist*, alamat pengiriman, notifikasi, serta manajemen toko & admin.
- **Keamanan & Kontrol Akses:** Autentikasi JWT (*access* + *refresh token*), *rate limiting* berbasis Redis, pemisahan peran (*buyer*, *seller*, *super_admin*), moderasi akun/produk, dan perlindungan XSS.

---

## 🏗️ Arsitektur Sistem

```mermaid
flowchart LR
    Client["Browser / Client"] --> Nginx["Nginx (:80)"]
    Nginx -->|"/"| Frontend["Frontend (Nuxt 3)"]
    Nginx -->|"/api/v1"| API["Backend API (Go + Chi)"]
    Nginx -->|"/uploads"| Uploads[("uploads_data")]

    Frontend -.->|"SSR internal"| API
    API --> PG[("PostgreSQL 16")]
    API --> Redis[("Redis 7")]
    API --> Uploads
    Worker["Backend Worker (Go)"] --> PG
    Migrate["golang-migrate"] -->|"One-off"| PG
```

### Layanan di `docker-compose.yml`

| Layanan | Teknologi / Image | Port / Routing | Peran Utama |
| :--- | :--- | :--- | :--- |
| **`nginx`** | `nginx:1.27-alpine` | `:80` (`/`, `/api/v1`, `/uploads`) | *Reverse proxy* utama untuk frontend, API, dan aset unggahan |
| **`frontend`** | Nuxt 3 | Internal | Antarmuka web (SSR katalog publik & SPA dasbor) |
| **`backend-api`** | Go (`cmd/api`) | Internal (`/api/v1`) | HTTP REST API *stateless* + WebSocket chat hub |
| **`backend-worker`** | Go (`cmd/worker`) | Background | *Scheduler* tracking simulasi, rekonsiliasi harian, & *cleanup* |
| **`migrate`** | `migrate/migrate:v4.17.1` | One-off job | Menjalankan migrasi skema SQL berversi |
| **`postgres`** | PostgreSQL 16 (`alpine`) | `:5432` | Penyimpanan data transaksional & *append-only ledger* |
| **`redis`** | Redis 7 (`alpine`) | `:6379` | *Rate limiting* dan *caching* |

---

## 🚀 Cara Menjalankan dengan Docker Compose

### Prasyarat
- [Docker](https://docs.docker.com/get-docker/) & Docker Compose sudah terpasang.

### Langkah Instalasi

1. **Clone repositori dan masuk ke folder proyek:**
   ```bash
   git clone https://github.com/julianfahrizky/halumart.git
   cd halumart
   ```

2. **Siapkan environment (opsional untuk development):**
   `docker-compose.yml` sudah menyertakan nilai *default* untuk lokal. Jika ingin menyesuaikan, buat file `.env` di root proyek dengan variabel berikut:

   | Variabel | Default | Keterangan |
   | :--- | :--- | :--- |
   | `APP_ENV` | `development` | Mode aplikasi (`development` / `production`) |
   | `API_PORT` | `8080` | Port internal HTTP API server |
   | `POSTGRES_USER` | `halumart` | Username PostgreSQL |
   | `POSTGRES_PASSWORD` | `halumart_secret_dev` | Password PostgreSQL |
   | `POSTGRES_DB` | `halumart` | Nama database |
   | `REDIS_ADDR` | `redis:6379` | Alamat Redis |
   | `JWT_ACCESS_SECRET` | *(default dev)* | Secret JWT (wajib diganti di produksi, min. 32 karakter) |
   | `JWT_ACCESS_TTL_MINUTES` | `15` | Masa berlaku access token (menit) |
   | `REFRESH_TOKEN_TTL_DAYS` | `7` | Masa berlaku refresh token (hari) |
   | `ALLOWED_ORIGINS` | `http://localhost,http://localhost:3000` | Daftar origin CORS |
   | `COOKIE_SECURE` | `false` | Aktifkan `true` jika memakai HTTPS |

3. **Build dan jalankan seluruh layanan:**
   ```bash
   docker compose up --build -d
   ```

4. **Akses aplikasi:**
   - **Frontend:** http://localhost
   - **API Health Check:** http://localhost/api/v1/healthz

5. **Perintah berguna lainnya:**
   ```bash
   # Lihat log seluruh layanan
   docker compose logs -f

   # Hentikan layanan
   docker compose down

   # Hentikan layanan dan hapus volume database (reset total)
   docker compose down -v
   ```

---

## 📁 Struktur Direktori

```text
halumart/
├── backend/
│   ├── cmd/
│   │   ├── api/                 # Entry point HTTP API & WebSocket server
│   │   └── worker/              # Entry point background scheduler & reconciler
│   ├── internal/
│   │   ├── config/              # Konfigurasi environment
│   │   ├── domain/              # Struct & model domain
│   │   ├── handler/             # HTTP handler (auth, catalog, cart, order, wallet, seller, admin, chat, upload)
│   │   ├── middleware/          # Auth, RBAC, & middleware
│   │   ├── pkg/                 # Utilitas (JWT, hashing, response)
│   │   ├── repository/          # Layer akses database PostgreSQL (pgx)
│   │   ├── scheduler/           # Worker job & rekonsiliasi ledger
│   │   ├── service/             # Business logic
│   │   └── ws/                  # WebSocket hub untuk seller chat
│   ├── migrations/              # Skema & seed SQL berversi (000001–000003)
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── assets/                  # CSS global
│   ├── composables/             # useApi, useFormat, useSellerChatWs
│   ├── layouts/                 # Layout default & admin
│   ├── middleware/              # Route guard (admin.global.ts)
│   ├── pages/                   # Katalog, produk, cart, orders, wallet, wishlist, notifications, seller (+ chat), admin
│   ├── public/                  # Aset statis & logo
│   ├── stores/                  # Pinia stores (auth, cart, wallet)
│   ├── types/                   # TypeScript API types
│   ├── Dockerfile
│   ├── nuxt.config.ts
│   └── package.json
├── nginx/
│   └── default.conf             # Konfigurasi reverse proxy
├── docker-compose.yml
└── README.md
```

---

## 🗄️ Migrasi Database

Migrasi dijalankan otomatis oleh layanan `migrate` saat `docker compose up`:

| Versi | Deskripsi |
| :--- | :--- |
| `000001_init_schema` | Skema utama tabel user, toko, produk, keranjang, pesanan, *wallet*, & *ledger* |
| `000002_seed_defaults` | Data awal (*seed*) default |
| `000003_seller_chat` | Skema percakapan & pesan *realtime seller chat* |

---

## 🧪 Pengembangan & Pengujian Lokal

```bash
# Backend unit test
cd backend
go test ./...

# Frontend dev server
cd frontend
npm install
npm run dev
```

---

<div align="center">

Dibuat untuk pembelajaran arsitektur full-stack **Go + Nuxt 3 + PostgreSQL + Redis**.

</div>
