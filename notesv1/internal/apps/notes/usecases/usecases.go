package usecases

import (
	"context"
	"notesv1/internal/apps/notes/dto"
	"time"
)

type Repository interface {
	ListNotes(ctx context.Context, q dto.ListNotesQuery) (dto.ListNotesResult, error)
	CreateNote(ctx context.Context, note dto.CreateNoteCommand) (dto.CreateNoteResult, error)
	GetNote(ctx context.Context, q dto.GetNoteQuery) (dto.GetNoteResult, error)
	UpdateNote(ctx context.Context, q dto.UpdateNoteCommand) (dto.UpdateNoteResult, error)
	DeleteNote(ctx context.Context, q dto.DeleteNoteCommand) (dto.DeleteNoteResult, error)
	ArchiveNote(ctx context.Context, q dto.ArchiveNoteQuery) (dto.ArchiveNoteResult, error)
	RestoreNote(ctx context.Context, q dto.RestoreNoteQuery) (dto.RestoreNoteResult, error)
	NoteCount(ctx context.Context, q dto.CountNotesQuery) (dto.CountNotesResult, error)
	AddNoteTags(ctx context.Context, q dto.AddNoteTagsCommand) (dto.AddNoteTagsResult, error)
	RemoveNoteTags(ctx context.Context, q dto.RemoveNoteTagsCommand) (dto.RemoveNoteTagsResult, error)
}

type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(repo Repository) error) error
	GetRepository() Repository
}

type TimeProvider interface {
	Now() time.Time
	Normalize(t time.Time) time.Time
}

type Usecases struct {
	transactionManager TransactionManager
	timeProvider       TimeProvider
}

type NewArgs struct {
	TransactionManager TransactionManager
	TimeProvider       TimeProvider
}

func New(args *NewArgs) *Usecases {
	return &Usecases{
		transactionManager: args.TransactionManager,
		timeProvider:       args.TimeProvider,
	}
}
