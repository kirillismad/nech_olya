package repository

import (
	"context"
	"fmt"
	"notesv1/internal/apps/notes/dto"
	"notesv1/internal/apps/notes/usecases"
	"notesv1/internal/entities"
)

func (r repo) ArchiveNote(ctx context.Context, q dto.ArchiveNoteQuery) (dto.ArchiveNoteResult, error) {
	query := fmt.Sprintf(
		"UPDATE %s SET %s = COALESCE(%s, $2) WHERE %s=$1  AND %s = $3",
		entities.NotesTable,
		entities.NotesArchivedAtColumn,
		entities.NotesArchivedAtColumn,
		entities.NotesIDColumn,
		entities.NotesUserIDColumn,
	)

	result, err := r.db.ExecContext(
		ctx,
		query,
		q.ID,
		q.ArchivedAt,
		q.UserID,
	)
	if err != nil {
		return dto.ArchiveNoteResult{}, fmt.Errorf("failed to archive note: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return dto.ArchiveNoteResult{}, fmt.Errorf("check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return dto.ArchiveNoteResult{}, usecases.ErrNoteNotFound
	}

	return dto.ArchiveNoteResult{}, nil
}
