package repositories

import (
	"fmt"
	"net/http"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/models"
	"pay-roll/internal/utils"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type SalaryRepositoryImpl struct {
	*sqlx.DB
}

func NewSalaryRepository(db *sqlx.DB) SalaryRepository {
	return &SalaryRepositoryImpl{
		DB: db,
	}
}

// seluruh karyawan per bulan
func (s *SalaryRepositoryImpl) AddSalaryRecap(req []*request.ReqAddSalaryRecap) ([]*models.JoinSalaryRecapEmployee, error) {

	for _, r := range req {
		fmt.Printf("EmployeeId: %v, PositionId: %v, TotalPresent: %v, TotalAbsent: %v, TotalSick: %v, TotalDeductions: %v, totalDays: %v,TotalSalary: %v\n",
			r.EmployeeId, r.PositionId, r.TotalPresent, r.TotalAbsent, r.TotalSick, r.TotalDeductions, r.TotalDays, r.TotalSalary)
	}
	query := `INSERT INTO salary_recaps(
	employee_id,
	position_id,
	total_days,
	total_present,
	total_absent,
	total_sick,
	total_deductions,
	total_salary) VALUES`

	args := []any{}
	valueStr := []string{}
	for _, r := range req {
		args = append(args, r.EmployeeId, r.PositionId, r.TotalDays, r.TotalPresent, r.TotalAbsent, r.TotalSick, r.TotalDeductions, r.TotalSalary)
		valueStr = append(valueStr, "(?, ?, ?, ?, ?, ?, ?, ?)")
	}

	query += strings.Join(valueStr, ", ")

	result, err := s.DB.Exec(query, args...)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "failed to insert data")
	}
	now := time.Now()
	year := now.Format(utils.FormatYearOnly)
	month := now.Format(utils.FormatMonthOnly)
	return s.GetAllRecapSalaryByMounts(year, month)
}

// seluruh karyawan perbulan
func (s *SalaryRepositoryImpl) GetAllRecapSalaryByMounts(year string, month string) ([]*models.JoinSalaryRecapEmployee, error) {

	query := `SELECT sr.*,emp.name as employee_name,p.salary as position_salary FROM salary_recaps sr 
	JOIN employees emp ON emp.id=sr.employee_id
	JOIN positions p ON p.id=sr.position_id
	 WHERE YEAR(recap_date)=? AND MONTH(recap_date)=? `

	var jsre []*models.JoinSalaryRecapEmployee
	if err := s.DB.Select(&jsre, query, year, month); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return jsre, nil
}

// 1 karyawan pertahun
func (s *SalaryRepositoryImpl) GetSalaryByEmployeeAndYears(employeeId int, year string) ([]*models.JoinSalaryRecapEmployee, error) {

	query := "SELECT sr.*,emp.name as employee_name FROM salary_recaps sr JOIN employees emp ON emp.id=sr.employee_id WHERE sr.employee_id=? AND YEAR(sr.recap_date)=? "

	var jsre []*models.JoinSalaryRecapEmployee
	if err := s.DB.Select(&jsre, query, employeeId, year); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return jsre, nil
}

// 1 karyawan perbulan
func (s *SalaryRepositoryImpl) GetSalaryByEmployeeAndMonths(employeeId int, year string, month string) ([]*models.JoinSalaryRecapEmployee, error) {

	query := "SELECT sr.*,emp.name as employee_name FROM salary_recaps sr JOIN employees emp ON emp.id=sr.employee_id WHERE sr.employee_id=? AND YEAR(sr.recap_date)=? AND MONTH(sr.date)=?"

	var jsre []*models.JoinSalaryRecapEmployee
	if err := s.DB.Select(&jsre, query, employeeId, year, month); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return jsre, nil
}
