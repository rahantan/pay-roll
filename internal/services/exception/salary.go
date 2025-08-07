package exception

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/models"
)

func ResSalarySummaries(result []*models.JoinSalaryRecapEmployee) []*response.ResSummary {
	var summaries []*response.ResSummary
	for _, summary := range result {
		summaries = append(summaries, &response.ResSummary{
			TotalDays:       summary.SalaryRecap.TotalDays,
			TotalPresent:    summary.SalaryRecap.TotalPresent,
			TotalAbsent:     summary.SalaryRecap.TotalAbsent,
			TotalSick:       summary.SalaryRecap.TotalSick,
			TotalDeductions: summary.SalaryRecap.TotalDeductions,
			TotalSalary:     summary.SalaryRecap.TotalSalary,
			RecapDate:       summary.RecapDate,
		})
	}
	return summaries
}
func ResRecapSalarySummaryByGrouped(result []*models.JoinSalaryRecapEmployee) []*response.ResSalaryRecap {
	grouped := make(map[int][]*models.JoinSalaryRecapEmployee)
	for _, group := range result {
		grouped[group.EmployeeId] = append(grouped[group.EmployeeId], group)
	}

	var rsps []*response.ResSalaryRecap
	for _, result := range grouped {
		rsps = append(rsps, &response.ResSalaryRecap{
			EmployeeId:   result[0].EmployeeId,
			EmployeeName: result[0].EmployeeName,
			Salary:       result[0].Salary,
			Summary:      ResSalarySummaries(result),
		})
	}
	return rsps
}
