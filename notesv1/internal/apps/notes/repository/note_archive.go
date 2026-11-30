package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"notesv1/internal/apps/notes/dto"
	"notesv1/internal/apps/notes/usecases"
	"notesv1/internal/entities"
)

func (r repo) ArchiveNote(ctx context.Context, q dto.ArchiveNoteQuery) (dto.ArchiveNoteResult, error) {
	query := fmt.Sprintf(
		"UPDATE %s SET archived_at = COALESCE(archived_at, $2) WHERE id=$1  AND user_id = $3",
		entities.NotesTable,
	)

	result, err := r.db.ExecContext(
		ctx,
		query,
		q.ID,
		q.ArchivedAt,
		q.UserID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dto.ArchiveNoteResult{}, errors.Join(usecases.ErrNoteNotFound, sql.ErrNoRows)
		}

		return dto.ArchiveNoteResult{}, fmt.Errorf("failed to update note: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return dto.ArchiveNoteResult{}, fmt.Errorf("check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return dto.ArchiveNoteResult{}, usecases.ErrNoteNotFound
	}

	return dto.ArchiveNoteResult{Note: nil}, nil
}
