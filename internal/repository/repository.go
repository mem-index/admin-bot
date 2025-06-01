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

func (r *Database) GetPostsByTag(ctx context.Context, tag string) ([]models.Post, error) {
	const query = `
		SELECT id, tags, source, link, created_at, message_id
		FROM posts
		WHERE $1 = ANY(tags)
		ORDER BY created_at DESC
		LIMIT 5
	`

	rows, err := r.pool.Query(ctx, query, tag)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err := rows.Scan(
			&p.ID,
			&p.Tags,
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

func (r *Database) GetPostsByTags(ctx context.Context, tags []string) ([]models.Post, error) {
	if len(tags) == 0 {
		return nil, nil
	}

	query := `
		SELECT id, tags, source, link, created_at, message_id
		FROM posts
		WHERE tags && $1
		ORDER BY created_at DESC
		LIMIT 5
	`

	rows, err := r.pool.Query(ctx, query, tags)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err := rows.Scan(
			&p.ID,
			&p.Tags,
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
