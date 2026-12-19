package auth

import (
	"crypto/rsa"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// IssueSession returns a one-hour session token for the investor dashboard.
func IssueSession(key *rsa.PrivateKey, investorID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   investorID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	return jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
}

// ParseSession accepts only RS256 tokens signed by the dashboard key.
func ParseSession(pub *rsa.PublicKey, token string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return pub, nil },
		jwt.WithValidMethods([]string{"RS256"}))
	return claims, err
}
