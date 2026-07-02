package user

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sanank-dev/notes-api/internal/model"
)

var (
	ErrEmailTaken   = errors.New("email already registered")
	ErrUserNotFound = errors.New("user not found")
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
)

type Repository interface {
	Create(ctx context.Context, email, hashPassword string) (int64, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)

	// new:
	SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, tokenHash string) (userID int64, expiresAt time.Time, err error)
	DeleteRefreshToken(ctx context.Context, tokenHash string) error
}

type repo struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repo{db: db} }

func (r *repo) Create(ctx context.Context, email, hashPassword string) (int64, error) {

	const q = `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`
	var id int64
	err := r.db.QueryRow(ctx, q, email, hashPassword).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, ErrEmailTaken
		}
		return 0, err
	}
	return id, nil
}
func (r *repo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	const q = `SELECT id, email, password_hash, created_at FROM users WHERE email = $1`
	var u model.User

	err := r.db.QueryRow(ctx, q, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}


func (r *repo) 	SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error{
		const q = `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`
		_, err := r.db.Exec(ctx, q, userID, tokenHash, expiresAt)
		return err
}

func (r *repo) GetRefreshToken(ctx context.Context, tokenHash string) (int64, time.Time, error) {
	const q = `SELECT user_id, expires_at FROM refresh_tokens WHERE token_hash = $1`
	var userID int64
	var expiresAt time.Time
	err := r.db.QueryRow(ctx, q, tokenHash).Scan(&userID, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, time.Time{}, ErrRefreshTokenNotFound
	}
	if err != nil {
		return 0, time.Time{}, err
	}
	return userID, expiresAt, nil
}

func (r *repo) 	DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	q := `DELETE FROM refresh_token WHERE token_hash = $1`

	_,err := r.db.Exec(ctx,q,tokenHash)

	return  err
}