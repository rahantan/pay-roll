-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1
-- Waktu pembuatan: 08 Agu 2025 pada 00.13
-- Versi server: 10.4.32-MariaDB
-- Versi PHP: 7.4.25

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `payroll_test`
--

-- --------------------------------------------------------

--
-- Struktur dari tabel `attendances`
--

CREATE TABLE `attendances` (
  `id` bigint(20) NOT NULL,
  `status` enum('present','sick','pending','absent') DEFAULT NULL,
  `penalty` float DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data untuk tabel `attendances`
--

INSERT INTO `attendances` (`id`, `status`, `penalty`) VALUES
(1, 'absent', 20000),
(2, 'sick', 0),
(3, 'present', 0),
(4, 'pending', 0);

-- --------------------------------------------------------

--
-- Struktur dari tabel `employees`
--

CREATE TABLE `employees` (
  `id` bigint(20) NOT NULL,
  `nik` bigint(20) DEFAULT NULL,
  `name` varchar(255) DEFAULT NULL,
  `email` varchar(150) DEFAULT NULL,
  `gender` enum('male','female') DEFAULT NULL,
  `status` varchar(50) DEFAULT NULL,
  `image` varchar(255) DEFAULT NULL,
  `password` varchar(255) DEFAULT NULL,
  `created_at` datetime DEFAULT current_timestamp(),
  `position_id` bigint(20) DEFAULT NULL,
  `work_time_id` bigint(20) DEFAULT NULL,
  `role_id` bigint(20) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data untuk tabel `employees`
--

INSERT INTO `employees` (`id`, `nik`, `name`, `email`, `gender`, `status`, `image`, `password`, `created_at`, `position_id`, `work_time_id`, `role_id`) VALUES
(1, 1234567891, 'super admin', 'superadmin@gmail.com', 'male', 'tetap', '8f985eb5-01ea-41e6-8287-19a8e4f9ca13.jpg', '$2a$10$1X8tmOOLfncqf4fhE/4.Re0DpXERbMuKvizzTdy8XPcvi073CMds.', '2025-07-31 06:17:47', 1, 1, 1),
(5, 1234567891, 'junet', 'junet@gmail.com', 'male', 'tetap', '9fd1e4b3-fdef-4e46-9824-3d6fda53c884.jpg', '$2a$10$QmXrufgmBR4EDY48MvQJlOXl/mxABaldv/T50AI1KMCgHD3d9gqtu', '2025-08-01 19:43:18', 2, 2, 2);

-- --------------------------------------------------------

--
-- Struktur dari tabel `employee_attendances`
--

CREATE TABLE `employee_attendances` (
  `id` bigint(20) NOT NULL,
  `employee_id` bigint(20) DEFAULT NULL,
  `attendance_id` bigint(20) DEFAULT NULL,
  `date` date DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data untuk tabel `employee_attendances`
--

INSERT INTO `employee_attendances` (`id`, `employee_id`, `attendance_id`, `date`) VALUES
(27, 5, 4, '2025-08-05'),
(31, 1, 3, '2025-08-05');

-- --------------------------------------------------------

--
-- Struktur dari tabel `positions`
--

CREATE TABLE `positions` (
  `id` bigint(20) NOT NULL,
  `title` varchar(255) DEFAULT NULL,
  `salary` float DEFAULT NULL,
  `transport_allowance` float DEFAULT NULL,
  `meal_allowance` float DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data untuk tabel `positions`
--

INSERT INTO `positions` (`id`, `title`, `salary`, `transport_allowance`, `meal_allowance`) VALUES
(1, 'HRD', 8000000, 200000, 350000),
(2, 'backend dev', 7000000, 300000, 300000);

-- --------------------------------------------------------

--
-- Struktur dari tabel `roles`
--

CREATE TABLE `roles` (
  `id` bigint(20) NOT NULL,
  `title` varchar(255) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data untuk tabel `roles`
--

INSERT INTO `roles` (`id`, `title`) VALUES
(1, 'admin'),
(2, 'employee');

-- --------------------------------------------------------

--
-- Struktur dari tabel `salary_recaps`
--

CREATE TABLE `salary_recaps` (
  `id` bigint(20) NOT NULL,
  `employee_id` bigint(20) DEFAULT NULL,
  `position_id` int(20) NOT NULL,
  `total_days` int(11) NOT NULL,
  `total_present` bigint(20) DEFAULT NULL,
  `total_absent` bigint(20) DEFAULT NULL,
  `total_sick` bigint(20) DEFAULT NULL,
  `total_deductions` float DEFAULT NULL,
  `total_salary` float DEFAULT NULL,
  `recap_date` date DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data untuk tabel `salary_recaps`
--

INSERT INTO `salary_recaps` (`id`, `employee_id`, `position_id`, `total_days`, `total_present`, `total_absent`, `total_sick`, `total_deductions`, `total_salary`, `recap_date`) VALUES
(25, 5, 2, 9, 3, 6, 0, 120000, 0, '2025-08-05'),
(26, 1, 1, 10, 3, 6, 1, 120000, 0, '2025-08-05');

-- --------------------------------------------------------

--
-- Struktur dari tabel `work_times`
--

CREATE TABLE `work_times` (
  `id` bigint(20) NOT NULL,
  `title` varchar(255) DEFAULT NULL,
  `start_time` time DEFAULT NULL,
  `end_time` time DEFAULT NULL,
  `is_active` tinyint(4) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data untuk tabel `work_times`
--

INSERT INTO `work_times` (`id`, `title`, `start_time`, `end_time`, `is_active`) VALUES
(1, 'morning shift', '07:00:00', '23:00:00', 1),
(2, 'night shift', '01:00:00', '06:00:00', 1),
(3, 'shift sore', '12:00:00', '19:00:00', 1);

--
-- Indexes for dumped tables
--

--
-- Indeks untuk tabel `attendances`
--
ALTER TABLE `attendances`
  ADD PRIMARY KEY (`id`);

--
-- Indeks untuk tabel `employees`
--
ALTER TABLE `employees`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `email` (`email`),
  ADD KEY `position_id` (`position_id`),
  ADD KEY `work_time_id` (`work_time_id`),
  ADD KEY `role_id` (`role_id`);

--
-- Indeks untuk tabel `employee_attendances`
--
ALTER TABLE `employee_attendances`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `unique_employee_date` (`employee_id`,`date`),
  ADD KEY `attendance_id` (`attendance_id`);

--
-- Indeks untuk tabel `positions`
--
ALTER TABLE `positions`
  ADD PRIMARY KEY (`id`);

--
-- Indeks untuk tabel `roles`
--
ALTER TABLE `roles`
  ADD PRIMARY KEY (`id`);

--
-- Indeks untuk tabel `salary_recaps`
--
ALTER TABLE `salary_recaps`
  ADD PRIMARY KEY (`id`),
  ADD KEY `employee_id` (`employee_id`);

--
-- Indeks untuk tabel `work_times`
--
ALTER TABLE `work_times`
  ADD PRIMARY KEY (`id`);

--
-- AUTO_INCREMENT untuk tabel yang dibuang
--

--
-- AUTO_INCREMENT untuk tabel `attendances`
--
ALTER TABLE `attendances`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=5;

--
-- AUTO_INCREMENT untuk tabel `employees`
--
ALTER TABLE `employees`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=6;

--
-- AUTO_INCREMENT untuk tabel `employee_attendances`
--
ALTER TABLE `employee_attendances`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=33;

--
-- AUTO_INCREMENT untuk tabel `positions`
--
ALTER TABLE `positions`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=4;

--
-- AUTO_INCREMENT untuk tabel `roles`
--
ALTER TABLE `roles`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=3;

--
-- AUTO_INCREMENT untuk tabel `salary_recaps`
--
ALTER TABLE `salary_recaps`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=27;

--
-- AUTO_INCREMENT untuk tabel `work_times`
--
ALTER TABLE `work_times`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=6;

--
-- Ketidakleluasaan untuk tabel pelimpahan (Dumped Tables)
--

--
-- Ketidakleluasaan untuk tabel `employees`
--
ALTER TABLE `employees`
  ADD CONSTRAINT `employees_ibfk_1` FOREIGN KEY (`position_id`) REFERENCES `positions` (`id`) ON DELETE SET NULL ON UPDATE CASCADE,
  ADD CONSTRAINT `employees_ibfk_2` FOREIGN KEY (`work_time_id`) REFERENCES `work_times` (`id`) ON DELETE SET NULL ON UPDATE CASCADE,
  ADD CONSTRAINT `employees_ibfk_3` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE SET NULL ON UPDATE CASCADE;

--
-- Ketidakleluasaan untuk tabel `employee_attendances`
--
ALTER TABLE `employee_attendances`
  ADD CONSTRAINT `employee_attendances_ibfk_1` FOREIGN KEY (`employee_id`) REFERENCES `employees` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  ADD CONSTRAINT `employee_attendances_ibfk_2` FOREIGN KEY (`attendance_id`) REFERENCES `attendances` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;

--
-- Ketidakleluasaan untuk tabel `salary_recaps`
--
ALTER TABLE `salary_recaps`
  ADD CONSTRAINT `salary_recaps_ibfk_1` FOREIGN KEY (`employee_id`) REFERENCES `employees` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
