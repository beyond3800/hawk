package auth

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)


func ValidateToken(tokenStr string) (*Claims, error) {
    claims := &Claims{}

    token, err := jwt.ParseWithClaims(
        tokenStr,
        claims,
        func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method")
            }

            return []byte(authConfig.SecretKey), nil
        },
    )

    if err != nil {
        setUserID("")
        return nil, err
    }

    if !token.Valid {
        setUserID("")
        return nil, fmt.Errorf("invalid token")
    }
    setUserID(claims.UserID)
    return claims, nil
}