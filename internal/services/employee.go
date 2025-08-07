package services

import (
	"net/http"
	"os"

	"pay-roll/internal/dto/request"
	"pay-roll/internal/dto/response"
	"pay-roll/internal/repositories"
	"pay-roll/internal/services/exception"
	"pay-roll/internal/utils"

	"golang.org/x/crypto/bcrypt"
)

type EmployeeServiceImpl struct {
	repositories.EmployeeRepository
}

func NewEmployeeService(r repositories.EmployeeRepository) EmployeeService {
	return &EmployeeServiceImpl{
		EmployeeRepository: r,
	}
}

func (e *EmployeeServiceImpl) Login(req *request.ReqLogin) (*response.ResLogin, error) {

	result, err := e.EmployeeRepository.GetByField("email", req.Email)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(result.Employee.Password), []byte(req.Password)); err != nil {
		return nil, utils.ErrBadPassword
	}

	return &response.ResLogin{
		Id:    result.Employee.Id,
		Email: result.Employee.Email,
		ResRole: &response.ResRole{
			Id:    result.RoleId,
			Title: result.RoleTitle,
		},
	}, nil
}

func (e *EmployeeServiceImpl) Add(req *request.ReqRegisterEmployee) (*response.ResEmployee, error) {

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	req.Password = string(hash)

	filePath, err := utils.UploadImage(req.Image)
	if err != nil {
		return nil, err
	}

	result, err := e.EmployeeRepository.Create(req)
	if err != nil {
		os.Remove(filePath)
		return nil, err
	}

	return exception.ResEmployee(result), nil
}

func (e *EmployeeServiceImpl) GetAll() ([]*response.ResEmployee, error) {

	result, err := e.EmployeeRepository.GetAll()
	if err != nil {
		return nil, err
	}

	employees := []*response.ResEmployee{}
	for _, emp := range result {
		employees = append(employees, exception.ResEmployee(emp))
	}

	return employees, nil
}
func (e *EmployeeServiceImpl) GetDetailEmployees() ([]*response.ResEmployee, error) {

	result, err := e.EmployeeRepository.GetAll()
	if err != nil {
		return nil, err
	}

	employees := []*response.ResEmployee{}
	for _, emp := range result {
		employees = append(employees, exception.ResEmployee(emp))
	}

	return employees, nil
}
func (e *EmployeeServiceImpl) UpdatePasswordById(req *request.ReqUpdatePassword, employeeId int) (*response.ResEmployee, error) {

	emp, err := e.EmployeeRepository.GetByField("id", employeeId)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(emp.Employee.Password), []byte(req.OldPassword)); err != nil {
		return nil, utils.ErrBadPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)

	req.NewPassword = string(hash)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	req.OldPassword = string(hash)

	result, err := e.EmployeeRepository.UpdatePasswordById(req, employeeId)
	if err != nil {
		return nil, err
	}

	return exception.ResEmployee(result), nil

}
func (e *EmployeeServiceImpl) UpdateById(req *request.ReqUpdateEmployee, employeeId int) (*response.ResEmployee, error) {

	emp, err := e.EmployeeRepository.GetByField("id", employeeId)
	if err != nil {
		return nil, err
	}

	filePath, err := utils.UploadImage(req.Image)
	if err != nil {
		return nil, err
	}

	result, err := e.EmployeeRepository.UpdateById(req, employeeId)
	if err != nil {
		os.Remove(filePath)
		return nil, err
	}

	if emp.Image != "default.jpg" {
		if err := os.Remove("./assets/upload/img/" + emp.Image); err != nil {
			return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
		}
	}

	return exception.ResEmployee(result), nil
}
func (e *EmployeeServiceImpl) GetById(employeeId int) (*response.ResEmployee, error) {

	result, err := e.EmployeeRepository.GetByField("id", employeeId)
	if err != nil {
		return nil, err
	}

	return exception.ResEmployee(result), nil
}
func (e *EmployeeServiceImpl) DeleteById(employeeId int) error {

	if err := e.EmployeeRepository.DeleteById(employeeId); err != nil {
		return err
	}

	return nil
}

// func (e *EmployerServiceImpl) GetSalaryByNik(employerNik int) ([]response.ResSalary, error) {
// 	result, err := e.EmployerRepositoriy.GetSalaryByNik(employerNik)
// 	if err != nil {
// 		return nil, err
// 	}
// 	var salaries []response.ResSalary
// 	for _, s := range result {
// 		salary := response.ResSalary{
// 			Salary:             s.PositionSalary,
// 			TotalSalary:        s.Attendance.TotalSalary,
// 			TransportAllowance: s.PositionTransportAllowance,
// 			MealAllowance:      s.PositionMealAllowance,
// 		}
// 		salaries = append(salaries, salary)
// 	}
// 	return salaries, nil
// }
