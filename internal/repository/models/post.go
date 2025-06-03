package models

import (
	"database/sql"

	"github.com/google/uuid"
)

type Post struct {
	ID        uuid.UUID
	Source    string
	Link      string
	CreatedAt sql.NullTime
	MessageID int
}
