package repository

import (
	"context"
	"index-bot/internal/meme"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	pool *pgxpool.Pool
}

func NewDatabase(ctx context.Context, connString string) (*Database, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}

	return &Database{pool: pool}, nil
}

func (r *Database) Close() {
	r.pool.Close()
}

func (r *Database) GetPostsByTags(ctx context.Context, msg string) ([]meme.UserView, error) {
	query := `
		SELECT link FROM 
			(	
				SELECT link, "caption" <=> plainto_tsquery($1) as score
				FROM memes
				ORDER BY score asc	
				LIMIT 5
			)
		WHERE score < 'inf'
	`

	rows, err := r.pool.Query(ctx, query, msg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []meme.UserView
	for rows.Next() {
		var p meme.UserView
		err := rows.Scan(
			&p.Link,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}

	return posts, rows.Err()
}

func (r *Database) AddAdmin(ctx context.Context, chatId int64, name string) error {
	query := `
		INSERT into admins(id, name) values ($1, $2)
		ON CONFLICT(id) DO UPDATE
		SET id = $1, name = $2
		;
	`
	_, err := r.pool.Exec(ctx, query, chatId, name)
	return err
}
