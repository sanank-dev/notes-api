package notes

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sanank-dev/notes-api/internal/model"
)

var ErrNotFound = errors.New("note not found")

type Repository interface {
	Create(ctx context.Context, userId int64, title, content string) (*model.Note, error)
	GetByID(ctx context.Context, userId, id int64) (*model.Note, error)
	List(ctx context.Context, userId int64) ([]model.Note, error)
	Update(ctx context.Context, userId, id int64, title, content string) (*model.Note, error)
	Delete(ctx context.Context, userId, id int64) error
}

type repo struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repo{db: db} }

func (r *repo) Create(ctx context.Context, userId int64, title, content string) (*model.Note, error) {
	const q = `
	INSERT INTO notes (user_id,title,content)
	VALUES ($1,$2,$3)
	RETURNING id,user_id,title,content,created_at,updated_at`

	var n model.Note
	err := r.db.QueryRow(ctx, q, userId, title, content).Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *repo) GetByID(ctx context.Context, userId, id int64) (*model.Note, error) {
	const q = `
	SELECT 	id,user_id,title,content,created_at,updated_at
	FROM notes WHERE id = $1 AND user_id = $2`

	var n model.Note
	err := r.db.QueryRow(ctx, q, id, userId).
		Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *repo) List(ctx context.Context, userId int64) ([]model.Note, error) {
	const q = `
	SELECT 	id,user_id,title,content,created_at,updated_at
	FROM notes WHERE id = $1 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, q, userId)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	notes := make([]model.Note, 0)

	for rows.Next() {
		var n model.Note
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, nil
}

func (r *repo) Update(ctx context.Context, userId, id int64, title, content string) (*model.Note, error) {
	const q = `
			UPDATE notes SET title = $1, content = $2, updated_at = now()
			WHERE id = $3 AND user_id = $4
			RETURNING id, user_id, title, content, created_at, updated_at`

	var n model.Note
	err := r.db.QueryRow(ctx, title, content, id, userId).
		Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil,ErrNotFound
	}
	if err != nil{
		return  nil,err
	}
	return &n,nil

}

func (r *repo) Delete(ctx context.Context, userId, id int64) error {
	const q = `DELTE FROM	notes WHERE id = $1 AND user_id= $2`

	tag, err := r.db.Exec(ctx, q, id, userId)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
