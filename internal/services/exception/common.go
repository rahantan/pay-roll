package exception

import (
	"fmt"
	"net/http"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/dto/response"
	"pay-roll/internal/utils"

	"github.com/gofiber/fiber/v2"
)

//	func ResSalarySummaries(result []*models.JoinSalaryRecapEmployee) []*response.ResSummary {
//		var summaries []*response.ResSummary
//		for _, summary := range result {
//			summaries = append(summaries, &response.ResSummary{
//				TotalPresent:    summary.SalaryRecap.TotalPresent,
//				TotalAbsent:     summary.SalaryRecap.TotalAbsent,
//				TotalSick:       summary.SalaryRecap.TotalSick,
//				TotalDeductions: summary.SalaryRecap.TotalDeductions,
//				TotalSalary:     summary.SalaryRecap.TotalSalary,
//			})
//		}
//		return summaries
//	}
func LoadImage(ctx *fiber.Ctx) error {
	fileName := ctx.Query("src")
	utils.NewErrUtil(2, "", "")
	if fileName == "" {
		return utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "file parameter tidak boleh kosong")
	}
	return ctx.SendFile("./assets/upload/img/" + fileName)
}

func GenerateRequestSummaries(employees []*response.ResEmployee, employeeAttendances []*response.ResEmployeeAttendance, attendances []*response.ResAttendance) []*request.ReqAddSalaryRecap {

	employeeMap := make(map[int]*response.ResEmployee)
	for _, employee := range employees {
		employeeMap[employee.Id] = employee
	}
	attendanceMap := make(map[string]*response.ResAttendance)
	for _, attendance := range attendances {
		attendanceMap[attendance.Status] = attendance
	}

	var summaries []*request.ReqAddSalaryRecap

	for _, employeeAttendance := range employeeAttendances {
		var summary request.ReqAddSalaryRecap
		empAttenddances := employeeAttendance.Attendances.([]*response.ResAttendance)
		for _, empAttendance := range empAttenddances {
			fmt.Println(empAttendance)
			switch empAttendance.Status {
			case "absent":
				summary.TotalAbsent++
			case "present":
				summary.TotalPresent++
			case "sick":
				summary.TotalSick++
			}
		}
		summary.TotalDays = len(empAttenddances)
		summary.EmployeeId = employeeAttendance.EmployeeId
		summary.PositionId = employeeMap[employeeAttendance.EmployeeId].ResPosition.Id
		summary.TotalDeductions = (attendanceMap["absent"].Penalty * float64(summary.TotalAbsent)) + (attendanceMap["present"].Penalty * float64(summary.TotalPresent)) + (attendanceMap["sick"].Penalty * float64(summary.TotalSick))
		summary.TotalSalary = summary.TotalDeductions - employeeMap[employeeAttendance.EmployeeId].ResPosition.Salary
		summary.TotalSalary = employeeMap[employeeAttendance.EmployeeId].ResPosition.Salary
		summaries = append(summaries, &summary)
	}
	return summaries
}
