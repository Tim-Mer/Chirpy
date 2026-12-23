package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "test-secret"

	token, err := MakeJWT(userID, tokenSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT returned an unexpected error: %v", err)
	}

	got, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("ValidateJWT returned an unexpected error: %v", err)
	}
	if got != userID {
		t.Errorf("ValidateJWT returned %v, want %v", got, userID)
	}
}

func TestValidateJWTWrongSecret(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "correct-secret", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT returned an unexpected error: %v", err)
	}

	if _, err := ValidateJWT(token, "wrong-secret"); err == nil {
		t.Error("ValidateJWT accepted a token signed with a different secret")
	}
}

func TestValidateJWTExpired(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "test-secret", -time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT returned an unexpected error: %v", err)
	}

	if _, err := ValidateJWT(token, "test-secret"); err == nil {
		t.Error("ValidateJWT accepted an expired token")
	}
}

func TestValidateJWTMalformed(t *testing.T) {
	if _, err := ValidateJWT("not-a-jwt", "test-secret"); err == nil {
		t.Error("ValidateJWT accepted a malformed token")
	}
}

func TestValidateJWTRejectsWrongSigningMethod(t *testing.T) {
	tokenSecret := "test-secret"
	claims := jwt.RegisteredClaims{Subject: uuid.New().String()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	tokenString, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		t.Fatalf("SignedString returned an unexpected error: %v", err)
	}

	if _, err := ValidateJWT(tokenString, tokenSecret); err == nil {
		t.Error("ValidateJWT accepted a token using HS512")
	}
}

func TestValidateJWTRejectsInvalidSubject(t *testing.T) {
	tokenSecret := "test-secret"
	claims := jwt.RegisteredClaims{Subject: "not-a-uuid"}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		t.Fatalf("SignedString returned an unexpected error: %v", err)
	}

	if _, err := ValidateJWT(tokenString, tokenSecret); err == nil {
		t.Error("ValidateJWT accepted a token with an invalid subject")
	}
}
