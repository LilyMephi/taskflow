package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (db *Repository) InsertUser(ctx context.Context, email, name, passwordHash string) (string, bool, error) {
	var id string
	err := db.pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash) 
		 VALUES ($1, $2, $3)
     ON CONFLICT (email) DO NOTHING
		 RETURNING id`,
		name, email, passwordHash,
	).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		// конфликт — пользователь уже существует
		return "", false, nil
	}

	if err != nil {
		return "", false, err
	}

	return id, true, nil
}

// func (db *Repository) InsertTask(ctx context.Context, userID, title, description, status string) (string, error) {
// 	var id string
// 	err := db.pool.QueryRow(ctx,
// 		`INSERT INTO tasks (user_id, title, description, status) 
// 		 VALUES ($1, $2, $3)
//      ON CONFLICT (email) DO NOTHING
// 		 RETURNING id`,
// 		userID, title, description, status,
// 	)

// 	if errors.Is(err, pgx.ErrNoRows) {
// 		// конфликт — пользователь уже существует
// 		return "", false, nil
// 	}

// 	return id, err
// }

// func (db *Repository) InsertUser(ctx context.Context, email, name, passwordHash string) (string, bool, error) {
// 	var id string
// 	err := db.pool.QueryRow(ctx,
// 		`INSERT INTO users (name, email, password_hash)
// 		 VALUES ($1, $2, $3)
// 		 ON CONFLICT (email) DO NOTHING
// 		 RETURNING id`,
// 		name, email, passwordHash,
// 	).Scan(&id)

// 	if errors.Is(err, pgx.ErrNoRows) {
// 		// конфликт — пользователь уже существует
// 		return "", false, nil
// 	}
// 	if err != nil {
// 		return "", false, err
// 	}
// 	return id, true, nil
// }
