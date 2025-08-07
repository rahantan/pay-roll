package response

// type ResSalaryRecapTemp struct {
// 	EmployeeId      int     `json:"employee_id"`
// 	TotalPresent    int     `json:"total_present"`
// 	TotalAbsent     int     `json:"total_absent"`
// 	TotalSick       int     `json:"total_sick"`
// 	TotalDeductions float64 `json:"total_deductions"`
// 	TotalSalary     float64 `json:"total_salary"`
// 	Date            string  `json:"date"`
// }
type ResSalaryRecap struct {
	EmployeeId   int           `json:"employee_id"`
	EmployeeName string        `json:"employee_name"`
	Salary       float64       `json:"basic_salary"`
	Summary      []*ResSummary `json:"summary"`
}

// TotalPresent int `json:"total_present"`
// 	TotalAbsent  int `json:"total_absent"`
// 	TotalSick    int `json:"total_sick"`
