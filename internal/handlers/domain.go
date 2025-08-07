package handlers

import (
	"github.com/gofiber/fiber/v2"
)

type EmployeeHandler interface {
	Login(ctx *fiber.Ctx) error  //login (admin dan user) //done
	Logout(ctx *fiber.Ctx) error //login (admin dan user) //done

	AddEmployee(ctx *fiber.Ctx) error          //tambah karyawab(admin) //done
	GetAllEmployee(ctx *fiber.Ctx) error       //data karyawan (admin) //done
	UpdateEmployeeById(ctx *fiber.Ctx) error   //ubah karyawan(admin) /done
	GetEmployeeByParamId(ctx *fiber.Ctx) error //ambil semua data karyawan
	DeleteEmployeeById(ctx *fiber.Ctx) error   //hapus karyawan(admin) //done

	GetEmployeeByLocalId(ctx *fiber.Ctx) error       //dashboard karywan(user) //done
	UpdatePasswordEmployeeById(ctx *fiber.Ctx) error //ubah password karyawan(user) //done
}
type PositionHandler interface {
	CreatePosition(ctx *fiber.Ctx) error          //tambah jabatan
	GetAllPosition(ctx *fiber.Ctx) error          //ambil semua jabatan
	GetPositionByIdParam(ctx *fiber.Ctx) error    //ambil jabatan berdasarkan id param
	DeletePositionByIdParam(ctx *fiber.Ctx) error //hapus jabatan berdasarkan id param
	UpdatePositionByIdParam(ctx *fiber.Ctx) error //ubah jabatan berdasarkan id param
}
type WorkTimeHandler interface {
	CreateWorkTime(ctx *fiber.Ctx) error
	UpdateWorkTimeByIdParam(ctx *fiber.Ctx) error
	GetAllWorkTime(ctx *fiber.Ctx) error          //done
	GetWorkTimeByIdParam(ctx *fiber.Ctx) error    //done
	DeleteWorkTimeByIdParam(ctx *fiber.Ctx) error //done
	ActivationWorkTimes(ctx *fiber.Ctx) error
}

type AttendanceHandler interface {
	// - semua employee per bulan atau perhari
	GetAttendancesByDate(ctx *fiber.Ctx) error //done

	// - 1 employee per bulan atau hari (admin)
	GetAttendanceByEmployeeAndDate(ctx *fiber.Ctx) error

	// - 1 employee per bulan atau hari (user)
	GetAttendanceByLocalEmployeeAndDate(ctx *fiber.Ctx) error

	// 1 employee per hari
	AddAttendanceByEmployee(ctx *fiber.Ctx) error

	//BATAS

	// - 1 karyawan perbulan atau perhari
	// GetAttendanceByEmployeeIdAndDate(ctx *fiber.Ctx) error

	// //melihat data absen hari ini berdasarkan tanggal (1 karyawan perhari) done
	// GetAttendanceByLocalEmployeeId(ctx *fiber.Ctx) error

	// //melakukan absensi ok (1 karyawan perhari) ok
	// AddAttendanceByLocalEmployeeId(ctx *fiber.Ctx) error

	// //melakukan update absen karyawan berdasarkan query id karyawan dan tanggal ok
	// UpdateAttendanceByEmployeeIdAndDate(ctx *fiber.Ctx) error

	// //melihat daftar absen seluruh karyawan hari ini (seluruh karyawan per hari) ok

	// //BATASSSS

	// //melihat seluruh daftar absen per user per bulan (1 karyawan per bulan) ok
	// GetAllAttendanceByEmployeeIdAndMonth(ctx *fiber.Ctx) error

	// //melihat seluruh daftar absen per user per bulan (1 karyawan per bulan) ok
	// GetAttendanceByLocalEmployeeIdWithDateQuery(ctx *fiber.Ctx) error
}

type SalaryHandler interface {
	AddSalaryRecaps(ctx *fiber.Ctx) error //done belum tess

	//melihat daftar recap gaji seluruh karyawan perbulan ok (seluruh perbulan)
	GetAllSalaryRecapsByMonth(ctx *fiber.Ctx) error //done belum tess

	//melihat seleruh daftar gaji karyawan ok (seluruh perbulan)
	GetSalariesByEmployeeAndYears(ctx *fiber.Ctx) error //done belum tess

}

type AdminHandler interface {
	//udah pindah
	// AddEmployee(ctx *fiber.Ctx) error          //tambah karyawab(admin) //done
	// GetAllEmployee(ctx *fiber.Ctx) error       //data karyawan (admin) //done
	// UpdateEmployeeById(ctx *fiber.Ctx) error   //ubah karyawan(admin) /done
	// GetEmployeeByParamId(ctx *fiber.Ctx) error //ambil semua data karyawan
	// DeleteEmployeeById(ctx *fiber.Ctx) error   //hapus karyawan(admin) //done

	//udah pindah
	// CreatePosition(ctx *fiber.Ctx) error          //tambah jabatan
	// GetAllPosition(ctx *fiber.Ctx) error          //ambil semua jabatan
	// GetPositionByIdParam(ctx *fiber.Ctx) error    //ambil jabatan berdasarkan id param
	// DeletePositionByIdParam(ctx *fiber.Ctx) error //hapus jabatan berdasarkan id param
	// UpdatePositionByIdParam(ctx *fiber.Ctx) error //ubah jabatan berdasarkan id param

	//udah pindah
	// CreateWorkTime(ctx *fiber.Ctx) error
	// UpdateWorkTimeByIdParam(ctx *fiber.Ctx) error
	// GetAllWorkTime(ctx *fiber.Ctx) error          //done
	// GetWorkTimeByIdParam(ctx *fiber.Ctx) error    //done
	// DeleteWorkTimeByIdParam(ctx *fiber.Ctx) error //done
	// ActivationWorkTimes(ctx *fiber.Ctx) error

	// ABSENSI

	//melihat daftar absen seluruh karyawan hari ini (seluruh karyawan per hari) ok
	// GetAllEmployeeAttendanceByDate(ctx *fiber.Ctx) error //%80

	//melihat seluruh daftar absen per user per bulan (1 karyawan per bulan) ok
	// GetAllAttendanceByEmployeeIdAndMonth(ctx *fiber.Ctx) error

	//melakukan update absen karyawan berdasarkan query id karyawan dan tanggal ok
	// UpdateAttendanceByEmployeeIdAndDate(ctx *fiber.Ctx) error

	//menambahkan recap gaji perbulan ok (seluruh perbulan)
	// AddSalaryRecap(ctx *fiber.Ctx) error

	//melihat daftar recap gaji seluruh karyawan perbulan ok (seluruh perbulan)
	// GetAllSalaryRecapByMonth(ctx *fiber.Ctx) error
}
type EmployeeTempHandler interface {
	// GetDashboard(ctx *fiber.Ctx) error //dashboard (admin)
	// GetEmployeeByLocalId(ctx *fiber.Ctx) error       //dashboard karywan(user) //done
	// UpdatePasswordEmployeeById(ctx *fiber.Ctx) error //ubah password karyawan(user) //done

	//ABSENSI
	//melihat data absen hari ini berdasarkan tanggal (1 karyawan perhari) done
	// GetAttendanceByLocalEmployeeId(ctx *fiber.Ctx) error

	//melihat seluruh daftar absen per user per bulan (1 karyawan per bulan) ok
	// GetAttendanceByLocalEmployeeIdWithDateQuery(ctx *fiber.Ctx) error

	//melakukan absensi ok (1 karyawan perhari) ok
	// AddAttendanceByLocalEmployeeId(ctx *fiber.Ctx) error
}
type AuthHandler interface {
	// Login(ctx *fiber.Ctx) error  //login (admin dan user) //done
	// Logout(ctx *fiber.Ctx) error //login (admin dan user) //done
	// UpdatePass(ctx *fiber.Ctx) error
}
