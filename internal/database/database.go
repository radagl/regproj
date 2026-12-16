package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserExists   = errors.New("user with that login already exists")
	ErrUserNotFound = errors.New("user with that login not found")
)

type User struct {
	ID           int64
	Login        string
	PasswordHash string
	CreatedAt    time.Time
}

type Storage struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Storage, error) {
	pool, err := pgxpool.New(ctx, dsn)

	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	err = pool.Ping(ctx)

	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Storage{pool: pool}, nil
}

func (s *Storage) CreateUser(ctx context.Context, login, hashpassword string) (User, error) {
	var pgErr *pgconn.PgError
	var usr User
	query := "INSERT INTO users (login, password_hash) VALUES ($1, $2) RETURNING id, login, password_hash, created_at"
	err := s.pool.QueryRow(ctx, query, login, hashpassword).Scan(&usr.ID, &usr.Login, &usr.PasswordHash, &usr.CreatedAt)

	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, fmt.Errorf("create user: %w", ErrUserExists)
		}

		return User{}, fmt.Errorf("create user: %w", err)
	}

	return usr, nil
}

func (s *Storage) GetUserByLogin(ctx context.Context, login string) (User, error) {
	var usr User
	query := "SELECT id, login, password_hash, created_at FROM users WHERE login = $1"
	err := s.pool.QueryRow(ctx, query, login).Scan(&usr.ID, &usr.Login, &usr.PasswordHash, &usr.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, fmt.Errorf("get user by login: %w", ErrUserNotFound)
		}

		return User{}, fmt.Errorf("get user by login: %w", err)
	}

	return usr, nil
}

func (s *Storage) Close() {
	s.pool.Close()
}
