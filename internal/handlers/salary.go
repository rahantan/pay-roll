package handlers

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/services"
	"pay-roll/internal/utils"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type SalaryHandlerImpl struct {
	services.SalaryService
	*validator.Validate
}

func NewSalaryHandler(s services.SalaryService, v *validator.Validate) SalaryHandler {
	return &SalaryHandlerImpl{
		SalaryService: s,
		Validate:      v,
	}
}

// menambahkan recap gaji perbulan ok (seluruh perbulan)
func (s *SalaryHandlerImpl) AddSalaryRecaps(ctx *fiber.Ctx) error {
	dateStr := ctx.Query("date")

	date, err := time.Parse(utils.FormatYearMonth, dateStr)
	if err != nil {
		return utils.ErrInvalidYearMonthQuery
	}

	result, err := s.SalaryService.AddSalaryRecap(date.Format(utils.FormatYearOnly), date.Format(utils.FormatMonthOnly))
	if err != nil {
		return err
	}

	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success add recap salary",
		Data: map[string]any{
			"recaps": result,
		},
	})
}

// seluruh karyawan per bulan (admin)
func (s *SalaryHandlerImpl) GetAllSalaryRecapsByMonth(ctx *fiber.Ctx) error {
	dateStr := ctx.Query("date")

	date, err := time.Parse(utils.FormatYearMonth, dateStr)
	if err != nil {
		return utils.ErrInvalidYearMonthQuery
	}

	year := date.Format(utils.FormatYearOnly)
	month := date.Format(utils.FormatMonthOnly)

	result, err := s.SalaryService.GetAllSalaryByMonth(year, month)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success add recap salary",
		Data: map[string]any{
			"recaps": result,
		},
	})
}

// 1 karyawan per tahun
func (s *SalaryHandlerImpl) GetSalariesByEmployeeAndYears(ctx *fiber.Ctx) error {
	employeeId := ctx.Locals("employee").(response.ResLogin)

	dateStr := ctx.Query("date")

	date, err := time.Parse(utils.FormatYearOnly, dateStr)
	if err != nil {
		return utils.ErrInvalidYearQuery
	}
	result, err := s.SalaryService.GetSalaryByEmployeeAndYears(employeeId.Id, date.Format(utils.FormatYearOnly))
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success add recap salary",
		Data: map[string]any{
			"recaps": result,
		},
	})

}
