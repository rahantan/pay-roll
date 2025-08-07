package request

type ReqWorkTime struct {
	Title     string `json:"title" validate:"required,min=3,max=20"`
	StartTime string `json:"start_time" validate:"required"`
	EndTime   string `json:"end_time" validate:"required"`
}
