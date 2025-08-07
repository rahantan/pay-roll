package exception

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/models"
)

func ResWorkTime(result *models.WorkTime) *response.ResWorkTime {
	return &response.ResWorkTime{
		Id:        result.Id,
		Title:     result.Title,
		StartTime: result.StartTime,
		EndTime:   result.EndTimeime,
		IsActive:  result.IsActive,
	}
}
