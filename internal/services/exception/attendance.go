package exception

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/models"
)

func ResAttendance(result *models.Attendance) *response.ResAttendance {
	return &response.ResAttendance{
		Id:      result.Id,
		Status:  result.Status,
		Penalty: result.Penalty,
	}
}
func ResEmployeeAttendances(result *models.JoinAttendanceEmployee) *response.ResEmployeeAttendance {

	return &response.ResEmployeeAttendance{
		EmployeeId:   result.EmployeeId,
		EmployeeName: result.EmployeeName,
		Attendances: response.ResAttendance{
			Status: result.AttendanceStatus,
			Date:   result.Date,
		},
	}
}
func BuildAttendanceResponseAndSummary(result []*models.JoinAttendanceEmployee) []*response.ResAttendance {
	var attedances []*response.ResAttendance
	for _, at := range result {
		attedances = append(attedances, &response.ResAttendance{
			Date:   at.Date,
			Status: at.AttendanceStatus,
		})
	}
	return attedances
}

// func BuildAttendanceResponseAndSummary(result []*models.JoinAttendanceEmployee) ([]*response.ResAttendance, *response.ResSummary) {
// 	var (
// 		attedances []*response.ResAttendance
// 		presents   int
// 		sicks      int
// 		absent     int
// 	)
// 	for _, at := range result {
// 		switch at.AttendanceStatus {
// 		case "absent":
// 			absent++
// 		case "present":
// 			presents++
// 		case "sick":
// 			sicks++
// 		}
// 		attedances = append(attedances, &response.ResAttendance{
// 			Date:   at.Date,
// 			Status: at.AttendanceStatus,
// 		})
// 	}
// 	return attedances, &response.ResSummary{
// 		TotalDays:    len(result),
// 		TotalPresent: presents,
// 		TotalSick:    sicks,
// 		TotalAbsent:  absent,
// 	}
// }
