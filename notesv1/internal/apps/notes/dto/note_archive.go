package dto

import (
	"time"

	"github.com/google/uuid"
)

type ArchiveNoteQuery struct {
	ID         int64
	UserID     uuid.UUID
	ArchivedAt time.Time
}

type ArchiveNoteResult struct {}
