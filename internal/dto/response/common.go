package response

type StandardResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"errors,omitempty"`
}
type ResSummary struct {
	TotalDays       int     `json:"total_days,omitempty"`
	TotalPresent    int     `json:"total_present"`
	TotalAbsent     int     `json:"total_absent"`
	TotalSick       int     `json:"total_sick"`
	TotalDeductions float64 `json:"total_deductions,omitempty"`
	TotalSalary     float64 `json:"total_salary,omitempty"`
	RecapDate       string  `json:"recap_date,omitempty"`
}
