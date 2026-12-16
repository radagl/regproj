package database

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func setupTestStorage(t *testing.T) *Storage {
	t.Helper()
	_ = godotenv.Load("../../.env")
	dsn := os.Getenv("TEST_DATABASE_URL")

	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	stor, err := New(ctx, dsn)

	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}

	_, err = stor.pool.Exec(ctx, "TRUNCATE TABLE users RESTART IDENTITY")

	if err != nil {
		t.Fatalf("stor.pool.Exec() %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()
		defer stor.Close()

		_, err = stor.pool.Exec(ctx, "TRUNCATE TABLE users RESTART IDENTITY")

		if err != nil {
			t.Fatalf("stor.pool.Exec() %v", err)
		}
	})
	return stor
}

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name         string
		login        string
		passwordHash string
		wantErr      error
		wantAnyErr   bool
	}{
		{name: "valid user", login: "Alice", passwordHash: "1234567", wantErr: nil, wantAnyErr: false},
		{name: "existing login", login: "Alice", passwordHash: "123123", wantErr: ErrUserExists, wantAnyErr: false},
		{name: "another register", login: "AliCe", passwordHash: "1231", wantErr: nil, wantAnyErr: false},
		{name: "too short login", login: "ab", passwordHash: "123121", wantAnyErr: true},
		{name: "empty hash", login: "qwerty", passwordHash: "", wantAnyErr: true},
	}

	stor := setupTestStorage(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()

			usr, err := stor.CreateUser(ctx, tt.login, tt.passwordHash)

			if !tt.wantAnyErr {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("CreateUser() want %v, got %v", tt.wantErr, err)
				}
			} else if err == nil || errors.Is(err, ErrUserExists) {
				t.Fatalf("CreateUser() mismatched error: got %v", err)
			}

			if err != nil {
				return
			}

			if usr.ID <= 0 {
				t.Errorf("CreateUser() invalid user id: %d", usr.ID)
			}

			if usr.Login != tt.login {
				t.Errorf("CreateUser() user login (%v) != test login (%v)", usr.Login, tt.login)
			}

			if usr.PasswordHash != tt.passwordHash {
				t.Errorf("CreateUser() user password hash (%v) != test password hash (%v)", usr.PasswordHash, tt.passwordHash)
			}

			if usr.CreatedAt.IsZero() {
				t.Errorf("CreateUser() user CreatedAt is zero")
			}
		})
	}
}

func TestGetUserByLogin(t *testing.T) {
	tests := []struct {
		name         string
		login        string
		passwordhash string
		wantErr      error
	}{
		{name: "existing login", login: "bob", passwordhash: "12ewq2", wantErr: nil},
		{name: "not existing login", login: "ghost", passwordhash: "12ewq2", wantErr: ErrUserNotFound},
		{name: "wrong register", login: "Bob", passwordhash: "12ewq2", wantErr: ErrUserNotFound},
		{name: "sql injection", login: "' OR '1'='1", passwordhash: "12ewq2", wantErr: ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stor := setupTestStorage(t)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()

			userCreate, err := stor.CreateUser(ctx, "bob", tt.passwordhash)

			if err != nil {
				t.Fatalf("CreateUser() %v", err)
			}

			userGet, err := stor.GetUserByLogin(ctx, tt.login)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetUserByLogin() mismatched error: want %v, got %v", tt.wantErr, err)
			}

			if err != nil {
				return
			}

			if userGet.ID != userCreate.ID {
				t.Errorf("GetUserByLogin() user id (%d) != test id (%d)", userGet.ID, userCreate.ID)
			}
			if userGet.Login != userCreate.Login {
				t.Errorf("GetUserByLogin() user login (%v) != test login (%v)", userGet.Login, userCreate.Login)
			}

			if userGet.PasswordHash != userCreate.PasswordHash {
				t.Errorf("GetUserByLogin()  user password hash (%v) != test password hash (%v)", userGet.PasswordHash, userCreate.PasswordHash)
			}

			if !userGet.CreatedAt.Equal(userCreate.CreatedAt) {
				t.Errorf("GetUserByLogin()  user CreatedAt (%v) != test CreatedAt (%v)", userGet.CreatedAt.UTC(), userCreate.CreatedAt.UTC())
			}
		})
	}
}
