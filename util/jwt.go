package util

import (
	"errors"
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const SecretKey = "secret"

type JWTInterface interface {
	GenerateJwt(issuer string) (string, error)
	ParseJwt(cookie string) (string, error)
}

type JWTStruct struct{}

func (j *JWTStruct) GenerateJwt(issuer string) (string, error) {
	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.StandardClaims{
		Issuer:    issuer,
		ExpiresAt: time.Now().Add(time.Hour * 24).Unix(),
	})
	return claims.SignedString([]byte(SecretKey))
}
func (j *JWTStruct) ParseJwt(cookie string) (string, error) {
	token, err := jwt.ParseWithClaims(cookie, &jwt.StandardClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("secret"), nil
	})
	if err != nil || !token.Valid {
		return "", err
	}
	claims := token.Claims.(*jwt.StandardClaims)
	return claims.Issuer, nil
}

type ApplyJWTStruct struct {
	JWT JWTInterface
}

func (aj *ApplyJWTStruct) GenerateJwt(issuer string) (string, error) {
	return aj.JWT.GenerateJwt(issuer)
}

func (aj *ApplyJWTStruct) ParseJwt(cookie string) (string, error) {
	return aj.JWT.ParseJwt(cookie)
}

// ParseJwt parsea y verifica un JWT, devuelve el claim "sub" (user ID) si es válido.
func (u *ApplyJWTStruct) ParseJwtKeycloak(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		// Verifica método de firma esperado
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})
	if err != nil || !token.Valid {
		return "", errors.New("invalid or expired JWT")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid JWT claims")
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("sub claim not found or not a string")
	}

	return sub, nil
}
