package models

type Employee struct {
	Id         int    `db:"id"`
	Nik        int    `db:"nik"`
	Name       string `db:"name"`
	Email      string `db:"email"`
	Gender     string `db:"gender"`
	CreatedAt  string `db:"created_at"`
	Status     string `db:"status"`
	Image      string `db:"image"`
	Password   string `db:"password"`
	PositionId int    `db:"position_id"`
	RoleId     int    `db:"role_id"`
}

type Role struct {
	Id    int `db:"id"`
	Title int `db:"title"`
}
type Position struct {
	Id                 int     `db:"id"`
	Title              string  `db:"title"`
	Salary             float64 `db:"salary"`
	TransportAllowance float64 `db:"transport_allowance"`
	MealAllowance      float64 `db:"meal_allowance"`
}
type WorkTime struct {
	Id         int    `db:"id"`
	Title      string `db:"title"`
	StartTime  string `db:"start_time"`
	EndTimeime string `db:"end_time"`
	IsActive   bool   `db:"is_active"`
}

type Attendance struct {
	Id      int     `db:"id"`
	Status  string  `db:"status"`
	Penalty float64 `db:"penalty"`
}
type AttendanceEmployees struct {
	Id           int    `db:"id"`
	AttendanceId int    `db:"attendance_id"`
	EmployeeId   int    `db:"employee_id"`
	Date         string `db:"date"`
	UpdatedAt    string `db:"updated_at"`
}

type SalaryRecap struct {
	Id              int     `db:"id"`
	EmployeeId      int     `db:"employee_id"`
	PositionId      int     `db:"position_id"`
	TotalDays       int     `db:"total_days"`
	TotalPresent    int     `db:"total_present"`
	TotalAbsent     int     `db:"total_absent"`
	TotalSick       int     `db:"total_sick"`
	TotalDeductions float64 `db:"total_deductions"`
	TotalSalary     float64 `db:"total_salary"`
	RecapDate       string  `db:"recap_date"`
}
