package dto

import (
	"github.com/google/uuid"
)

type RestoreNoteQuery struct {
	ID     int64
	UserID uuid.UUID
}

type RestoreNoteResult struct {}
