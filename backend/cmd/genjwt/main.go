package main

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	CN       string `json:"cn"`
	IsMember bool   `json:"is_member"`
	jwt.RegisteredClaims
}

func main() {
	cn := "admin"
	if len(os.Args) > 1 {
		cn = os.Args[1]
	}
	isMember := true
	if len(os.Args) > 2 && os.Args[2] == "guest" {
		isMember = false
	}

	secret := []byte("seventhcentury-secret-key")
	claims := &Claims{
		CN:       cn,
		IsMember: isMember,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	fmt.Println(tok)
}
