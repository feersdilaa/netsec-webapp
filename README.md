# OIDC Relying Party Showcase (Keycloak & Ory Hydra)

Repositori ini adalah contoh pengimplementasian autentikasi **OpenID Connect (OIDC)** dalam sebuah aplikasi Web (*Relying Party*). Proyek ini memungkinkan perbandingan langsung (A/B testing) antara dua penyedia identitas (Identity Provider / OIDC Server) populer: **Keycloak** dan **Ory Hydra**.

Aplikasi ini menggunakan **Go (Echo Framework)** di sisi Backend untuk memproses OAuth2 Authorization Code flow dan memverifikasi ID Token, serta **Vue.js** di sisi Frontend untuk merender antarmuka pengguna (UI).

---

## 🏗️ Struktur Proyek

```text
oidc-client/
├── backend/       # Layanan OIDC Relying Party (Go Echo) di Port 8081
├── frontend/      # UI Web App (Vue.js + Vite) di Port 5173
├── keycloak/      # Konfigurasi IDP Keycloak (Docker Compose) di Port 8080
├── ory-hydra/     # Konfigurasi OIDC Server Ory Hydra & Consent Node (Docker Compose) di Port 4444/3000
├── .env           # File konfigurasi utama untuk Credentials dan Endpoint OIDC
└── rules.md       # Peraturan penulisan kode sumber dalam repositori ini
```

---

## ⚙️ Prasyarat

Sebelum mencoba proyek ini secara lokal, pastikan enviornment lokal kamu memiliki:
- **Docker & Docker Compose** (Untuk menjalankan Keycloak dan/atau Ory Hydra)
- **Golang (Go)** versi 1.20+ (Untuk me-run Backend)
- **Node.js** v18+ & **npm** (Untuk me-run Frontend Vue.js)

---

## 🚀 Cara Menjalankan Aplikasi

Secara garis besar, kamu memerlukan **3 komponen berjalan** pada saat bersamaan: Frontend, Backend, dan (salah satu dari) OIDC Provider.

### 1️⃣ Pilih & Jalankan OIDC Provider

Kamu hanya perlu menyalakan **salah satu** provider pada waktu yang bersamaan. Pastikan *port* di environment kamu terbebas sebelum menjalankan layanan Docker.

#### 👉 Opsi A: Menjalankan Keycloak
Keycloak adalah full-featured Identity Provider yang memuat User Management serta Login UI bawaan.
1. Buka terminal dan masuk ke folder `keycloak/`:
   ```bash
   cd keycloak
   ```
2. Nyalakan layanan melalui Docker:
   ```bash
   docker compose up -d
   ```
3. Keycloak sekarang dapat diakses di `http://localhost:8080`.
   *(Username admin bawaan: `admin`, password: `admin`)*

#### 👉 Opsi B: Menjalankan Ory Hydra
Ory Hydra berfokus sebagai OAuth2/OIDC provider murni, dan memanfaatkan node-consent-app terlampir sebagai tempat User memvalidasi Login. 
1. Buka terminal dan masuk ke folder `ory-hydra/`:
   ```bash
   cd ory-hydra
   ```
2. Nyalakan layanan (termasuk Hydra, Migrate, dan Consent app) melalui Docker:
   ```bash
   docker compose up -d
   ```
3. Daftarkan dan buat `client_id` untuk OIDC client pada hydra. Menjalankan *script* bash  `run.sh` yang tersedia untuk langsung mendaftar:
   ```bash
   ./run.sh
   # (Atau kamu dapat menjalankan command di bawah secara manual:)
   # docker compose exec hydra hydra create client --endpoint http://127.0.0.1:4445/ --grant-type authorization_code,refresh_token --response-type code,id_token --scope openid,offline --redirect-uri http://localhost:8081/api/auth/callback
   ```
   > **Note:** Copy `client_id` dan `client_secret` yang dihasilkan untuk digunakan pada file `.env`.

---

### 2️⃣ Konfigurasi Environment (`.env`)

Aplikasi dikonfigurasi menggunakan berkas `.env` yang berada di direktori *root*. Buat `oidc-client/.env` dengan menyalin format `.env.example` ke dalam `.env`. 

Aktifkan blok konfigurasi berdasarkan *provider* yang sedang kamu jalankan (baik Keycloak maupun Hydra) dengan melakukan *comment/uncomment* pada baris yang sesuai di dalam file `.env`.

> ⚠️ Jangan lupa sesuaikan nilai `OIDC_CLIENT_ID` dan `OIDC_CLIENT_SECRET` apabila kamu melakukan build ulang pada platform provider.

---

### 3️⃣ Jalankan Go Backend

Backend ini menangani flow otorisasi `state` & `nonce`, mem-validasi ID Token, dan menyajikannya via API ke klien SPA kita.
1. Buka tab terminal baru dan navigasikan ke `backend/`:
   ```bash
   cd backend
   ```
2. Unduh dependensinya (jika baru pertama kali):
   ```bash
   go mod tidy
   ```
3. Mulai server backend:
   ```bash
   go run .
   ```
   *Terminal seharusnya menunjukkan `http server started on [::]:8081`.*

---

### 4️⃣ Jalankan Vue.js Frontend

Di sinilah User dapat menekan tombol login untuk menginisiasi proses OIDC ke Hydra/Keycloak.
1. Buka tab terminal baru lainnya dan navigasikan ke `frontend/`:
   ```bash
   cd frontend
   ```
2. Pasang dependensi secara lokal:
   ```bash
   npm install
   ```
3. Eksekusi `Vite` dev server frontend:
   ```bash
   npm run dev
   ```
4. Buka Browser pada URL **`http://localhost:5173/`**. 

Selesai! ✨ Sekarang kamu bisa menguji proses SSO lengkap masuk dan melihat rincian Token Metadata profil OIDC dari layanan yang kamu sediakan.
