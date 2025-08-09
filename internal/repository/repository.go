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

func (r *Database) MemeForCheck(ctx context.Context) (*meme.Meme, error) {
	query := `
		SELECT 
			id, 
			status, 
			link,
			tsvector_to_array(caption),
			tsvector_to_array(ocr)
		FROM memes 
		WHERE status = '` + string(meme.UNVERIFIED) + `'
		LIMIT 1
	`
	row := r.pool.QueryRow(ctx, query)
	var m meme.Meme
	if err := row.Scan(&m.Id, &m.Status, &m.Link, &m.Tags, &m.OCR); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Database) UpdateMeme(ctx context.Context, m meme.Meme) error {
	query := `
		UPDATE memes SET status = $2 WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, m.Id, m.Status)
	return err
}
