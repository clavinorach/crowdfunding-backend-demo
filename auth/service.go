package auth

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"time"
)

type Claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}
type Service interface {
	GenerateToken(int) (string, error)
	ValidateToken(string) (*jwt.Token, error)
}
type jwtService struct{ secret []byte }

func NewService() *jwtService { return &jwtService{secret: []byte(os.Getenv("JWT_SECRET"))} }
func (s *jwtService) GenerateToken(id int) (string, error) {
	if len(s.secret) < 32 || id <= 0 {
		return "", errors.New("valid JWT secret and user required")
	}
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: id, RegisteredClaims: jwt.RegisteredClaims{Issuer: "crowdfunding-demo", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}}).SignedString(s.secret)
}
func (s *jwtService) ValidateToken(encoded string) (*jwt.Token, error) {
	if len(s.secret) < 32 {
		return nil, errors.New("JWT_SECRET is not configured")
	}
	return jwt.ParseWithClaims(encoded, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("invalid signing method")
		}
		return s.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("crowdfunding-demo"), jwt.WithExpirationRequired())
}
