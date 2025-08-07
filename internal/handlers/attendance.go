package handlers

import (
	"fmt"
	"net/http"
	"pay-roll/internal/dto/response"
	"pay-roll/internal/services"
	"pay-roll/internal/utils"
	"time"

	"github.com/gofiber/fiber/v2"
)

type AttendanceHandlerImpl struct {
	services.AttendanceService
}

func NewAttendanceHandler(a services.AttendanceService) AttendanceHandler {
	return &AttendanceHandlerImpl{
		AttendanceService: a,
	}
}

/*
- semua employee per bulan atau perhari done

- 1 employee per bulan (user,admin)
- 1 employee per hari (user)
*/

func (emp *AttendanceHandlerImpl) AddAttendanceByEmployee(ctx *fiber.Ctx) error {
	employee := ctx.Locals("employee").(response.ResLogin)
	result, err := emp.AttendanceService.CreateEmployeeAttendanceByEmployeeId(employee.Id)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success add attendance",
		Data:    result,
	})
}

// - semua employee per bulan atau perhari
func (emp *AttendanceHandlerImpl) GetAttendancesByDate(ctx *fiber.Ctx) error {

	fmt.Println("masuk sini")
	typeDate := ctx.Query("type", "day")
	date := ctx.Query("date", time.Now().Format(utils.FormatYearMonthDay))

	switch typeDate {
	case "day":
		if _, err := time.Parse(utils.FormatYearMonthDay, date); err != nil {
			return utils.ErrInvalidYearMonthQuery
		}
		attendances, err := emp.AttendanceService.GetEmployeeAttendancesByDay(date)
		if err != nil {
			return err
		}

		result := attendances

		return ctx.Status(200).JSON(response.StandardResponse{
			Message: "success get attendances",
			Data: map[string]any{
				"employees": result,
			},
		})
	case "month":

		date, err := time.Parse(utils.FormatYearMonth, date)
		if err != nil {
			return utils.ErrInvalidYearMonthQuery
		}

		year := date.Format(utils.FormatYearOnly)
		month := date.Format(utils.FormatMonthOnly)

		attendances, err := emp.AttendanceService.GetEmployeeAttendancesByMonth(year, month)
		if err != nil {
			return err
		}

		result := attendances
		return ctx.Status(200).JSON(response.StandardResponse{
			Message: "success get attendances",
			Data: map[string]any{
				"employees": result,
			},
		})

	default:
		return utils.NewErrUtil(http.StatusBadRequest, utils.InvalidQueryParamStr, "type must be mont or day")
	}
}

func (emp *AttendanceHandlerImpl) GetAttendanceByEmployeeAndDate(ctx *fiber.Ctx) error {

	employeeId, err := ctx.ParamsInt("employeeId")
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.InvalidParamStr, "employee id must be number or can`t be empty")
	}

	date := ctx.Query("date", time.Now().Format(utils.FormatYearMonthDay))

	result := &response.ResEmployeeAttendance{}
	typeDate := ctx.Query("type")
	switch typeDate {
	case "day":
		if _, err := time.Parse(utils.FormatYearMonthDay, date); err != nil {
			return utils.ErrInvalidYearMonthQuery
		}
		attendances, err := emp.AttendanceService.GetEmployeeAttendanceByEmployeeAndDay(employeeId, date)
		if err != nil {
			return err
		}

		result = attendances

	case "month":

		date, err := time.Parse(utils.FormatYearMonth, date)
		if err != nil {
			return utils.ErrInvalidYearMonthDayQuery
		}

		year := date.Format(utils.FormatYearOnly)
		month := date.Format(utils.FormatMonthOnly)

		attendances, err := emp.AttendanceService.GetEmployeeAttendanceByEmployeeAndMonth(employeeId, year, month)
		if err != nil {
			return err
		}

		result = attendances

	default:
		return utils.NewErrUtil(http.StatusBadRequest, utils.InvalidQueryParamStr, "type must be mont or day")
	}

	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get attendances",
		Data: map[string]any{
			"employees": result,
		},
	})

}

func (emp *AttendanceHandlerImpl) GetAttendanceByLocalEmployeeAndDate(ctx *fiber.Ctx) error {

	result := &response.ResEmployeeAttendance{}

	employee := ctx.Locals("employee").(response.ResLogin)
	date := ctx.Query("date", time.Now().Format(utils.FormatYearMonthDay))

	typeDate := ctx.Query("type")
	switch typeDate {
	case "day":
		if _, err := time.Parse(utils.FormatYearMonthDay, date); err != nil {
			return utils.ErrInvalidYearMonthQuery
		}
		attendances, err := emp.AttendanceService.GetEmployeeAttendanceByEmployeeAndDay(employee.Id, date)
		if err != nil {
			return err
		}

		result = attendances

	case "month":

		date, err := time.Parse(utils.FormatYearMonth, date)
		if err != nil {
			return utils.ErrInvalidYearMonthDayQuery
		}

		year := date.Format(utils.FormatYearOnly)
		month := date.Format(utils.FormatMonthOnly)

		attendances, err := emp.AttendanceService.GetEmployeeAttendanceByEmployeeAndMonth(employee.Id, year, month)
		if err != nil {
			return err
		}

		result = attendances

	default:
		return utils.NewErrUtil(http.StatusBadRequest, utils.InvalidQueryParamStr, "type must be mont or day")
	}

	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get attendances",
		Data: map[string]any{
			"employees": result,
		},
	})
}
