package utils

import (
	"pay-roll/internal/dto/response"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JwtPayLoad struct {
	response.ResLogin
	jwt.RegisteredClaims
}

func GenerateToken(user *response.ResLogin, SECRET_KEY string) (string, error) {
	var token JwtPayLoad

	start := time.Now()
	token.RegisteredClaims = jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(start.Add(time.Duration(time.Hour * 12))),
	}
	token.ResLogin = *user
	claims, err := jwt.NewWithClaims(jwt.SigningMethodHS256, token).SignedString([]byte(SECRET_KEY))
	if err != nil {
		return "", ErrGenerateToken
	}
	return claims, nil
}

// type TokenUtil struct {
// 	SecretKey string
// }

// func NewTokenUtil(secretKey string) TokenUtil {
// 	return TokenUtil{
// 		SecretKey: secretKey,
// 	}
// }
// func (t TokenUtil) CreateToken(employee *response.ResLogin) (string, error) {
// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
// 		"employee": *employee,
// 		"expires":  time.Now().Add(time.Hour * 24 * 30).UnixMilli(),
// 	})
// 	jwtToken, err := token.SignedString([]byte(t.SecretKey))
// 	if err != nil {
// 		return "", err
// 	}
// 	return jwtToken, nil
// }
// func (t TokenUtil) ParseToken(tokenStr string) (*response.ResLogin, error) {
// 	fmt.Println("SECRETTTTTT KEYYYYY INIII", t.SecretKey)
// 	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
// 		return []byte(t.SecretKey), nil
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
// 	// fmt.Println("lewat sini", token)
// 	claims := token.Claims.(jwt.MapClaims)
// 	fmt.Println("claimannn", claims)

// 	// expires := claims["expires"].(int64)
// 	// if expires < time.Now().UnixMilli() {
// 	// 	return nil, NewErrUtil(http.StatusUnauthorized, jwt.ErrSignatureInvalid.Error(), "token expired")
// 	// }

// 	// employeeEmail := claims["employee_email"].(string)
// 	// fmt.Println("employee", employee)
// 	// return &employee, nil
// 	return &response.ResLogin{}, nil

// }
