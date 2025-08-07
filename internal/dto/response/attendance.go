package response

// type ResAttendance struct {
// 	Status  string `json:"status"`
// 	Penalty string `json:"penalty,omitempty"`
// 	Date    string `json:"date"`
// }
// type ResEmployeeAttendance struct {
// 	EmployeeId   int    `json:"id"` //id
// 	EmployeeName string `json:"name"`
// 	Attendance   any    `json:"attendance"`
// }
type ResAttendance struct {
	Id      int     `json:"id,omitempty"`
	Date    string  `json:"date,omitempty"`
	Status  string  `json:"status"`
	Penalty float64 `json:"penalty,omitempty"`
}

type ResEmployeeAttendance struct {
	EmployeeId   int    `json:"employee_id"`
	EmployeeName string `json:"employee_name"`
	Attendances  any    `json:"attendances"`
}

// type ResEmployeeAttendance struct {
// 	EmployeeId   int    `json:"employee_id"`
// 	EmployeeName string `json:"employee_name"`
// 	*ResSummary  `json:"summary,omitempty"`
// 	Attendances  any `json:"attendances"`
// }
