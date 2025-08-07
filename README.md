# 📌 Payroll RESTful API Documentation

API ini digunakan untuk sistem payroll dan kehadiran karyawan dengan autentikasi JWT. Dibangun menggunakan Go dan framework Fiber.

---

## 📌 Info Login Akun

### 🔑 Super Admin

- **Email**: `superadmin@gmail.com`
- **Password**: `abatasaja`

### 👤 Employee

- **Email**: `zidan@gmail.com`
- **Password**: `abatasaja`

## 🔐 Authentication

### `POST /auth/login`

Login dan dapatkan token JWT.

### `POST /api/log-out`

Logout user (opsional, misalnya blacklist token).

---

## 🧑‍💼 Employee (Admin Only)

### `GET /api/admin/employees`

Ambil semua data karyawan.

### `POST /api/admin/employees`

Tambah karyawan baru.

### `GET /api/admin/employees/:employeeId`

Ambil detail karyawan berdasarkan ID.

### `PATCH /api/admin/employees/:employeeId`

Update data karyawan berdasarkan ID.

---

## 🕒 Attendance

### `GET /api/admin/employees/attendances?date=YYYY-MM-DD&type=day`

Ambil semua absensi berdasarkan tanggal.

### `GET /api/admin/employees/:employeeId/attendances?date=YYYY-MM-DD&type=month`

Ambil absensi satu karyawan berdasarkan ID dan tanggal.

---

## 💵 Salary Recap

### `POST /api/admin/employees/salary-recaps`

Buat rekap gaji untuk karyawan.

### `GET /api/admin/employees/salary-recaps?month=YYYY-MM`

Ambil semua rekap gaji untuk bulan tertentu.

---

## 📌 Position

### `GET /api/admin/positions`

Ambil semua data jabatan.

### `GET /api/admin/positions/:positionId`

Ambil detail jabatan berdasarkan ID.

### `POST /api/admin/positions`

Tambah jabatan baru.

### `PUT /api/admin/positions/:positionId`

Update jabatan berdasarkan ID.

### `DELETE /api/admin/positions/:positionId`

Hapus jabatan berdasarkan ID.

---

## ⏰ Work Time

### `GET /api/admin/work-times`

Ambil semua jam kerja.

### `GET /api/admin/work-times/:wtId`

Ambil detail jam kerja berdasarkan ID.

### `POST /api/admin/work-times`

Tambah jam kerja baru.

### `PATCH /api/admin/work-times/:wtId`

Update jam kerja berdasarkan ID.

### `DELETE /api/admin/work-times/:wtId`

Hapus jam kerja berdasarkan ID.

### `POST /api/admin/work-times/activation?condition=boolean`

Aktivasi jam kerja.

---

## 🙋‍♂️ Employee Self-Access

### `GET /api/employee`

Ambil data profil pribadi berdasarkan token login.

### `GET /api/employee/salary-recaps?date=YYYY`

Ambil data gaji pribadi berdasarkan tahun.

### `GET /api/employee/attendances?date=YYYY-MM-DD`

Ambil absensi pribadi berdasarkan tanggal.

### `POST /api/employee/attendances`

Submit absensi pribadi.

---

## 🖼️ Utilities

### `GET /api/image?src=imagename.jpg`

Load image dari server.

---

## 🛡️ Middleware

- `JwtValidation`: Validasi token JWT untuk semua route `/api`
- `RoleMiddleware`: Role 1 = Admin, Role 2 = Employee

---
