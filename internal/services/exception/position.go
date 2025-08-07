package exception

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/models"
)

func ResPosition(result *models.Position) *response.ResPosition {
	return &response.ResPosition{
		Id:                 result.Id,
		Title:              result.Title,
		Salary:             result.Salary,
		TransportAllowance: result.TransportAllowance,
		MealAllowance:      result.MealAllowance,
	}
}
