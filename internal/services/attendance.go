package services

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/services/exception"

	"pay-roll/internal/models"
	"pay-roll/internal/repositories"
	"pay-roll/internal/utils"
	"time"
)

type AttendanceServiceImpl struct {
	repositories.AttendanceRepository
	repositories.EmployeeRepository
}

func NewAttendanceService(at repositories.AttendanceRepository, emp repositories.EmployeeRepository) AttendanceService {
	return &AttendanceServiceImpl{
		AttendanceRepository: at,
		EmployeeRepository:   emp,
	}
}

// seluruh karyawan per bulan
func (a *AttendanceServiceImpl) GetEmployeeAttendancesByMonth(year string, month string) ([]*response.ResEmployeeAttendance, error) {

	result, err := a.AttendanceRepository.GetEmployeeAttendancesByMonth(year, month)
	if err != nil {
		return nil, err
	}

	grouped := make(map[int][]*models.JoinAttendanceEmployee)
	for _, rec := range result {
		grouped[rec.EmployeeId] = append(grouped[rec.EmployeeId], rec)
	}

	var resEas []*response.ResEmployeeAttendance
	for _, result := range grouped {
		attendances := exception.BuildAttendanceResponseAndSummary(result)
		resEas = append(resEas, &response.ResEmployeeAttendance{
			EmployeeId:   result[0].EmployeeId,
			EmployeeName: result[0].EmployeeName,

			Attendances: attendances,
		})
	}

	return resEas, nil
}

// 1 karyawan per bulan
func (a *AttendanceServiceImpl) GetEmployeeAttendanceByEmployeeAndMonth(employeeId int, year string, month string) (*response.ResEmployeeAttendance, error) {

	result, err := a.AttendanceRepository.GetEmployeeAttendancesByEmployeeIdAndMonth(employeeId, year, month)
	if err != nil {
		return nil, err
	}

	attendances := exception.BuildAttendanceResponseAndSummary(result)

	return &response.ResEmployeeAttendance{
		EmployeeId:   result[0].AttendanceEmployees.EmployeeId,
		EmployeeName: result[0].EmployeeName,
		Attendances:  attendances,
	}, nil
}

// seluruh karyawan per hari
func (a *AttendanceServiceImpl) GetEmployeeAttendancesByDay(date string) ([]*response.ResEmployeeAttendance, error) {

	records, err := a.AttendanceRepository.GetEmployeeAttendancesByDay(date)
	if err != nil {
		return nil, err
	}

	var eats []*response.ResEmployeeAttendance
	for _, result := range records {
		eats = append(eats, exception.ResEmployeeAttendances(result))
	}

	return eats, nil
}

// 1 karyawan perhari
func (a *AttendanceServiceImpl) GetEmployeeAttendanceByEmployeeAndDay(employeeId int, date string) (*response.ResEmployeeAttendance, error) {

	result, err := a.AttendanceRepository.GetEmployeeAttendanceByEmployeeIdAndDay(employeeId, date)
	if err != nil {
		return nil, err
	}

	return exception.ResEmployeeAttendances(result), nil
}

// mulai aktifkan masa absen hari ini
func (a *AttendanceServiceImpl) StartAttendance() error {

	rows, err := a.EmployeeRepository.GetAll()
	if err != nil {
		return err
	}
	var empId []int
	// var wkTimeId int
	for _, emp := range rows {
		if emp.WorkTimeIsActive {
			empId = append(empId, emp.Employee.Id)
			// wkTimeId = emp.WorkTimeId
		}
	}

	_, err = a.AttendanceRepository.StartAllEmployeeAttendances(empId)
	if err != nil {
		return err
	}

	return nil
}

// karyawan melakukan absen hanya sekali, dan kalau sudah absen maka dikembalikan dengan data yang sudah ada
func (a *AttendanceServiceImpl) CreateEmployeeAttendanceByEmployeeId(employeeId int) (*response.ResEmployeeAttendance, error) {

	exist, _ := a.AttendanceRepository.GetEmployeeAttendanceByEmployeeIdAndDay(employeeId, time.Now().Format(utils.FormatYearMonthDay))
	if exist != nil && exist.AttendanceId == 3 {
		return exception.ResEmployeeAttendances(exist), nil
	}

	result, err := a.AttendanceRepository.UpdateEmployeeAttendanceByEmployeeId(employeeId, 3, time.Now().Format(utils.FormatYearMonthDay))
	if err != nil {
		return nil, err
	}

	return exception.ResEmployeeAttendances(result), nil
}

// hanya admin yg boleh update
func (a *AttendanceServiceImpl) UpdateEmployeeAttendanceByEmployeeID(employeeId int, attendanceid int, date string) (*response.ResEmployeeAttendance, error) {

	result, err := a.AttendanceRepository.UpdateEmployeeAttendanceByEmployeeId(employeeId, attendanceid, date)
	if err != nil {
		return nil, err
	}

	return exception.ResEmployeeAttendances(result), nil
}

func (a *AttendanceServiceImpl) GetAllAttendances() ([]*response.ResAttendance, error) {
	results, err := a.AttendanceRepository.GetAllAttendances()
	if err != nil {
		return nil, err
	}
	var attedances []*response.ResAttendance
	for _, result := range results {
		attedances = append(attedances, exception.ResAttendance(result))
	}
	return attedances, nil
}
func (a *AttendanceServiceImpl) GetAttendanceById(attendanceId int) (*response.ResAttendance, error) {
	result, err := a.AttendanceRepository.GetAttendanceById(attendanceId)
	if err != nil {
		return nil, err
	}
	return exception.ResAttendance(result), nil
}
func (a *AttendanceServiceImpl) UpdateAttendancePenalty(attendanceId int, penalty float64) (*response.ResAttendance, error) {
	result, err := a.AttendanceRepository.UpdateAttendancePenalty(attendanceId, penalty)
	if err != nil {
		return nil, err
	}
	return exception.ResAttendance(result), nil
}
