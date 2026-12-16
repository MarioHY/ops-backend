package jwtutil

import (
	"errors"
	"scaffolddemo/config"
	"scaffolddemo/utils/logs"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var JwtSignKey = []byte(config.JwtSignKey)

// 自定义jwt声明类型
type MyCustomClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// 封装生产token的函数
func GenToken(username string) (string, error) {
	claims := MyCustomClaims{
		username,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * time.Duration(config.JwtExpTime))), // token过期时间
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "mariohy",
			Subject:   "token",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString(JwtSignKey)
	return ss, err
}

// 解析token
func ParseToken(ss string) (*MyCustomClaims, error) {
	token, err := jwt.ParseWithClaims(ss, &MyCustomClaims{}, func(token *jwt.Token) (any, error) {
		return JwtSignKey, nil
	})
	if err != nil {
		// 解析失败
		logs.Error(nil, "解析Token失败")
		return nil, err
	}

	if claims, ok := token.Claims.(*MyCustomClaims); ok {
		// token合法
		return claims, nil
	} else {
		// token不合法
		logs.Warning(nil, "Token不合法")
		return nil, errors.New("Token不合法: invalid token")
	}
}
