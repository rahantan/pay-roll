package exception

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/models"
)

func ResEmployee(result *models.JoinEmployeePositionRole) *response.ResEmployee {

	return &response.ResEmployee{
		Id:     result.Employee.Id,
		Nik:    result.Employee.Nik,
		Name:   result.Employee.Name,
		Email:  result.Employee.Email,
		Gender: result.Employee.Gender,
		Status: result.Employee.Status,
		Image:  "http://127.0.0.1:8080/api/image?src=" + result.Image,
		ResPosition: &response.ResPosition{
			Id:                 result.PositionId,
			Title:              result.PositionTitle,
			Salary:             result.PositionSalary,
			MealAllowance:      result.PositionMealAllowance,
			TransportAllowance: result.PositionTransportAllowance,
		},
		ResRole: &response.ResRole{
			Id:    result.RoleId,
			Title: result.RoleTitle,
		},
		ResWorkTime: &response.ResWorkTime{
			Id:        result.WorkTimeId,
			Title:     result.WorkTimeTitle,
			StartTime: result.WorkTimeStartTime,
			EndTime:   result.WorkTimeEndTime,
			IsActive:  result.WorkTimeIsActive,
		},
	}
}
