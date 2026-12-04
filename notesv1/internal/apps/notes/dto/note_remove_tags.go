package dto

import "github.com/google/uuid"

type RemoveNoteTagsCommand struct {
	ID     int64
	UserID uuid.UUID
}

type RemoveNoteTagsResult struct{}
