# Pure Go + Next.js + MySQL + JWT HttpOnly Cookie Starter Pack

[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://golang.org)
[![Next.js Version](https://img.shields.io/badge/Next.js-16.2+-black?style=flat-square&logo=next.js&logoColor=white)](https://nextjs.org)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind-v4.0-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![License](https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square)](LICENSE)

*Starter pack* full-stack modern, aman, dan berkinerja tinggi yang menggabungkan kecepatan **Pure Go (tanpa framework external)** untuk Backend API dengan fleksibilitas **Next.js App Router** untuk Frontend, diintegrasikan dengan database **MySQL** dan pengamanan autentikasi **JWT HttpOnly Cookie**.

Cocok digunakan oleh developer tingkat pemula hingga menengah untuk mempercepat rilis aplikasi web siap produksi (*production-ready*).

---

## 📷 Screenshots

| Halaman Utama (Home) | Halaman Login / Register | Halaman Dashboard (Protected) |
| --- | --- | --- |
| ![Home Page Placeholder](https://via.placeholder.com/600x400.png?text=Home+Page+Next.js+%2B+Go) | ![Login Page Placeholder](https://via.placeholder.com/600x400.png?text=Auth+Page+Next.js+%2B+Go) | ![Dashboard Page Placeholder](https://via.placeholder.com/600x400.png?text=Dashboard+Page+Next.js+%2B+Go) |

---

## 🚀 Fitur Utama

- **Zero-Dependency API Router**: Memanfaatkan `net/http` bawaan Go 1.22+ untuk performa maksimal dan efisiensi memori.
- **ORM Terintegrasi**: Menggunakan GORM untuk manipulasi database MySQL yang aman (dilengkapi migrasi skema otomatis).
- **HttpOnly Cookie Authentication**: Autentikasi JWT yang aman dari serangan XSS karena disimpan di cookie bertipe `HttpOnly`.
- **Dockerized Setup**: Dockerfile *multi-stage* (siap produksi) untuk backend dan frontend serta `docker-compose.yml` untuk orkestrasi 1-klik.
- **Security Middlewares**:
  - **IP-Based Rate Limiting**: Proteksi dari brute force (Token Bucket bawaan standard library).
  - **Security Headers**: Perlindungan dasar (XSS, Clickjacking, MIME-sniffing).
  - **Dynamic CORS**: Konfigurasi CORS asal (*origin*) dinamis berbasis environment variable.
  - **Dynamic Cookie security**: Flag `Secure` aktif otomatis saat mode `production`.
- **Developer Tools**: `Makefile` dengan perintah instan untuk automasi build, clean, lint, test, dan run.
- **CI/CD Workflow**: GitHub Actions terkonfigurasi untuk menguji dan membuild backend maupun frontend secara otomatis.

---

## 🛠️ Tech Stack

### Backend
- **Language**: Go (v1.26.4+)
- **Routing**: Native `http.NewServeMux()`
- **Database ORM**: GORM (v1.31+) + MySQL Driver
- **Authentication**: JWT (`github.com/golang-jwt/jwt/v5`)
- **Dotenv Loader**: godotenv (`github.com/joho/godotenv`)

### Frontend
- **Framework**: Next.js App Router (v16.2+)
- **Language**: TypeScript
- **Styling**: Tailwind CSS (v4)
- **State Management**: Zustand (v5.0+)
- **API Fetching**: Native Fetch API dengan `credentials: "include"`

---

## 📂 Struktur Project

```text
golang-nextjs-starter/
├── .github/
│   └── workflows/
│       └── ci.yml             # GitHub Actions CI/CD Pipeline
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go        # Entry point Backend
│   ├── config/
│   │   └── database.go        # Koneksi database & migrasi otomatis GORM
│   ├── controllers/
│   │   ├── auth_controller.go # Logika Login, Register, Logout, Me
│   │   ├── ping_controller.go # Handler uji status backend
│   │   └── user_controller.go # Logika user management
│   ├── middleware/
│   │   ├── cors.go            # Middleware Dynamic CORS
│   │   ├── jwt.go             # Middleware JWT Authentication
│   │   ├── logger.go          # Middleware HTTP Request Logger
│   │   ├── rate_limit.go      # Middleware Token Bucket Rate Limiter
│   │   └── security.go        # Middleware HTTP Security Headers
│   ├── models/
│   │   └── user.go            # GORM Struct Model User
│   ├── utils/
│   │   └── jwt.go             # Helper pembuatan JWT Token
│   ├── .env.example           # File contoh environment backend
│   └── Dockerfile             # Multi-stage build backend Go
├── frontend/
│   ├── app/
│   │   ├── dashboard/         # Halaman Dashboard (Protected Route)
│   │   ├── login/             # Halaman Login
│   │   ├── register/          # Halaman Register
│   │   ├── globals.css        # Setup Tailwind v4
│   │   ├── layout.tsx         # Next.js Root Layout
│   │   └── page.tsx           # Landing Page Starter Pack
│   ├── public/                # Asset gambar dan icon (termasuk go.svg)
│   ├── services/
│   │   ├── api.ts             # Base URL API & Client setup
│   │   └── auth.ts            # Client login/register/logout services
│   ├── stores/
│   │   └── auth-store.ts      # Zustand Auth State
│   ├── .env.example           # File contoh environment frontend
│   └── Dockerfile             # Multi-stage build frontend Next.js
├── docker-compose.yml         # Orkestrasi Docker (MySQL, Backend, Frontend)
├── Makefile                   # Automasi tugas developer
└── README.md                  # Panduan dokumentasi project
```

---

## ⚙️ Environment Variables

### Backend (`/backend/.env`)

| Variable | Default Value | Deskripsi |
| --- | --- | --- |
| `APP_ENV` | `development` | Environment mode (`development` / `production`). Mengontrol enkripsi cookie. |
| `PORT` | `8080` | Port HTTP Server Backend. |
| `FRONTEND_URL` | `http://localhost:3000` | URL dari aplikasi Next.js (digunakan untuk konfigurasi CORS). |
| `DB_HOST` | `localhost` | Host MySQL (`mysql` jika menjalankan dari docker-compose). |
| `DB_PORT` | `3306` | Port MySQL database. |
| `DB_USER` | `root` | Username MySQL. |
| `DB_PASSWORD` | `root` | Password MySQL. |
| `DB_NAME` | `starter_db` | Nama database MySQL. |
| `JWT_SECRET` | `change-me` | Secret Key tanda tangan token JWT (Ganti di produksi!). |

### Frontend (`/frontend/.env`)

| Variable | Default Value | Deskripsi |
| --- | --- | --- |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | URL API Backend yang dapat diakses oleh browser klien. |

---

## 📦 Installation Guide

### Prasyarat
- [Go 1.26](https://go.dev/dl/) terinstall lokal.
- [Node.js 20+](https://nodejs.org) terinstall lokal.
- [Docker & Docker Compose](https://www.docker.com/) terinstall (jika menggunakan Docker).
- MySQL Server berjalan (jika tidak menggunakan Docker).

### 1. Kloning Project
```bash
git clone https://github.com/USERNAME/golang-nextjs-starter.git
cd golang-nextjs-starter
```

### 2. Setup Environment Files
Duplikasi file `.env.example` ke `.env` pada kedua folder:
```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

---

## 🛠️ Development Guide (Local Execution)

Anda dapat menggunakan `Makefile` untuk mempermudah eksekusi project secara paralel maupun parsial.

### Menjalankan MySQL Lokal (Docker)
Jika Anda tidak memiliki server MySQL lokal yang terinstall, jalankan MySQL menggunakan Docker:
```bash
make mysql
```

### Menjalankan Mode Pengembangan (Paralel)
Untuk menjalankan Backend Go dan Frontend Next.js secara bersamaan:
```bash
make dev
```
- API Backend berjalan di: [http://localhost:8080](http://localhost:8080)
- Web Frontend berjalan di: [http://localhost:3000](http://localhost:3000)

### Menjalankan Parsial
- Hanya menjalankan Backend:
  ```bash
  make backend
  ```
- Hanya menjalankan Frontend:
  ```bash
  make frontend
  ```

---

## 🐳 Docker Guide (Production-ready Orchestration)

Untuk menjalankan seluruh service (`mysql`, `backend`, `frontend`) secara lengkap dalam mode produksi menggunakan container:

### 1. Build & Run Containers
```bash
make build
docker compose up -d
```
Docker compose akan otomatis:
1. Memulai database `mysql` dan mengecek kondisinya (*healthcheck*).
2. Membuild image backend, menunggu mysql sehat, lalu memulai `backend` API.
3. Membuild image frontend Next.js (dengan environment URL API tersemat), lalu memulai `frontend`.

### 2. Menghentikan Containers
```bash
make stop
```

### 3. Memantau Logs
```bash
make logs
```

---

## 🔐 Alur Autentikasi (HttpOnly Cookie JWT)

Starter pack ini menggunakan metode penyimpanan token paling aman pada browser yaitu **HttpOnly Cookie**, meminimalkan risiko pencurian token melalui serangan *Cross-Site Scripting (XSS)*.

```mermaid
sequenceDiagram
    participant Browser as Client (Next.js)
    participant Server as Server (Go)
    participant DB as Database (MySQL)

    Browser->>Server: POST /login { email, password }
    Note over Server: Mengambil user dari DB & verifikasi hash bcrypt
    Server->>DB: Ambil user berdasarkan Email
    DB-->>Server: User Data
    Note over Server: Verifikasi Password sukses
    Note over Server: Buat token JWT (userID & exp)
    Server-->>Browser: Set Cookie "access_token" (HttpOnly, Secure, SameSite) & JSON response
    
    Note over Browser: Klien meminta data sensitif
    Browser->>Server: GET /me (Cookie otomatis terkirim)
    Note over Server: JWT Middleware memeriksa validitas cookie token
    Server->>DB: Ambil profil user (UserID dari JWT Claims)
    DB-->>Server: User Data
    Server-->>Browser: HTTP 200 OK { ID, Name, Email }
```

### Kunci Keamanan Implementasi:
- **HttpOnly**: JavaScript sisi klien (`document.cookie`) tidak dapat membaca token.
- **Secure Flag**: Cookie hanya terkirim melalui koneksi HTTPS (aktif otomatis jika `APP_ENV=production`).
- **SameSite=Lax**: Melindungi user dari serangan CSRF dengan membatasi pengiriman cookie lintas origin.

---

## 🔗 API Endpoints

Semua endpoint backend mengembalikan respon berupa data JSON.

| Method | Endpoint | Auth | Request Body (JSON) | Deskripsi |
| --- | --- | --- | --- | --- |
| `GET` | `/ping` | Publik | - | Cek status konektivitas backend |
| `POST` | `/register` | Publik | `{"name", "email", "password"}` | Pendaftaran akun user baru |
| `POST` | `/login` | Publik | `{"email", "password"}` | Autentikasi & Penyematan cookie token JWT |
| `POST` | `/logout` | Publik | - | Menghapus cookie token JWT |
| `GET` | `/me` | JWT | - | Mengambil profile user yang sedang login |
| `GET` | `/users` | Publik | - | Mengambil seluruh daftar user (Uji coba GORM) |
| `POST` | `/users` | Publik | `{"name", "email", "password"}` | Membuat user (Uji coba GORM) |

---

## 🚀 Deployment Notes

### V1 (Sudah Termasuk)
1. **Multi-stage Dockerfile**: Dockerfile Next.js mengeliminasi dependencies development untuk ukuran image minimal. Dockerfile Go memproduksi binary statis yang sangat ringan.
2. **Healthcheck DB**: Backend tidak akan menyala sebelum container database benar-benar siap menerima koneksi TCP.
3. **Dynamic Environment**: Integrasi `.env` ke Go dan Next.js.

### V2 (Rekomendasi Skalabilitas Masa Depan)
- **HTTPS & SSL**: Gunakan Reverse Proxy seperti Nginx atau Caddy untuk memasang sertifikat SSL Let's Encrypt secara gratis.
- **CSRF Token**: Tambahkan CSRF validation double-submit cookie pattern untuk keamanan tambahan jika frontend dideploy di host yang berbeda secara total.
- **Database Migrations Tool**: Gunakan golang-migrate ketimbang GORM AutoMigrate untuk track versi skema database secara manual.
- **Redis Cache**: Integrasikan Redis untuk session store atau caching endpoints berbeban berat.

---

## 📝 License
Project ini dilisensikan di bawah **MIT License** - lihat file [LICENSE](LICENSE) untuk informasi lebih lanjut.
