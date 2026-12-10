package server

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)


var secretKey = []byte("my_secret_key")

func validateToken(tokenString string) (jwt.MapClaims, error) {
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
