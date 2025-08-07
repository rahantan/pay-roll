package request

type ReqPosition struct {
	Title              string  `json:"title" validate:"required,min=3,max=20"`
	TransportAllowance float64 `json:"transport_allowance" validate:"required"`
	MealAllowance      float64 `json:"meal_allowance" validate:"required"`
	Salary             float64 `json:"salary" validate:"required"`
}
