package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/models"
	"pay-roll/internal/utils"
	"strings"

	"github.com/jmoiron/sqlx"
)

type EmployeeRepositoryImpl struct {
	*sqlx.DB
}

func NewEmployeesRepository(db *sqlx.DB) EmployeeRepository {
	return &EmployeeRepositoryImpl{
		DB: db,
	}
}

// done
func (e *EmployeeRepositoryImpl) GetPositionById(employeeId int) (*models.Employee, error) {
	query := "SELECT * FROM employees WHERE id=?"

	var employee models.Employee
	if err := e.DB.Get(&employee, query, employeeId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.ErrIdNotFound
		}

		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return &employee, nil
}

func (e *EmployeeRepositoryImpl) GetAll() ([]*models.JoinEmployeePositionRole, error) {

	query := `SELECT 
	e.*,
	p.title as position_title,
	p.transport_allowance as position_transport_allowance,
	p.meal_allowance as position_meal_allowance,
	r.title as role_title,
	wt.id AS work_time_id,
	wt.title AS work_time_title,
	wt.start_time AS work_time_start_time,
	wt.end_time AS work_time_end_time,
	wt.is_active AS work_time_is_active

	FROM employees e
	JOIN positions p ON e.position_id=p.id
	JOIN work_times wt ON e.work_time_id=wt.id
	JOIN roles r ON e.role_id=r.id;
	`

	employees := []*models.JoinEmployeePositionRole{}
	err := e.DB.Select(&employees, query)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return employees, nil
}
func (e *EmployeeRepositoryImpl) UpdatePasswordById(req *request.ReqUpdatePassword, employeeId int) (*models.JoinEmployeePositionRole, error) {

	query := "UPDATE employees SET password=? WHERE id=?"

	result, err := e.DB.Exec(query, req.NewPassword, employeeId)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return nil, utils.ErrIdNotFound
	}

	return e.GetByField("id", employeeId)

}

func (e *EmployeeRepositoryImpl) GetByField(field string, value any) (*models.JoinEmployeePositionRole, error) {

	allowedFields := map[string]bool{
		"email": true,
		"nik":   true,
		"id":    true,
	}

	if !allowedFields[field] {
		panic(errors.New("field salah bang: " + field))
	}

	query := fmt.Sprintf(`SELECT 
		e.*, 
		p.title AS position_title,
		p.salary AS position_salary,
		p.transport_allowance AS position_transport_allowance,
		p.meal_allowance AS position_meal_allowance,
		wt.id AS work_time_id,
		wt.title AS work_time_title,
		wt.start_time AS work_time_start_time,
		wt.end_time AS work_time_end_time,
		wt.is_active AS work_time_is_active,
		r.title AS role_title
	FROM employees e
	JOIN positions p ON e.position_id = p.id
	JOIN work_times wt ON e.work_time_id=wt.id
	JOIN roles r ON e.role_id = r.id
	WHERE e.%s = ?`, field)

	employee := models.JoinEmployeePositionRole{}
	if err := e.DB.Get(&employee, query, value); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if field == "email" {
				return nil, utils.ErrEmailNotFound
			} else if field == "id" {
				return nil, utils.ErrIdNotFound
			} else {
				return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
			}
		}

		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return &employee, nil
}

func (e *EmployeeRepositoryImpl) Create(req *request.ReqRegisterEmployee) (*models.JoinEmployeePositionRole, error) {

	query := "INSERT INTO employees(nik,name,email,gender,status,image,password,position_id,role_id,work_time_id) values(?,?,?,?,?,?,?,?,?,?)"

	result, err := e.DB.Exec(query,
		req.Nik,
		req.Name,
		req.Email,
		req.Gender,
		req.Status,
		req.Image.Filename,
		req.Password,
		req.PositionId,
		req.RoleId,
		req.WorkTimeId,
	)
	if err != nil {
		if strings.Contains(err.Error(), "employees.nik") {
			return nil, utils.NewErrUtil(http.StatusConflict, utils.BadRequestStr, "NIK sudah terdaftar")
		} else if strings.Contains(err.Error(), "employees.email") {
			return nil, utils.NewErrUtil(http.StatusConflict, utils.BadRequestStr, "Email sudah terdaftar")
		} else if strings.Contains(err.Error(), "position_id") {
			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "Position id tidak ada")
		} else if strings.Contains(err.Error(), "role_id") {
			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "role id tidak ada")
		} else if strings.Contains(err.Error(), "work_time_id") {
			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "work time id tidak ada")
		}
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		fmt.Println("no rows broo")
		return nil, utils.ErrIdNotFound
	}

	return e.GetByField("email", req.Email)
}

func (e *EmployeeRepositoryImpl) DeleteById(employeeId int) error {

	query := "DELETE FROM employees WHERE id = ?"
	result, err := e.DB.Exec(query, employeeId)
	if err != nil {
		return utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return utils.ErrIdNotFound
	}

	return nil
}

func (e *EmployeeRepositoryImpl) UpdateById(req *request.ReqUpdateEmployee, employeeId int) (*models.JoinEmployeePositionRole, error) {

	query := `UPDATE employees 
	SET
	nik=?,
	name=?,
	email=?,
	gender=?,
	status=?,
	image=?,
	position_id=?,
	role_id=?,
	work_time_id=?
	WHERE id= ?
	`
	result, err := e.DB.Exec(query,
		req.Nik,
		req.Name,
		req.Email,
		req.Gender,
		req.Status,
		req.Image.Filename,
		req.PositionId,
		req.RoleId,
		employeeId,
	)
	if err != nil {
		if strings.Contains(err.Error(), "position_id") {
			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "Position id tidak ada")
		} else if strings.Contains(err.Error(), "role_id") {
			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "role id tidak ada")
		} else if strings.Contains(err.Error(), "work_time_id") {
			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "work time id tidak ada")
		}
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return nil, utils.ErrIdNotFound
	}

	return e.GetByField("id", employeeId)
}

// func (a *EmployerRepositoryImpl) GetSalaryById(employerId int) ([]*models.JoinAttendanceEmployerPosition, error) {
// 	query := `SELECT
// 	a.*,
// 	e.nik AS employer_nik,
// 	e.name AS employer_name,
// 	e.gender AS employer_gender,
// 	p.title AS position_title,
// 	p.salary AS position_salary,
// 	p.transport_allowance,
// 	p.meal_allowance
// 	FROM attendances a
// 	JOIN employers e ON a.employer_nik = e.nik
// 	JOIN positions p ON e.position_id = p.id
// 	WHERE a.id=;`
// 	var attedances []*models.JoinAttendanceEmployerPosition
// 	if err := a.DB.Select(&attedances, query, employerId); err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.NotfoundStr, "")
// 		}
// 		return nil, err
// 	}
// 	return attedances, nil
// }
