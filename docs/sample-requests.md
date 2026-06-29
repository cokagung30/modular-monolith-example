# Sample API Requests — HR System

Semua request menggunakan `curl`. Ganti `TOKEN` dengan token JWT dari response login.

Base URL: `http://localhost:8080/api/v1`

---

## 0. Health Check

```bash
curl -s http://localhost:8080/health | jq
```

---

## 1. Authentication

### Login sebagai Super Admin

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "superadmin",
    "password": "Admin@1234"
  }' | jq
```

Response:
```json
{
  "success": true,
  "message": "login berhasil",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

Simpan token ke variabel shell agar mudah dipakai:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"superadmin","password":"Admin@1234"}' | jq -r '.data.token')

echo "Token: $TOKEN"
```

---

## 2. Departemen

### Buat Departemen

```bash
# Departemen 1: Teknologi
curl -s -X POST http://localhost:8080/api/v1/hr/departments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Teknologi Informasi",
    "description": "Divisi yang mengelola infrastruktur dan pengembangan software"
  }' | jq

# Departemen 2: Sumber Daya Manusia
curl -s -X POST http://localhost:8080/api/v1/hr/departments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Sumber Daya Manusia",
    "description": "Divisi yang mengelola rekrutmen, pelatihan, dan kesejahteraan karyawan"
  }' | jq

# Departemen 3: Keuangan
curl -s -X POST http://localhost:8080/api/v1/hr/departments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Keuangan dan Akuntansi",
    "description": "Divisi yang mengelola laporan keuangan dan anggaran perusahaan"
  }' | jq
```

### List Departemen

```bash
curl -s http://localhost:8080/api/v1/hr/departments \
  -H "Authorization: Bearer $TOKEN" | jq
```

### List dengan Pagination

```bash
curl -s "http://localhost:8080/api/v1/hr/departments?page=1&per_page=5" \
  -H "Authorization: Bearer $TOKEN" | jq
```

### Detail Departemen

```bash
# Ganti DEPT_ID dengan UUID dari response create
DEPT_ID="uuid-dari-response"

curl -s http://localhost:8080/api/v1/hr/departments/$DEPT_ID \
  -H "Authorization: Bearer $TOKEN" | jq
```

### Update Departemen

```bash
curl -s -X PUT http://localhost:8080/api/v1/hr/departments/$DEPT_ID \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "description": "Divisi IT yang mengelola sistem informasi perusahaan secara menyeluruh"
  }' | jq
```

---

## 3. Jabatan (Position)

> Pastikan sudah memiliki `DEPT_ID` dari langkah sebelumnya.

### Buat Jabatan

```bash
# Jabatan di TI
curl -s -X POST http://localhost:8080/api/v1/hr/positions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"name\": \"Backend Engineer\",
    \"description\": \"Mengembangkan dan memelihara layanan backend\",
    \"department_id\": \"$DEPT_ID_TI\"
  }" | jq

curl -s -X POST http://localhost:8080/api/v1/hr/positions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"name\": \"Frontend Engineer\",
    \"description\": \"Mengembangkan antarmuka pengguna\",
    \"department_id\": \"$DEPT_ID_TI\"
  }" | jq

curl -s -X POST http://localhost:8080/api/v1/hr/positions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"name\": \"HR Specialist\",
    \"description\": \"Mengelola proses rekrutmen dan onboarding\",
    \"department_id\": \"$DEPT_ID_HR\"
  }" | jq
```

### List Jabatan (semua)

```bash
curl -s http://localhost:8080/api/v1/hr/positions \
  -H "Authorization: Bearer $TOKEN" | jq
```

### List Jabatan (filter per departemen)

```bash
curl -s "http://localhost:8080/api/v1/hr/positions?department_id=$DEPT_ID_TI" \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## 4. Karyawan (Employee)

> Pastikan sudah memiliki `DEPT_ID` dan `POS_ID` dari langkah sebelumnya.

### Buat Karyawan

```bash
# Karyawan 1
curl -s -X POST http://localhost:8080/api/v1/hr/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"nik\": \"3271010101900001\",
    \"full_name\": \"Budi Santoso\",
    \"email\": \"budi.santoso@hrsystem.id\",
    \"phone\": \"081234567890\",
    \"birth_date\": \"1990-01-01\",
    \"join_date\": \"2022-03-15\",
    \"department_id\": \"$DEPT_ID_TI\",
    \"position_id\": \"$POS_ID_BE\"
  }" | jq

# Karyawan 2
curl -s -X POST http://localhost:8080/api/v1/hr/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"nik\": \"3271020202920002\",
    \"full_name\": \"Sari Dewi\",
    \"email\": \"sari.dewi@hrsystem.id\",
    \"phone\": \"082345678901\",
    \"birth_date\": \"1992-02-02\",
    \"join_date\": \"2023-01-10\",
    \"department_id\": \"$DEPT_ID_TI\",
    \"position_id\": \"$POS_ID_FE\"
  }" | jq

# Karyawan 3
curl -s -X POST http://localhost:8080/api/v1/hr/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"nik\": \"3271030303880003\",
    \"full_name\": \"Ahmad Fauzi\",
    \"email\": \"ahmad.fauzi@hrsystem.id\",
    \"phone\": \"083456789012\",
    \"birth_date\": \"1988-03-03\",
    \"join_date\": \"2021-07-01\",
    \"department_id\": \"$DEPT_ID_HR\",
    \"position_id\": \"$POS_ID_HR\"
  }" | jq
```

### List Karyawan

```bash
curl -s "http://localhost:8080/api/v1/hr/employees?page=1&per_page=10" \
  -H "Authorization: Bearer $TOKEN" | jq
```

### Detail Karyawan

```bash
EMP_ID="uuid-dari-response"

curl -s http://localhost:8080/api/v1/hr/employees/$EMP_ID \
  -H "Authorization: Bearer $TOKEN" | jq
```

### Update Karyawan (partial update)

```bash
# Nonaktifkan karyawan
curl -s -X PUT http://localhost:8080/api/v1/hr/employees/$EMP_ID \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "is_active": false
  }' | jq

# Update jabatan
curl -s -X PUT http://localhost:8080/api/v1/hr/employees/$EMP_ID \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"position_id\": \"$POS_ID_LAIN\"
  }" | jq
```

### Soft Delete Karyawan

```bash
curl -s -X DELETE http://localhost:8080/api/v1/hr/employees/$EMP_ID \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## 5. Proyek (Project)

### Buat Proyek

```bash
# Proyek aktif (tanpa end date)
curl -s -X POST http://localhost:8080/api/v1/hr/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Migrasi Sistem ERP",
    "description": "Migrasi sistem ERP lama ke platform cloud baru",
    "start_date": "2024-01-15"
  }' | jq

# Proyek dengan end date
curl -s -X POST http://localhost:8080/api/v1/hr/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Redesign Portal Karyawan",
    "description": "Perombakan tampilan dan UX portal self-service karyawan",
    "start_date": "2024-03-01",
    "end_date": "2024-08-31"
  }' | jq

# Proyek selesai
curl -s -X POST http://localhost:8080/api/v1/hr/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Implementasi SSO",
    "description": "Implementasi Single Sign-On untuk semua aplikasi internal",
    "start_date": "2023-06-01",
    "end_date": "2023-12-31",
    "status": "completed"
  }' | jq
```

### List Proyek

```bash
curl -s http://localhost:8080/api/v1/hr/projects \
  -H "Authorization: Bearer $TOKEN" | jq
```

### Update Status Proyek

```bash
PROJ_ID="uuid-dari-response"

curl -s -X PUT http://localhost:8080/api/v1/hr/projects/$PROJ_ID \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "status": "completed",
    "end_date": "2024-07-15"
  }' | jq
```

---

## 6. Surat Peringatan (Warning Letter)

### Buat Surat Peringatan

```bash
# SP1 — Peringatan Pertama
curl -s -X POST http://localhost:8080/api/v1/hr/warning-letters \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"employee_id\": \"$EMP_ID\",
    \"letter_number\": \"SP/2024/001\",
    \"type\": \"SP1\",
    \"reason\": \"Keterlambatan berulang lebih dari 5 kali dalam satu bulan\",
    \"issued_date\": \"2024-02-01\",
    \"expires_at\": \"2024-08-01\"
  }" | jq

# SP2 — Peringatan Kedua
curl -s -X POST http://localhost:8080/api/v1/hr/warning-letters \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"employee_id\": \"$EMP_ID\",
    \"letter_number\": \"SP/2024/002\",
    \"type\": \"SP2\",
    \"reason\": \"Tidak hadir tanpa keterangan selama 3 hari berturut-turut\",
    \"issued_date\": \"2024-04-10\",
    \"expires_at\": \"2024-10-10\"
  }" | jq
```

### List Surat Peringatan (semua)

```bash
curl -s http://localhost:8080/api/v1/hr/warning-letters \
  -H "Authorization: Bearer $TOKEN" | jq
```

### List Surat Peringatan per Karyawan

```bash
curl -s "http://localhost:8080/api/v1/hr/warning-letters?employee_id=$EMP_ID" \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## 7. Skenario Error — Validasi

### Login dengan kredensial salah

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"superadmin","password":"salah"}' | jq
```

### NIK tidak valid (kurang dari 16 digit)

```bash
curl -s -X POST http://localhost:8080/api/v1/hr/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "nik": "12345",
    "full_name": "Test",
    "email": "test@test.com",
    "phone": "081111111111",
    "birth_date": "1990-01-01",
    "join_date": "2024-01-01",
    "department_id": "tidak-valid-uuid",
    "position_id": "tidak-valid-uuid"
  }' | jq
```

Response (422):
```json
{
  "success": false,
  "message": "validasi gagal",
  "errors": {
    "nik": "NIK harus 16 digit angka",
    "department_id": "Format ID tidak valid",
    "position_id": "Format ID tidak valid"
  }
}
```

### Akses tanpa token

```bash
curl -s http://localhost:8080/api/v1/hr/employees | jq
```

Response (401):
```json
{
  "success": false,
  "message": "token tidak ditemukan"
}
```

---

## 8. Script Setup Lengkap

Salin dan jalankan seluruh script ini di terminal untuk mengisi data sample secara otomatis:

```bash
#!/bin/bash
BASE="http://localhost:8080/api/v1"

echo "=== Login ==="
TOKEN=$(curl -s -X POST $BASE/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"superadmin","password":"Admin@1234"}' | jq -r '.data.token')
echo "Token: ${TOKEN:0:30}..."

echo ""
echo "=== Buat Departemen ==="
DEPT_TI=$(curl -s -X POST $BASE/hr/departments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Teknologi Informasi","description":"Divisi IT"}' | jq -r '.data.id')
echo "Dept TI ID: $DEPT_TI"

DEPT_HR=$(curl -s -X POST $BASE/hr/departments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Sumber Daya Manusia","description":"Divisi HR"}' | jq -r '.data.id')
echo "Dept HR ID: $DEPT_HR"

echo ""
echo "=== Buat Jabatan ==="
POS_BE=$(curl -s -X POST $BASE/hr/positions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{\"name\":\"Backend Engineer\",\"description\":\"Engineer backend\",\"department_id\":\"$DEPT_TI\"}" | jq -r '.data.id')
echo "Position Backend Engineer ID: $POS_BE"

POS_HR=$(curl -s -X POST $BASE/hr/positions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{\"name\":\"HR Specialist\",\"description\":\"Spesialis HR\",\"department_id\":\"$DEPT_HR\"}" | jq -r '.data.id')
echo "Position HR Specialist ID: $POS_HR"

echo ""
echo "=== Buat Karyawan ==="
EMP1=$(curl -s -X POST $BASE/hr/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"nik\":\"3271010101900001\",
    \"full_name\":\"Budi Santoso\",
    \"email\":\"budi.santoso@hrsystem.id\",
    \"phone\":\"081234567890\",
    \"birth_date\":\"1990-01-01\",
    \"join_date\":\"2022-03-15\",
    \"department_id\":\"$DEPT_TI\",
    \"position_id\":\"$POS_BE\"
  }" | jq -r '.data.id')
echo "Employee 1 ID: $EMP1"

EMP2=$(curl -s -X POST $BASE/hr/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"nik\":\"3271020202920002\",
    \"full_name\":\"Sari Dewi\",
    \"email\":\"sari.dewi@hrsystem.id\",
    \"phone\":\"082345678901\",
    \"birth_date\":\"1992-02-02\",
    \"join_date\":\"2023-01-10\",
    \"department_id\":\"$DEPT_HR\",
    \"position_id\":\"$POS_HR\"
  }" | jq -r '.data.id')
echo "Employee 2 ID: $EMP2"

echo ""
echo "=== Buat Proyek ==="
curl -s -X POST $BASE/hr/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Migrasi ERP","description":"Migrasi ke cloud","start_date":"2024-01-15"}' | jq '.data.name'

echo ""
echo "=== Buat Surat Peringatan ==="
curl -s -X POST $BASE/hr/warning-letters \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{
    \"employee_id\":\"$EMP1\",
    \"letter_number\":\"SP/2024/001\",
    \"type\":\"SP1\",
    \"reason\":\"Keterlambatan berulang\",
    \"issued_date\":\"2024-02-01\",
    \"expires_at\":\"2024-08-01\"
  }" | jq '.data.letter_number'

echo ""
echo "=== Selesai! Data sample berhasil dibuat ==="
echo "Coba akses: GET $BASE/hr/employees"
```

> **Catatan:** Script di atas membutuhkan `jq` terinstall. Install dengan: `brew install jq` (macOS) atau `apt install jq` (Ubuntu).
