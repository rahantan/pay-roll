package handlers

import (
	"fmt"
	"net/http"
	"pay-roll/internal/config"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/dto/response"
	"pay-roll/internal/services"
	"pay-roll/internal/utils"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type EmployeeHandlerImpl struct {
	services.EmployeeService
	*validator.Validate
	*config.Config
	// utils.TokenUtil
}

func NewEmployeeHandler(emp services.EmployeeService, v *validator.Validate, conf *config.Config) EmployeeHandler {
	return &EmployeeHandlerImpl{
		EmployeeService: emp,
		Validate:        v,
		Config:          conf,
		// TokenUtil:       tl,
	}
}
func (a *EmployeeHandlerImpl) Logout(ctx *fiber.Ctx) error {
	ctx.Cookie(&fiber.Cookie{
		Name:   "token",
		MaxAge: -1,
	})
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success log out",
	})
}
func (a *EmployeeHandlerImpl) Login(ctx *fiber.Ctx) error {
	var body request.ReqLogin
	if err := ctx.BodyParser(&body); err != nil {
		return utils.ErrBadRequest
	}
	if err := a.Validate.Struct(body); err != nil {
		return err
	}
	result, err := a.EmployeeService.Login(&body)
	if err != nil {
		return err
	}
	token, err := utils.GenerateToken(result, a.Config.JWTSecretKey)
	if err != nil {
		return err
	}

	ctx.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    token,
		HTTPOnly: true,
		Expires:  time.Now().Add(time.Hour * 10),
	})
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "Success Login",
	})
}

func (e *EmployeeHandlerImpl) GetEmployeeByParamId(ctx *fiber.Ctx) error {
	employeeId, err := strconv.Atoi(ctx.Params("employeeId"))

	fmt.Println("masuk sini der")
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "employee id tidak valid")
	}
	employee, err := e.EmployeeService.GetById(employeeId)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get employee",
		Data: map[string]any{
			"employee": employee,
		},
	})
}
func (emp *EmployeeHandlerImpl) AddEmployee(ctx *fiber.Ctx) error {
	var body request.ReqRegisterEmployee
	nik, err := strconv.Atoi(ctx.FormValue("nik"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "nik harus angka")
	}
	positionId, err := strconv.Atoi(ctx.FormValue("position_id"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "position_id harus angka")
	}
	roleId, err := strconv.Atoi(ctx.FormValue("role_id"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "role_id harus angka")
	}
	wkTimeId, err := strconv.Atoi(ctx.FormValue("work_time_id"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "work_time_id harus angka")
	}
	image, err := ctx.FormFile("image")
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, err.Error())
	}
	body.Nik = nik
	body.Name = ctx.FormValue("name")
	body.Email = ctx.FormValue("email")
	body.Gender = ctx.FormValue("gender")
	body.Status = ctx.FormValue("status")
	body.Password = ctx.FormValue("password")
	body.ConfirmPassword = ctx.FormValue("confirm_password")
	body.Image = image
	body.PositionId = positionId
	body.RoleId = roleId
	body.WorkTimeId = wkTimeId

	if err := ctx.BodyParser(&body); err != nil {
		return utils.ErrBadRequest
	}
	if err := emp.Validate.Struct(body); err != nil {
		return err
	}
	result, err := emp.EmployeeService.Add(&body)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "Success Create Employee",
		Data: map[string]any{
			"employee": result,
		},
	})
}
func (emp *EmployeeHandlerImpl) GetAllEmployee(ctx *fiber.Ctx) error {
	employees, err := emp.EmployeeService.GetAll()
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "Success Get Employees",
		Data: map[string]any{
			"employee": employees,
		},
	})
}
func (emp *EmployeeHandlerImpl) UpdateEmployeeById(ctx *fiber.Ctx) error {
	fmt.Println("update")
	employeeId, err := strconv.Atoi(ctx.Params("employeeId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "employee id tidak valid")
	}
	var body request.ReqUpdateEmployee
	nik, err := strconv.Atoi(ctx.FormValue("nik"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "nik harus angka")
	}
	positionId, err := strconv.Atoi(ctx.FormValue("position_id"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "position_id harus angka")
	}
	roleId, err := strconv.Atoi(ctx.FormValue("role_id"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "role_id harus angka")
	}
	wkTimeId, err := strconv.Atoi(ctx.FormValue("work_time_id"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "work_time_id harus angka")
	}
	image, err := ctx.FormFile("image")
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, err.Error())
	}
	body.Nik = nik
	body.Name = ctx.FormValue("name")
	body.Email = ctx.FormValue("email")
	body.Gender = ctx.FormValue("gender")
	body.Status = ctx.FormValue("status")
	body.Image = image
	body.PositionId = positionId
	body.RoleId = roleId
	body.WorkTimeId = wkTimeId

	if err := emp.Validate.Struct(body); err != nil {
		return err
	}
	result, err := emp.EmployeeService.UpdateById(&body, employeeId)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success update employee",
		Data: map[string]any{
			"employee": result,
		},
	})
}
func (emp *EmployeeHandlerImpl) DeleteEmployeeById(ctx *fiber.Ctx) error {
	employeeId, err := strconv.Atoi(ctx.Params("employeeId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "employee id tidak valid")
	}
	err = emp.EmployeeService.DeleteById(employeeId)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success delete Employee",
	})
}

func (emp *EmployeeHandlerImpl) GetEmployeeByLocalId(ctx *fiber.Ctx) error {

	getEmployee := ctx.Locals("employee").(response.ResLogin)

	employee, err := emp.EmployeeService.GetById(getEmployee.Id)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get employee",
		Data: map[string]any{
			"employee": employee,
		},
	})
}

func (emp *EmployeeHandlerImpl) UpdatePasswordEmployeeById(ctx *fiber.Ctx) error {
	getEmployee := ctx.Locals("employee").(response.ResLogin)
	var body request.ReqUpdatePassword
	if err := ctx.BodyParser(&body); err != nil {
		return utils.ErrBadRequest
	}
	if err := emp.Validate.Struct(body); err != nil {
		return err
	}
	employee, err := emp.EmployeeService.UpdatePasswordById(&body, getEmployee.Id)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success update password",
		Data: map[string]any{
			"employee": employee,
		},
	})
}
