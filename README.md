# HR System — Modular Monolith Example

Contoh implementasi arsitektur **Modular Monolith** menggunakan Go. Satu binary, beberapa modul yang terisolasi secara logis, dan komunikasi antar-modul hanya melalui Contract Interface.

## Tech Stack

| Layer | Teknologi |
|-------|-----------|
| Language | Go 1.26 |
| Web Framework | [Fiber v2](https://github.com/gofiber/fiber) |
| ORM | [GORM v2](https://gorm.io) |
| Database | PostgreSQL (multi-schema) |
| Cache | Redis via [go-redis v9](https://github.com/redis/go-redis) |
| Auth | JWT via [golang-jwt/jwt v5](https://github.com/golang-jwt/jwt) |
| Validation | [go-playground/validator v10](https://github.com/go-playground/validator) |
| Logger | [zerolog](https://github.com/rs/zerolog) |
| Config | godotenv + envconfig |

## Struktur Proyek

```
.
├── cmd/api/main.go          # Entry point — wiring semua dependency
├── config/                  # Database, Redis, dan config loader
├── pkg/
│   ├── cache/               # Interface Cache + implementasi Redis
│   └── logger/              # Inisialisasi zerolog
├── internal/
│   ├── contract/            # Interface komunikasi antar-modul
│   ├── shared/
│   │   ├── middleware/      # Auth & RBAC middleware
│   │   ├── pagination/      # Helper pagination
│   │   ├── response/        # Response wrapper JSON
│   │   └── validator/       # Singleton validator + custom rules
│   ├── auth/                # Modul autentikasi
│   ├── hr/                  # Modul HR (Departemen, Jabatan, Karyawan, Proyek, SP)
│   ├── attendance/          # Modul Absensi (skeleton)
│   ├── payroll/             # Modul Penggajian (skeleton)
│   └── swagger/             # Swagger UI & OpenAPI spec
└── docs/                    # Dokumentasi
```

## Arsitektur

```
┌─────────────────────────────────────────────────┐
│                   Fiber HTTP Server              │
├──────────┬──────────┬─────────────┬─────────────┤
│   Auth   │    HR    │ Attendance  │   Payroll   │
│  Module  │  Module  │   Module   │   Module    │
├──────────┴──────────┴─────────────┴─────────────┤
│              Contract Interfaces                 │
├─────────────────────────────────────────────────┤
│         Shared (Middleware, Validator, ...)      │
├──────────────────────┬──────────────────────────┤
│      PostgreSQL       │          Redis           │
│  auth | hr | ...      │         Cache            │
└──────────────────────┴──────────────────────────┘
```

**Prinsip utama:**
- Setiap modul punya package sendiri (`entity`, `dto`, `repository`, `service`, `handler`)
- Modul tidak boleh mengakses repository modul lain secara langsung
- Komunikasi antar-modul hanya via `internal/contract/`
- Validasi hanya di handler layer
- RBAC dicek per-route, bukan per-group

## Prasyarat

- Go 1.21+
- PostgreSQL 15+ (dengan ekstensi `pgcrypto` untuk `gen_random_uuid()`)
- Redis 7+

## Setup & Menjalankan

**1. Clone dan install dependency**

```bash
git clone https://github.com/cokagung30/modular-monolith-example.git
cd modular-monolith-example
go mod tidy
```

**2. Konfigurasi environment**

```bash
cp .env.example .env
```

Edit `.env` sesuai konfigurasi lokal Anda (minimal ubah `DB_USER`, `DB_PASSWORD`, `DB_NAME`, dan `JWT_SECRET`).

**3. Buat database**

```sql
CREATE DATABASE db_modular_monolith_example;
```

Schema (`auth`, `hr`, `attendance`, `payroll`) dan tabel dibuat **otomatis** saat aplikasi pertama kali dijalankan.

**4. Jalankan aplikasi**

```bash
go run cmd/api/main.go
# atau
make run
```

Server berjalan di `http://localhost:8080`

**5. Verifikasi**

```bash
curl http://localhost:8080/health
```

## Data Awal (Seed)

Aplikasi otomatis membuat data awal saat startup (idempotent):

| Data | Value |
|------|-------|
| Username | `superadmin` |
| Password | `Admin@1234` |
| Role | Super Admin (akses penuh) |

Role yang tersedia: `super_admin`, `hr_manager`, `hr_staff`

## API Documentation

Swagger UI tersedia setelah server dijalankan:

```
http://localhost:8080/swagger
```

Raw OpenAPI spec: `http://localhost:8080/swagger/openapi.yaml`

Untuk menggunakan endpoint yang memerlukan autentikasi:
1. Login via `POST /api/v1/auth/login`
2. Copy token dari response
3. Klik **Authorize** di Swagger UI, paste token

## Makefile

```bash
make run     # Jalankan (pakai air jika tersedia, fallback ke go run)
make build   # Build binary ke bin/hr-system
make tidy    # go mod tidy
make test    # Jalankan semua test
make lint    # Jalankan golangci-lint
make clean   # Hapus binary dan test cache
```

## Modul HR — Endpoint Utama

Base URL: `http://localhost:8080/api/v1`

| Resource | Endpoint |
|----------|----------|
| Departemen | `/hr/departments` |
| Jabatan | `/hr/positions` |
| Karyawan | `/hr/employees` |
| Proyek | `/hr/projects` |
| Surat Peringatan | `/hr/warning-letters` |

Semua endpoint HR membutuhkan Bearer token dan RBAC sesuai role.

## Lisensi

MIT
