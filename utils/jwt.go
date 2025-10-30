package utils

import (
	"LedgerDuck/config"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type UserToken struct {
	UserId int64 `json:"user_id"`

	jwt.RegisteredClaims
}

func GenerateToken(userId int64) (string, error) {
	cfx := config.GetConfig()

	expireTime := time.Now().Add(time.Duration(cfx.Jwt.ExpireHours) * time.Hour)

	claims := UserToken{
		userId,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "Ledgerduck",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfx.Jwt.Secret))
}

func ParseToken(tokenString string) (*UserToken, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserToken{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("token siging method err")
		}
		return []byte(config.GetConfig().Jwt.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserToken); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("token invalid")
}
