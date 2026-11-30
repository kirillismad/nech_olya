package dto

import (
	"notesv1/internal/apps/notes/models"

	"github.com/google/uuid"
)

type RestoreNoteQuery struct {
	ID     int64
	UserID uuid.UUID
}

type RestoreNoteResult struct {
	Note *models.Note
}
