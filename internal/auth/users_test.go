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
