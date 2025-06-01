package models

import (
	"database/sql"

	"github.com/google/uuid"
)

type Post struct {
	ID        uuid.UUID
	Tags      []string
	Source    string
	Link      string
	CreatedAt sql.NullTime
	MessageID int
}
