package repositories

import (
	"pay-roll/internal/dto/request"
	"pay-roll/internal/models"
)

type EmployeeRepository interface {
	Create(req *request.ReqRegisterEmployee) (*models.JoinEmployeePositionRole, error)

	UpdateById(req *request.ReqUpdateEmployee, employeeId int) (*models.JoinEmployeePositionRole, error)

	DeleteById(employeeId int) error

	GetAll() ([]*models.JoinEmployeePositionRole, error)

	GetPositionById(employeeId int) (*models.Employee, error)

	GetByField(field string, value any) (*models.JoinEmployeePositionRole, error)

	UpdatePasswordById(req *request.ReqUpdatePassword, employeeId int) (*models.JoinEmployeePositionRole, error)

	// GetSalaryById(employerId int) ([]*models.JoinAttendanceEmployerPosition, error)
}

type PositionRepository interface {
	Create(req *request.ReqPosition) (*models.Position, error)

	UpdateById(req *request.ReqPosition, positionId int) (*models.Position, error)

	DeleteById(positionId int) error

	GetById(positionId int) (*models.Position, error)

	GetAll() ([]*models.Position, error)
}

type WorkTimeRepository interface {
	Create(req *request.ReqWorkTime) (*models.WorkTime, error)

	GetAll() ([]*models.WorkTime, error)

	GetById(wkId int) (*models.WorkTime, error)

	UpdateById(req *request.ReqWorkTime, wkId int) (*models.WorkTime, error)

	DeleteById(wkId int) error

	UpdateActivate(condition bool) error
}

type AttendanceRepository interface {
	GetEmployeeAttendancesByMonth(year string, month string) ([]*models.JoinAttendanceEmployee, error)

	GetEmployeeAttendancesByDay(date string) ([]*models.JoinAttendanceEmployee, error)

	GetEmployeeAttendancesByEmployeeIdAndMonth(employeeId int, year, month string) ([]*models.JoinAttendanceEmployee, error)

	GetEmployeeAttendanceByEmployeeIdAndDay(employeeId int, date string) (*models.JoinAttendanceEmployee, error)

	UpdateEmployeeAttendanceByEmployeeId(employeeId int, attendanceId int, date string) (*models.JoinAttendanceEmployee, error)

	StartAllEmployeeAttendances(employeeId []int) ([]*models.JoinAttendanceEmployee, error)
	// AddByEmployeeId(employeeId int, attendanceid int) (*models.JoinAttendanceEmployee, error)

	GetAllAttendances() ([]*models.Attendance, error)
	GetAttendanceById(attendanceId int) (*models.Attendance, error)
	UpdateAttendancePenalty(AttendanceId int, penalty float64) (*models.Attendance, error)
}

type SalaryRepository interface {
	AddSalaryRecap(req []*request.ReqAddSalaryRecap) ([]*models.JoinSalaryRecapEmployee, error)

	GetAllRecapSalaryByMounts(year string, month string) ([]*models.JoinSalaryRecapEmployee, error)

	GetSalaryByEmployeeAndYears(employeeId int, year string) ([]*models.JoinSalaryRecapEmployee, error)
}
