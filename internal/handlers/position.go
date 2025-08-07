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

type PositionHandlerImpl struct {
	services.PositionService
	*validator.Validate
}

func NewPositionHandler(p services.PositionService, v *validator.Validate) PositionHandler {
	return &PositionHandlerImpl{
		PositionService: p,
		Validate:        v,
	}
}

// jabatan
func (p *PositionHandlerImpl) CreatePosition(ctx *fiber.Ctx) error {
	var body request.ReqPosition
	if err := ctx.BodyParser(&body); err != nil {
		return utils.ErrBadRequest
	}
	if err := p.Validate.Struct(body); err != nil {
		return err
	}
	result, err := p.PositionService.Create(&body)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success create position",
		Data: map[string]any{
			"position": result,
		},
	})
}
func (p *PositionHandlerImpl) GetAllPosition(ctx *fiber.Ctx) error {
	positions, err := p.PositionService.GetAll()
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get all position",
		Data: map[string]any{
			"position": positions,
		},
	})
}
func (p *PositionHandlerImpl) GetPositionByIdParam(ctx *fiber.Ctx) error {
	positionId, err := strconv.Atoi(ctx.Params("positionId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "invalid position id")
	}
	positions, err := p.PositionService.GetById(positionId)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success get position",
		Data: map[string]any{
			"position": positions,
		},
	})
}
func (p *PositionHandlerImpl) DeletePositionByIdParam(ctx *fiber.Ctx) error {
	positionId, err := strconv.Atoi(ctx.Params("positionId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "invalid position id")
	}
	if err := p.PositionService.DeleteById(positionId); err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success delete position",
	})
}
func (p *PositionHandlerImpl) UpdatePositionByIdParam(ctx *fiber.Ctx) error {
	positionId, err := strconv.Atoi(ctx.Params("positionId"))
	if err != nil {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "id jabatan tidak valid atau tidak ada")
	}
	var body request.ReqPosition
	if err := ctx.BodyParser(&body); err != nil {
		return utils.ErrBadRequest
	}
	if err := p.Validate.Struct(body); err != nil {
		return err
	}
	result, err := p.PositionService.UpdateById(&body, positionId)
	if err != nil {
		return err
	}
	return ctx.Status(200).JSON(response.StandardResponse{
		Message: "success update position",
		Data: map[string]any{
			"position": result,
		},
	})
}
