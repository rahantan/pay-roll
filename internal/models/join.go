package models

// type JoinAttendanceEmployerPosition struct {
// 	EmployerNik                int     `db:"employer_nik"`
// 	EmployerName               string  `db:"employer_name"`
// 	EmployerGender             string  `db:"employer_gender"`
// 	PositionTitle              string  `db:"position_title"`
// 	PositionSalary             float64 `db:"position_salary"`
// 	PositionTransportAllowance float64 `db:"position_transport_allowance"`
// 	PositionMealAllowance      float64 `db:"position_meal_allowance"`
// 	Attendance
// }
type JoinEmployeePositionRole struct {
	Employee
	PositionTitle              string  `db:"position_title"`
	PositionSalary             float64 `db:"position_salary"`
	PositionTransportAllowance float64 `db:"position_transport_allowance"`
	PositionMealAllowance      float64 `db:"position_meal_allowance"`
	RoleTitle                  string  `db:"role_title"`
	WorkTimeId                 int     `db:"work_time_id"`
	WorkTimeTitle              string  `db:"work_time_title"`
	WorkTimeStartTime          string  `db:"work_time_start_time"`
	WorkTimeEndTime            string  `db:"work_time_end_time"`
	WorkTimeIsActive           bool    `db:"work_time_is_active"`
}

// type JoinPositionWorkTime struct {
// 	Position
// 	WorkTimeId        int    `db:"work_time_id"`
// 	WorkTimeTitle     string `db:"work_time_title"`
// 	WorkTimeStartTime string `db:"work_time_start_time"`
// 	WorkTimeEndTime   string `db:"work_time_end_time"`
// 	WorkTimeIsActive  bool   `db:"work_time_is_active"`
// }

type JoinAttendanceEmployee struct {
	*AttendanceEmployees
	AttendanceStatus  string  `db:"attendance_status"`
	AttendancePenalty float64 `db:"attendance_penalty"`
	EmployeeName      string  `db:"employee_name"`
}

type JoinSalaryRecapEmployee struct {
	EmployeeName string  `db:"employee_name"`
	Salary       float64 `db:"position_salary"`
	*SalaryRecap
}
