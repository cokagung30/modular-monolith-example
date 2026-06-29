# Panduan Menjalankan Aplikasi Smartbiz

## Prasyarat

| Tool | Versi Minimum | Keterangan |
|------|--------------|------------|
| Go | 1.21+ | Runtime |
| PostgreSQL | 15+ | Database utama (wajib support `gen_random_uuid()`) |
| Redis | 7+ | Cache layer |
| Docker & Docker Compose | - | Opsional, untuk menjalankan Postgres & Redis via container |

---

## 1. Setup Environment

Salin `.env.example` menjadi `.env` dan sesuaikan nilainya:

```bash
cp .env.example .env
```

Edit `.env`, minimal ubah `JWT_SECRET`:

```env
APP_NAME=smartbiz
APP_ENV=development
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=smartbiz_db
DB_SSLMODE=disable
DB_TIMEZONE=Asia/Jakarta

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# WAJIB DIUBAH di production!
JWT_SECRET=ganti-dengan-string-random-yang-panjang
JWT_EXPIRES_HOURS=24
```

---

## 2. Jalankan PostgreSQL & Redis

### Opsi A — Docker Compose (Direkomendasikan)

```bash
docker compose up -d
```

Cek status:

```bash
docker compose ps
```

Hentikan container:

```bash
docker compose down
```

Hentikan dan hapus semua data:

```bash
docker compose down -v
```

### Opsi B — Instalasi Lokal

Pastikan PostgreSQL sudah berjalan dan database `smartbiz_db` sudah dibuat:

```sql
CREATE DATABASE smartbiz_db;
```

Schema (`auth`, `hr`, `attendance`, `payroll`) **dibuat otomatis** oleh aplikasi saat startup — tidak perlu dibuat manual.

---

## 3. Install Dependencies Go

```bash
go mod tidy
```

---

## 4. Jalankan Aplikasi

### Development (tanpa hot reload)

```bash
go run cmd/api/main.go
# atau
make run
```

### Development (dengan hot reload menggunakan `air`)

Install `air` jika belum ada:

```bash
go install github.com/air-verse/air@latest
```

Buat file konfigurasi `air`:

```bash
air init
```

Jalankan:

```bash
air
# atau
make run  # otomatis pakai air jika tersedia
```

### Build Binary

```bash
make build
# Binary tersimpan di bin/smartbiz
./bin/smartbiz
```

---

## 5. Verifikasi Aplikasi Berjalan

```bash
curl http://localhost:8080/health
```

Response yang diharapkan:

```json
{
  "app": "smartbiz",
  "status": "ok"
}
```

---

## 6. Proses Startup Otomatis

Ketika aplikasi pertama kali dijalankan, hal berikut terjadi **secara otomatis**:

1. **Koneksi database** — GORM terhubung ke PostgreSQL
2. **Buat schema** — `auth`, `hr`, `attendance`, `payroll` dibuat jika belum ada
3. **AutoMigrate** — Semua tabel dibuat sesuai struct entity Go
4. **Seed data awal** — Roles dan user super admin dibuat (idempotent, aman dijalankan berulang)

### Data Seed Default

| Data | Value |
|------|-------|
| Username | `superadmin` |
| Password | `Admin@1234` |
| Role | Super Admin |

**Roles yang dibuat:**

| Role | Slug | Akses |
|------|------|-------|
| Super Admin | `super_admin` | HR read/write/delete, Attendance read/write/delete, Payroll read/write/delete |
| HR Manager | `hr_manager` | HR read/write/delete, Attendance read only |
| HR Staff | `hr_staff` | HR read/write |

---

## 7. Struktur Endpoint API

Base URL: `http://localhost:8080/api/v1`

| Method | Endpoint | Auth | RBAC | Keterangan |
|--------|----------|------|------|------------|
| POST | `/auth/login` | — | — | Login |
| GET | `/hr/departments` | ✓ | hr:read | List departemen |
| POST | `/hr/departments` | ✓ | hr:write | Buat departemen |
| GET | `/hr/departments/:id` | ✓ | hr:read | Detail departemen |
| PUT | `/hr/departments/:id` | ✓ | hr:write | Update departemen |
| DELETE | `/hr/departments/:id` | ✓ | hr:delete | Hapus departemen |
| GET | `/hr/positions?department_id=` | ✓ | hr:read | List jabatan (filter by dept) |
| POST | `/hr/positions` | ✓ | hr:write | Buat jabatan |
| GET | `/hr/positions/:id` | ✓ | hr:read | Detail jabatan |
| PUT | `/hr/positions/:id` | ✓ | hr:write | Update jabatan |
| DELETE | `/hr/positions/:id` | ✓ | hr:delete | Hapus jabatan |
| GET | `/hr/employees` | ✓ | hr:read | List karyawan |
| POST | `/hr/employees` | ✓ | hr:write | Buat karyawan |
| GET | `/hr/employees/:id` | ✓ | hr:read | Detail karyawan |
| PUT | `/hr/employees/:id` | ✓ | hr:write | Update karyawan |
| DELETE | `/hr/employees/:id` | ✓ | hr:delete | Soft delete karyawan |
| GET | `/hr/projects` | ✓ | hr:read | List proyek |
| POST | `/hr/projects` | ✓ | hr:write | Buat proyek |
| GET | `/hr/projects/:id` | ✓ | hr:read | Detail proyek |
| PUT | `/hr/projects/:id` | ✓ | hr:write | Update proyek |
| DELETE | `/hr/projects/:id` | ✓ | hr:delete | Hapus proyek |
| GET | `/hr/warning-letters?employee_id=` | ✓ | hr:read | List surat peringatan |
| POST | `/hr/warning-letters` | ✓ | hr:write | Buat surat peringatan |
| GET | `/hr/warning-letters/:id` | ✓ | hr:read | Detail surat peringatan |
| PUT | `/hr/warning-letters/:id` | ✓ | hr:write | Update surat peringatan |
| DELETE | `/hr/warning-letters/:id` | ✓ | hr:delete | Hapus surat peringatan |
| GET | `/attendance` | ✓ | attendance:read | (501 — belum diimplementasikan) |
| GET | `/payroll` | ✓ | payroll:read | (501 — belum diimplementasikan) |

---

## 8. Format Response

### Success

```json
{
  "success": true,
  "message": "...",
  "data": { ... }
}
```

### Paginated List

```json
{
  "success": true,
  "message": "...",
  "data": {
    "items": [ ... ],
    "total": 100,
    "page": 1,
    "per_page": 10,
    "total_pages": 10
  }
}
```

### Error

```json
{
  "success": false,
  "message": "...",
  "errors": { "field": "pesan error" }
}
```

---

## 9. Troubleshooting

| Masalah | Kemungkinan Penyebab | Solusi |
|---------|---------------------|--------|
| `JWT_SECRET` required | `.env` tidak ada atau JWT_SECRET kosong | Salin `.env.example` ke `.env` dan isi JWT_SECRET |
| `gagal menghubungkan ke database` | PostgreSQL belum jalan atau kredensial salah | Jalankan `docker compose up -d` atau cek `DB_*` di `.env` |
| `gagal menghubungkan ke Redis` | Redis belum jalan | Jalankan `docker compose up -d` |
| `401 tidak terautentikasi` | Token tidak disertakan atau expired | Login ulang dan gunakan token terbaru |
| `403 akses ditolak` | Role tidak memiliki permission | Gunakan akun dengan role yang sesuai |
