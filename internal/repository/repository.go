package repository

import (
	"context"
	"index-bot/internal/repository/models"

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

func (r *Database) GetPostsByTags(ctx context.Context, msg string) ([]models.Post, error) {
	query := `
		SELECT id, source, link, created_at, message_id FROM 
			(	
				SELECT id, source, link, created_at, message_id,  "caption" <=> plainto_tsquery($1) as score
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

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err := rows.Scan(
			&p.ID,
			&p.Source,
			&p.Link,
			&p.CreatedAt,
			&p.MessageID,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}

	return posts, rows.Err()
}
