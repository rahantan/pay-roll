package response

type ResPosition struct {
	Id                 int     `json:"id"`
	Title              string  `json:"title"`
	Salary             float64 `json:"salary,omitempty"`
	TransportAllowance float64 `json:"transport_allowance,omitempty"`
	MealAllowance      float64 `json:"meal_allowance,omitempty"`
}
