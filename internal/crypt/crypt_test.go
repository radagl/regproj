package crypt_test

import (
	"errors"
	"strings"
	"testing"

	"regproj/internal/crypt"

	"golang.org/x/crypto/bcrypt"
)

func TestCreatePasswordHash(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "Default password", password: "qwerty", wantErr: nil},
		{name: "Empty password", password: "", wantErr: crypt.ErrEmptyPassword},
		{name: "72 bytes password", password: strings.Repeat("a", 72), wantErr: nil},
		{name: "73 bytes password", password: strings.Repeat("a", 73), wantErr: bcrypt.ErrPasswordTooLong},
		{name: "72 bytes cyrillic symbols password", password: strings.Repeat("ф", 36), wantErr: nil},
		{name: "74 bytes cyrillic symbols password", password: strings.Repeat("ф", 37), wantErr: bcrypt.ErrPasswordTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := crypt.CreatePasswordHash(tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreatePasswordHash() got %v want %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			if got == "" {
				t.Fatalf("CreatePasswordHash() err == <nil>, got hash is empty")
			}

			if got == tt.password {
				t.Errorf("CreatePasswordHash() err == <nil>, got hash == password")
			}

			if len(got) != 60 {
				t.Errorf("CreatePasswordHash() err == <nil>, wrong hash length(%d): %v", len(got), got)
			}

			if !strings.HasPrefix(got, "$2a$") {
				t.Errorf("CreatePasswordHash() err == <nil>, wrong hash prefix: %v", got)
			}

			compare, err := crypt.ComparePasswordHash(tt.password, got)

			if err != nil {
				t.Fatalf("ComparePasswordHash() %v", err)
			}

			if !compare {
				t.Errorf("ComparePasswordHash() Compare invalid: %s", got)
			}
		})
	}

	t.Run("double hashing", func(t *testing.T) {
		word := "qwerty"
		first, err := crypt.CreatePasswordHash(word)

		if err != nil {
			t.Fatalf("CreatePasswordHash(): %v", err)
		}

		second, err := crypt.CreatePasswordHash(word)

		if err != nil {
			t.Fatalf("CreatePasswordHash(): %v", err)
		}

		if first == second {
			t.Fatalf("CreatePasswordHash() first hash == second hash: %v and %v", first, second)
		}
	})
}

func TestComparePasswordHash(t *testing.T) {
	hash, err := crypt.CreatePasswordHash("qwerty")

	if err != nil {
		t.Fatalf("CreatePasswordHash() %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
		wantErr  error
	}{
		{name: "Valid password", password: "qwerty", hash: hash, want: true, wantErr: nil},
		{name: "Invalid password", password: "asdfg", hash: hash, want: false, wantErr: nil},
		{name: "Another register", password: "qwErty", hash: hash, want: false, wantErr: nil},
		{name: "Empty password", password: "", hash: hash, want: false, wantErr: nil},
		{name: "Invalid hash", password: "qwerty", hash: "qweqe", want: false, wantErr: bcrypt.ErrHashTooShort},
		{name: "Empty hash", password: "qwerty", hash: "", want: false, wantErr: bcrypt.ErrHashTooShort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := crypt.ComparePasswordHash(tt.password, tt.hash)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ComparePasswordHash() %v", err)
			}

			if got != tt.want {
				t.Errorf("ComparePasswordHash() want %v got %v", tt.want, got)
			}
		})
	}
}
