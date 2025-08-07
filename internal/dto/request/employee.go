package request

import "mime/multipart"

type ReqLogin struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
type ReqUpdatePassword struct {
	OldPassword        string `json:"old_password" validate:"required,min=5"`
	NewPassword        string `json:"new_password" validate:"required,min=5"`
	NewConfirmPassword string `json:"new_confirm_password" validate:"required,min=5,eqfield=NewPassword"`
}
type ReqRegisterEmployee struct {
	Nik             int                   `form:"nik" validate:"required,min=10"`
	Name            string                `form:"name" validate:"required,min=3"`
	Email           string                `form:"email" validate:"required,email,min=3"`
	Gender          string                `form:"gender" validate:"required"`
	Status          string                `form:"status" validate:"required"`
	Image           *multipart.FileHeader `form:"image" validate:"required"`
	Password        string                `form:"password" validate:"required,min=5"`
	ConfirmPassword string                `form:"confirm_password" validate:"required,min=5,eqfield=Password"`
	PositionId      int                   `form:"position_id" validate:"required"`
	RoleId          int                   `form:"role_id" validate:"required"`
	WorkTimeId      int                   `form:"work_time_id" validate:"required"`
}
type ReqUpdateEmployee struct {
	Nik        int                   `form:"nik" validate:"required,min=10"`
	Name       string                `form:"name" validate:"required,min=3"`
	Email      string                `form:"email" validate:"required,email,min=3"`
	Gender     string                `form:"gender" validate:"required"`
	Status     string                `form:"status" validate:"required"`
	Image      *multipart.FileHeader `form:"image" validate:"required"`
	PositionId int                   `form:"position_id" validate:"required"`
	WorkTimeId int                   `form:"work_time_id" validate:"required"`
	RoleId     int                   `form:"role_id" validate:"required"`
}
