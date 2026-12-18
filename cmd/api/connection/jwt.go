package connection

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// var secretKey = []byte("my_secret_keya8Fj2Kp9Lm4Nq7Rs1Tv6Wx3Yz5Bc0De")

var secretKey = []byte(os.Getenv("JWT_SECRET_KEY"))

var (
	ErrWrongMethodToSign = errors.New("wrong method to sign token")
	ErrInvalidToken      = errors.New("Invalid tokeb")
)

type Token struct {
	token *jwt.Token
}

func CreateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // Срок действия — 24 часа
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	// Парсим и валидируем токен
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// ВАЖНО: Проверяем, что алгоритм соответствует ожидаемому
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неожиданный метод подписи: %v", token.Header["alg"])
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	// Проверяем, что токен валиден (библиотека делает это автоматически для exp, nbf)
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("невалидный токен")
}

func ParseToken(tokenString string) (*jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(tkn *jwt.Token) (interface{}, error) {
		if _, ok := tkn.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrWrongMethodToSign
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return &claims, nil
	}

	return nil, ErrInvalidToken
}

func SignedString(token *jwt.Token, str string) (string, error) {
	tokenString, err := token.SignedString(str)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
