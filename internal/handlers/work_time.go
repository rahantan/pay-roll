package handlers

import (
	"net/http"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/dto/response"
	"pay-roll/internal/services"
	"pay-roll/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type WorkTimeHandlerImpl struct {
	services.WorkTimeService

	*validator.Validate
}

func NewWorkTimeHandler(wt services.WorkTimeService, v *validator.Validate) WorkTimeHandler {
	return &WorkTimeHandlerImpl{
		WorkTimeService: wt,
		Validate:        v,
	}
}

// jam kerja
func (wt *WorkTimeHandlerImpl) GetAllWorkTime(ctx *fiber.Ctx) error {
	result, err := wt.WorkTimeService.GetAll()
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get all work time",
		Data: map[string]any{
			"work_time": result,
		},
	})
}
func (wt *WorkTimeHandlerImpl) GetWorkTimeByIdParam(ctx *fiber.Ctx) error {
	wtId, err := strconv.Atoi(ctx.Params("wtId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "invalid work time id")
	}
	result, err := wt.WorkTimeService.GetById(wtId)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get work time",
		Data: map[string]any{
			"work_time": result,
		},
	})
}
func (wt *WorkTimeHandlerImpl) DeleteWorkTimeByIdParam(ctx *fiber.Ctx) error {
	wtId, err := strconv.Atoi(ctx.Params("wtId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "invalid work time id")
	}
	if err := wt.WorkTimeService.DeleteById(wtId); err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success delete work time",
	})
}
func (wt *WorkTimeHandlerImpl) CreateWorkTime(ctx *fiber.Ctx) error {
	var body request.ReqWorkTime
	if err := ctx.BodyParser(&body); err != nil {
		return utils.ErrBadRequest
	}
	if err := wt.Validate.Struct(body); err != nil {
		return err
	}
	result, err := wt.WorkTimeService.Create(&body)
	if err != nil {

		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success create work time",
		Data: map[string]any{
			"work_time": result,
		},
	})
}
func (wt *WorkTimeHandlerImpl) UpdateWorkTimeByIdParam(ctx *fiber.Ctx) error {
	wtId, err := strconv.Atoi(ctx.Params("wtId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "invalid work time id")
	}
	var body request.ReqWorkTime
	if err := ctx.BodyParser(&body); err != nil {
		return utils.ErrBadRequest
	}
	if err := wt.Validate.Struct(body); err != nil {
		return err
	}
	result, err := wt.WorkTimeService.UpdateById(&body, wtId)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success update work time",
		Data: map[string]any{
			"work_time": result,
		},
	})
}

func (wt *WorkTimeHandlerImpl) ActivationWorkTimes(ctx *fiber.Ctx) error {

	conditionStr := ctx.Query("condition", "false")
	if conditionStr != "true" && conditionStr != "false" {
		return utils.NewErrUtil(http.StatusBadRequest, "invalid condition", "Condition not supported")
	}

	condition := conditionStr == "true"
	if err := wt.WorkTimeService.UpdateActivate(condition); err != nil {
		return err
	}

	conStr := "de_activated"
	if condition {
		conStr = "activated"
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success " + conStr + " work times",
	})
}
