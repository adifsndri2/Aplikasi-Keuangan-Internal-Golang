package auth

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashUserPasswordValidatesLength(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "short", password: strings.Repeat("a", 7), wantErr: errPasswordTooShort},
		{name: "too long", password: strings.Repeat("a", 73), wantErr: errPasswordTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := hashUserPassword(tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("hashUserPassword() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestHashUserPasswordAcceptsBcryptLengthBoundaries(t *testing.T) {
	for _, password := range []string{strings.Repeat("a", 8), strings.Repeat("a", 72)} {
		hash, err := hashUserPassword(password)
		if err != nil {
			t.Fatalf("hashUserPassword() error = %v", err)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
			t.Fatalf("stored hash does not match password: %v", err)
		}
	}
}
