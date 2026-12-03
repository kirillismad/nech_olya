package dto

import "github.com/google/uuid"

type AddNoteTagsCommand struct {
	ID     int64
	UserID uuid.UUID
	Tags   []string
}

type AddNoteTagsResult struct{}
