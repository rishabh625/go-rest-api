package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var mySigningKey = []byte("AllYourBase")

func CreateToken(email string, id int64) (string, error) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Unix(1516239022, 0)),
		Issuer:    "test",
	}
	mapClaims := jwt.MapClaims{
		"Email": email,
		"ID":    id,
		"claim": claims,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, mapClaims)
	ss, err := token.SignedString(mySigningKey)
	if err != nil {
		return "", err
	}
	return ss, nil
}

func VerifyToken(token string) (int64, error) {
	claims := jwt.MapClaims{}
	retrievedToken, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		fmt.Println(t.Method, ok)
		if !ok {
			return nil, errors.New("Token is invalid")
		}
		return mySigningKey, nil
	})
	// fmt.Println(retrievedToken, retrievedToken.Valid)
	if err != nil {
		return 0, err
	}
	if !retrievedToken.Valid {
		return 0, errors.New("Token is invalidm")
	}

	parsedClaims, ok := retrievedToken.Claims.(*jwt.MapClaims)
	if !ok {
		return 0, errors.New("Token is invalid")
	}
	//email := claims["Email"].(string)
	mp := *parsedClaims
	fmt.Println(mp)
	rid := mp["ID"].(float64)
	return int64(rid), nil
}
