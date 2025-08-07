package response

type ResLogin struct {
	Id      int      `json:"id"`
	Email   string   `json:"email"`
	ResRole *ResRole `json:"role"`
}
type ResEmployee struct {
	Id          int          `json:"id"`
	Nik         int          `json:"nik"`
	Name        string       `json:"name"`
	Email       string       `json:"email" `
	Gender      string       `json:"gender"`
	Status      string       `json:"status"`
	Image       string       `json:"image" `
	ResWorkTime *ResWorkTime `json:"work_time,omitempty"`
	ResPosition *ResPosition `json:"position"`
	ResRole     *ResRole     `json:"role"`
}
