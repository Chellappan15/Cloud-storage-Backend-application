package users

import (
	"fmt"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

type UserTokenClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func UserTokenValidator(token string) (string, bool, error) {
	secret := []byte(os.Getenv("JWT_SIGNING_STRING"))
	if len(secret) == 0 {
		return "", false, fmt.Errorf("missing JWT signing key")
	}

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
