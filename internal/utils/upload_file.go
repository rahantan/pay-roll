package utils

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

func UploadImage(file *multipart.FileHeader) (string, error) {
	soucreFile, err := file.Open()
	if err != nil {
		return "", nil
	}
	defer soucreFile.Close()

	path := "./assets/upload/img/"
	allowedExt := map[string]bool{
		".jpg": true,
		".png": true,
	}
	ext := filepath.Ext(filepath.Ext(file.Filename))
	if !allowedExt[ext] {
		return "", ErrImageInvalidExt
	}

	file.Filename = uuid.NewString() + ext
	dst, err := os.Create(path + file.Filename)
	if err != nil {
		return "", NewErrUtil(http.StatusInternalServerError, ServerErrorStr, "gagal membuat path")
	}
	defer dst.Close()
	_, err = io.Copy(dst, soucreFile)
	if err != nil {
		return "", NewErrUtil(http.StatusInternalServerError, ServerErrorStr, fmt.Sprintf("destinasi %s tidak ditemukan", err.Error()))
	}
	return path + file.Filename, nil
}
