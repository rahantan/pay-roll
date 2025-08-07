package main

import (
	"pay-roll/internal/api"
	"pay-roll/internal/config"
	"pay-roll/internal/handlers"
	"pay-roll/internal/repositories"
	"pay-roll/internal/services"
	"pay-roll/internal/utils"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func main() {
	conf := config.LoadConf()
	db := config.NewConnect(conf)

	app := fiber.New(fiber.Config{
		ErrorHandler: utils.ErrorHandler,
	})
	validate := validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		tag := fld.Tag.Get("json")
		if tag == "-" {
			return ""
		}
		return strings.Split(tag, ",")[0]
	})

	// tokenUtil := utils.NewTokenUtil(conf.JWTSecretKey)
	employeeRepo := repositories.NewEmployeesRepository(db)
	workTimeRepo := repositories.NewWorkTime(db)
	attendanceRepo := repositories.NewAttendanceRepository(db)
	positionRepo := repositories.NewPositionRepository(db)
	salaryRepo := repositories.NewSalaryRepository(db)

	employeeService := services.NewEmployeeService(employeeRepo)
	attendanceService := services.NewAttendanceService(attendanceRepo, employeeRepo)
	workTimeService := services.NewWorkTimeService(workTimeRepo, attendanceService)
	positionService := services.NewPositionService(positionRepo, workTimeRepo)
	salaryService := services.NewSalaryService(salaryRepo, attendanceService, employeeService)

	// employeeHandler := handlers.NewEmployeeHandler(employeeService, validate, conf, tokenUtil)
	employeeHandler := handlers.NewEmployeeHandler(employeeService, validate, conf)
	workTimeHandler := handlers.NewWorkTimeHandler(workTimeService, validate)
	positionHandler := handlers.NewPositionHandler(positionService, validate)
	attendanceHandler := handlers.NewAttendanceHandler(attendanceService)
	salaryHandler := handlers.NewSalaryHandler(salaryService, validate)

	// authHandler := handlers.NewAuthHandler(validate, conf, employeeService)

	handler := api.Handler{
		Config:     conf,
		Employee:   employeeHandler,
		WorkTime:   workTimeHandler,
		Position:   positionHandler,
		Attendance: attendanceHandler,
		Salary:     salaryHandler,
	}
	api.NewApi(app, &handler)

	if err := app.Listen(conf.Server.ServerPort); err != nil {
		panic(err.Error())
	}
}
