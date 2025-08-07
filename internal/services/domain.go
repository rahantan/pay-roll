package services

import (
	"pay-roll/internal/dto/request"
	"pay-roll/internal/dto/response"
)

type EmployeeService interface {
	Login(req *request.ReqLogin) (*response.ResLogin, error)
	Add(req *request.ReqRegisterEmployee) (*response.ResEmployee, error)
	GetAll() ([]*response.ResEmployee, error)
	UpdateById(req *request.ReqUpdateEmployee, employeeId int) (*response.ResEmployee, error)
	DeleteById(employeeId int) error
	GetById(nik int) (*response.ResEmployee, error)
	UpdatePasswordById(req *request.ReqUpdatePassword, employeeId int) (*response.ResEmployee, error)
	// GetSalaryByNik(employerNik int) ([]dto.ResSalary, error)
}

type PositionService interface {
	Create(req *request.ReqPosition) (*response.ResPosition, error)
	UpdateById(req *request.ReqPosition, positionId int) (*response.ResPosition, error)
	DeleteById(positionId int) error
	GetById(positionId int) (*response.ResPosition, error)
	GetAll() ([]*response.ResPosition, error)
}

type WorkTimeService interface {
	Create(req *request.ReqWorkTime) (*response.ResWorkTime, error)
	DeleteById(wkId int) error
	UpdateById(req *request.ReqWorkTime, wkId int) (*response.ResWorkTime, error)
	GetById(wkId int) (*response.ResWorkTime, error)
	GetAll() ([]*response.ResWorkTime, error)
	UpdateActivate(condition bool) error
}

type AttendanceService interface {
	// seluruh karyawan per bulan
	// GetAttendancesByMonth(year string, month string) ([]*response.ResEmployeeAttendance, error)
	GetEmployeeAttendancesByMonth(year string, month string) ([]*response.ResEmployeeAttendance, error)

	// seluruh karyawan per hari
	GetEmployeeAttendancesByDay(date string) ([]*response.ResEmployeeAttendance, error)

	// 1 karyawan per bulan
	GetEmployeeAttendanceByEmployeeAndMonth(employeeId int, year string, month string) (*response.ResEmployeeAttendance, error)

	// 1 karyawan per hari
	GetEmployeeAttendanceByEmployeeAndDay(employeeId int, date string) (*response.ResEmployeeAttendance, error)

	CreateEmployeeAttendanceByEmployeeId(employeeId int) (*response.ResEmployeeAttendance, error)
	UpdateEmployeeAttendanceByEmployeeID(employeeId int, attendanceid int, date string) (*response.ResEmployeeAttendance, error)
	StartAttendance() error

	GetAllAttendances() ([]*response.ResAttendance, error)
	GetAttendanceById(attendanceId int) (*response.ResAttendance, error)
	UpdateAttendancePenalty(AttendanceId int, penalty float64) (*response.ResAttendance, error)
}

// type AttendanceService interface {
// 	// seluruh karyawan per bulan
// 	GetAllEmployeeAttendancesByMonth(year string, month string) ([]*response.ResEmployeeAttendance, error)

// 	// seluruh karyawan per hari
// 	GetAllEmployeeAttendanceByDay(date string) ([]*response.ResEmployeeAttendance, error)

// 	// 1 karyawan per bulan
// 	GetAllAttendanceByEmployeeIdAndMonth(employeeId int, year string, month string) (*response.ResEmployeeAttendance, error)

// 	// 1 karyawan per hari
// 	GetByWithEmployeeIdAndDay(employeeId int, date string) (*response.ResEmployeeAttendance, error)

// 	AddByEmployeeId(employeeId int) (*response.ResEmployeeAttendance, error)
// 	UpdateByEmployeeId(employeeId int, attendanceid int, date string) (*response.ResEmployeeAttendance, error)
// 	StartAttendance() error
// }

type SalaryService interface {
	AddSalaryRecap(year string, month string) ([]*response.ResSalaryRecap, error)
	GetAllSalaryByMonth(year string, month string) ([]*response.ResSalaryRecap, error)
	GetSalaryByEmployeeAndYears(employeeId int, year string) (*response.ResSalaryRecap, error)
}
