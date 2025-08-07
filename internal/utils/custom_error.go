package utils

import (
	"fmt"
	"net/http"

	"pay-roll/internal/dto/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AppError struct {
	Message    string
	Detail     string
	StatusCode int
}

func (a *AppError) Error() string {
	fmt.Println("detail: ", a.Detail)
	return a.Message
}
func NewErrUtil(code int, message string, detail string) *AppError {
	return &AppError{
		StatusCode: code,
		Message:    message,
		Detail:     detail,
	}
}

const (
	BadRequestStr        = "bad request"
	NotfoundStr          = "not found"
	UnauthorizedStr      = "unauthorized"
	ServerErrorStr       = "internal server error"
	InvalidParamStr      = "invalid params"
	InvalidQueryParamStr = "invalid query params"
)

var (
	ErrEmailNotFound = NewErrUtil(http.StatusNotFound, NotfoundStr, "email tidak ditemukan")
	ErrIdNotFound    = NewErrUtil(http.StatusNotFound, NotfoundStr, "id tidak ditemukan")

	ErrInvalidToken      = NewErrUtil(http.StatusUnauthorized, UnauthorizedStr, "token tidak valid atau tidak ada")
	ErrInvalidParseToken = NewErrUtil(http.StatusUnauthorized, UnauthorizedStr, "Algoritma signiture tidak valid")
	ErrUnauthorized      = NewErrUtil(http.StatusUnauthorized, UnauthorizedStr, "silahkan login dulu")
	ErrForbidden         = NewErrUtil(http.StatusForbidden, UnauthorizedStr, "akses tidak di izinkan")

	ErrInternalServer = NewErrUtil(http.StatusInternalServerError, ServerErrorStr, "terjadi kesalahan server")
	ErrGenerateToken  = NewErrUtil(http.StatusInternalServerError, ServerErrorStr, "gagal generate token")

	ErrBadRequest = NewErrUtil(http.StatusBadRequest, BadRequestStr, "request tidak valid")
	// ErrInvalidDate            = NewErrUtil(http.StatusBadRequest, BadRequestStr, "invalid date must yy:mm:hh")
	ErrBadPassword            = NewErrUtil(http.StatusBadRequest, BadRequestStr, "password salah")
	ErrEmailAlreadyRegistered = NewErrUtil(http.StatusBadRequest, BadRequestStr, "email sudah terdaftar")
	ErrImageInvalidExt        = NewErrUtil(http.StatusBadRequest, BadRequestStr, "ekstensi tidak valid harus .jpg/.png")

	ErrInvalidYearQuery         = NewErrUtil(http.StatusBadRequest, InvalidQueryParamStr, "date must be 'yyyy'")
	ErrInvalidYearMonthQuery    = NewErrUtil(http.StatusBadRequest, InvalidQueryParamStr, "date must be 'yyyy:mm'")
	ErrInvalidYearMonthDayQuery = NewErrUtil(http.StatusBadRequest, InvalidQueryParamStr, "date must be 'yyyy:mm:dd'")

	ErrInvalidIdParam = NewErrUtil(http.StatusBadRequest, InvalidParamStr, "id must be number")
)

func ErrorHandler(ctx *fiber.Ctx, err error) error {
	if validationErr, ok := err.(validator.ValidationErrors); ok {
		listErr := make(map[string]string)
		for _, fieldErr := range validationErr {
			switch fieldErr.Tag() {
			case "email":
				listErr[fieldErr.Field()] = fmt.Sprintf("%s tidak valid", fieldErr.Field())
			case "required":
				listErr[fieldErr.Field()] = fmt.Sprintf("%s tidak boleh kosong", fieldErr.Field())
			case "min":
				listErr[fieldErr.Field()] = fmt.Sprintf("%s minimal %s karakter", fieldErr.Field(), fieldErr.Param())
			case "max":
				listErr[fieldErr.Field()] = fmt.Sprintf("%s maksimal %s karakter", fieldErr.Field(), fieldErr.Param())
			case "eqfield":
				listErr[fieldErr.Field()] = fmt.Sprintf("kolom %s tidak sama dengan password", fieldErr.Field())
			default:
				listErr[fieldErr.Field()] = fmt.Sprintf("%s tidak valid", fieldErr.Field())
			}
		}
		return ctx.Status(http.StatusBadRequest).JSON(response.StandardResponse{
			Message: "validation error",
			Error:   listErr,
		})
	}
	if resErr, ok := err.(*AppError); ok {
		if resErr.StatusCode == http.StatusInternalServerError {
			fmt.Println("detail: " + err.Error())
			return ctx.Status(resErr.StatusCode).JSON(response.StandardResponse{
				Message: resErr.Message,
			})
		}
		return ctx.Status(resErr.StatusCode).JSON(response.StandardResponse{
			Message: resErr.Message,
			Error:   resErr.Detail,
		})
	}
	fmt.Println("error anomali: " + err.Error())
	return ctx.Status(ErrInternalServer.StatusCode).JSON(response.StandardResponse{
		Message: "internal server error",
	})
}
