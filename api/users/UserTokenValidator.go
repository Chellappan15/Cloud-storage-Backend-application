package users

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

type UserTokenClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func UserTokenValidator(token string) (string, bool, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	secret := []byte(os.Getenv("JWT_SIGNING_STRING"))

	keyFunc := func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	}

	parsedtoken, err := jwt.ParseWithClaims(token, &UserTokenClaims{}, keyFunc)
	if err != nil {
		fmt.Println("Error parsing token:", err)
		return "", false, err
	}

	if claims, ok := parsedtoken.Claims.(*UserTokenClaims); ok && parsedtoken.Valid {
		return claims.Username, true, nil
	} else {
		return "", false, nil
	}
}
