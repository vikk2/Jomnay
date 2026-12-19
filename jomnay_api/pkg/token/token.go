package token

import (
	"errors"
	"jomnay-api/pkg/utils"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID               int64  `json:"uid"`
	Email                string `json:"email"`
	jwt.RegisteredClaims        // embedded: exp
}

func secret() ([]byte, error) {
	s := utils.GetEnv("JWT_SECRET_KEY", "")
	if s == "" {
		return nil, errors.New("JWT_SECRET_KEY is not set")
	}
	return []byte(s), nil
}

// generate creates a signed access token for a user
func Generate(userID int64, email string) (string, time.Time, error) {
	key, err := secret()
	if err != nil {
		return "", time.Time{}, err
	}

	hours, err := strconv.Atoi(utils.GetEnv("JWT_EXPIRE_HOURS", "24"))
	if err != nil {
		hours = 24
	}

	now := time.Now()
	expiresAt := now.Add(time.Duration(hours) * time.Hour)

	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	return signed, expiresAt, err
}

// parse checks the signature and expiry, and return the claims
func Parse(tokenString string) (*Claims, error) {
	key, err := secret()
	if err != nil {
		return nil, err
	}

	claims := &Claims{}
	_, err = jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}

	return claims, nil
}
