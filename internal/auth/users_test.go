package auth

import (
	"regexp"
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "password"
	want, _ := regexp.Compile(`^\$argon2id\$v=19\$m=65536,t=1,p=[0-9]{1,4}\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`)
	msg, err := HashPassword(password)
	if !want.MatchString(msg) || err != nil {
		t.Errorf(`HashPassword(password) = %q, %v, want match for %#q, nil`, msg, err, want)
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword(%q) returned an unexpected error: %v", password, err)
	}

	matched, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash(%q, hash) returned an unexpected error: %v", password, err)
	}
	if !matched {
		t.Errorf("CheckPasswordHash(%q, hash) = false, want true", password)
	}

	matched, err = CheckPasswordHash("wrong-password", hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash(wrong password) returned an unexpected error: %v", err)
	}
	if matched {
		t.Error("CheckPasswordHash(wrong password) = true, want false")
	}
}

func TestHashPasswordCreatesUniqueHashes(t *testing.T) {
	password := "password"

	first, err := HashPassword(password)
	if err != nil {
		t.Fatalf("first HashPassword(%q) returned an unexpected error: %v", password, err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatalf("second HashPassword(%q) returned an unexpected error: %v", password, err)
	}

	if first == second {
		t.Error("HashPassword returned the same hash for the same password twice")
	}
}
