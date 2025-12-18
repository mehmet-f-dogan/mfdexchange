package user

import (
	"context"
	"database/sql"
	"errors"
)

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

func (r *Repo) CreateUser(ctx context.Context, email string, role Role) (*User, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (email, role) VALUES ($1, $2)
		 RETURNING id`, email, role).Scan(&id)
	if err == sql.ErrNoRows {
		user, err2 := r.GetByEmail(ctx, email)
		if err2 != nil {
			return nil, err2
		}
		return user, nil
	}
	if err != nil {
		return nil, err
	}
	return r.GetById(ctx, id)
}

func (r *Repo) GetByEmail(ctx context.Context, email string) (*User, error) {
	u := &User{}
	row := r.db.QueryRowContext(ctx, "SELECT id, email, role, created_at FROM users WHERE email=$1", email)
	if err := row.Scan(&u.ID, &u.Email, &u.Role, &u.Created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func (r *Repo) GetById(ctx context.Context, id int64) (*User, error) {
	u := &User{}
	row := r.db.QueryRowContext(ctx, "SELECT id, email, role, created_at FROM users WHERE id=$1", id)
	if err := row.Scan(&u.ID, &u.Email, &u.Role, &u.Created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}
