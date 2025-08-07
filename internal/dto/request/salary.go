package request

type ReqAddSalaryRecap struct {
	EmployeeId      int
	PositionId      int
	TotalPresent    int
	TotalAbsent     int
	TotalSick       int
	TotalDays       int
	TotalDeductions float64
	TotalSalary     float64
	Date            string
}
