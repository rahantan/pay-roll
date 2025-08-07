package services

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/repositories"
	"pay-roll/internal/services/exception"
)

type SalaryServiceImpl struct {
	repositories.SalaryRepository
	EmployeeService
	AttendanceService
}

func NewSalaryService(s repositories.SalaryRepository, a AttendanceService, emp EmployeeService) SalaryService {
	return &SalaryServiceImpl{
		SalaryRepository:  s,
		AttendanceService: a,
		EmployeeService:   emp,
	}
}
func (s *SalaryServiceImpl) AddSalaryRecap(year string, month string) ([]*response.ResSalaryRecap, error) {

	if exist, _ := s.SalaryRepository.GetAllRecapSalaryByMounts(year, month); len(exist) > 0 {
		return exception.ResRecapSalarySummaryByGrouped(exist), nil
	}
	employees, err := s.EmployeeService.GetAll()
	if err != nil {
		return nil, err
	}

	employeeAttendances, err := s.AttendanceService.GetEmployeeAttendancesByMonth(year, month)
	if err != nil {
		return nil, err
	}
	attendances, err := s.AttendanceService.GetAllAttendances()
	if err != nil {
		return nil, err
	}

	request := exception.GenerateRequestSummaries(employees, employeeAttendances, attendances)
	result, err := s.SalaryRepository.AddSalaryRecap(request)
	if err != nil {
		return nil, err
	}

	return exception.ResRecapSalarySummaryByGrouped(result), nil
}

// seluruh karyawan perbulan
func (s *SalaryServiceImpl) GetAllSalaryByMonth(year string, month string) ([]*response.ResSalaryRecap, error) {

	result, err := s.SalaryRepository.GetAllRecapSalaryByMounts(year, month)
	if err != nil {
		return nil, err
	}

	return exception.ResRecapSalarySummaryByGrouped(result), nil
}

// 1 karyawan per tahun
func (s *SalaryServiceImpl) GetSalaryByEmployeeAndYears(employeeId int, year string) (*response.ResSalaryRecap, error) {

	result, err := s.SalaryRepository.GetSalaryByEmployeeAndYears(employeeId, year)
	if err != nil {
		return nil, err
	}

	return &response.ResSalaryRecap{
		EmployeeId:   result[0].EmployeeId,
		EmployeeName: result[0].EmployeeName,
		Summary:      exception.ResSalarySummaries(result),
	}, nil
}
