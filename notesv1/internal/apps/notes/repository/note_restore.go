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

func (r repo) RestoreNote(ctx context.Context, q dto.RestoreNoteQuery) (dto.RestoreNoteResult, error) {
	query := fmt.Sprintf(
		"UPDATE %s SET archived_at = NULL WHERE id=$1 AND user_id = $2",
		entities.NotesTable,
	)

	result, err := r.db.ExecContext(
		ctx,
		query,
		q.ID,
		q.UserID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dto.RestoreNoteResult{}, errors.Join(usecases.ErrNoteNotFound, sql.ErrNoRows)
		}

		return dto.RestoreNoteResult{}, fmt.Errorf("failed to update note: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return dto.RestoreNoteResult{}, fmt.Errorf("check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return dto.RestoreNoteResult{}, usecases.ErrNoteNotFound
	}

	return dto.RestoreNoteResult{Note: nil}, nil
}
