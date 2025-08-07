package response

type ResWorkTime struct {
	Id        int    `json:"id"`
	Title     string `json:"title"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	IsActive  bool   `json:"is_active"`
}
type ResEmployeeWorkTime struct {
	EmployeId    int    `json:"id"`
	EmployeName  string `json:"name"`
	*ResWorkTime `json:"work_time"`
}
