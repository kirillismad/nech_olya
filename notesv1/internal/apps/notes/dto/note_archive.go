package dto

import (
	"notesv1/internal/apps/notes/models"
	"time"

	"github.com/google/uuid"
)

type ArchiveNoteQuery struct {
	ID         int64
	UserID     uuid.UUID
	ArchivedAt *time.Time
}

type ArchiveNoteResult struct {
	Note *models.Note
}
