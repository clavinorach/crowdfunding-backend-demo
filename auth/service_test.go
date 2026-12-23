package auth

import "testing"

func TestJWTSecretRequired(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	s := NewService()
	if _, err := s.GenerateToken(1); err == nil {
		t.Fatal("expected missing secret to fail")
	}
	if _, err := s.ValidateToken("invalid"); err == nil {
		t.Fatal("expected missing secret to fail")
	}
}

func TestJWTWithConfiguredSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "synthetic-test-secret-not-for-production")
	s := NewService()
	token, err := s.GenerateToken(7)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := s.ValidateToken(token)
	if err != nil || !parsed.Valid {
		t.Fatal("configured test token did not validate")
	}
}
