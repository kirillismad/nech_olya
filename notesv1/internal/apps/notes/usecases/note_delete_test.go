package usecases_test

import (
	"errors"
	"notesv1/internal/apps/notes/dto"
	"notesv1/internal/apps/notes/usecases"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDeleteNote(t *testing.T) {
	t.Parallel()

	t.Run("tc1: ok, deletes note by id", func(t *testing.T) {
		t.Parallel()

		r := require.New(t)
		deps := newDeps(t)
		ctx := newCtx()

		inputID := int64(42)
		userID := uuid.New()

		deps.repo.EXPECT().DeleteNote(ctx, dto.DeleteNoteCommand{
			ID:     inputID,
			UserID: userID,
		}).Return(dto.DeleteNoteResult{}, nil).Times(1)

		output, err := newUsecases(deps).DeleteNote(ctx, usecases.DeleteNoteInput{ID: inputID, UserID: userID})
		r.NoError(err)
		r.Equal(usecases.DeleteNoteOutput{}, output)
	})

	t.Run("tc2: error, zero id", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		userID := uuid.New()

		output, err := newUsecases(deps).DeleteNote(newCtx(), usecases.DeleteNoteInput{UserID: userID})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc3: error, negative id", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		userID := uuid.New()

		output, err := newUsecases(deps).DeleteNote(newCtx(), usecases.DeleteNoteInput{ID: -1, UserID: userID})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc4: error, note not found", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		ctx := newCtx()
		userID := uuid.New()

		deps.repo.EXPECT().DeleteNote(ctx, dto.DeleteNoteCommand{ID: 42, UserID: userID}).
			Return(dto.DeleteNoteResult{}, usecases.ErrNoteNotFound)

		output, err := newUsecases(deps).DeleteNote(ctx, usecases.DeleteNoteInput{ID: 42, UserID: userID})
		require.ErrorIs(t, err, usecases.ErrNoteNotFound)
		require.Zero(t, output)
	})

	t.Run("tc5: error, repository failure", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		ctx := newCtx()

		userID := uuid.New()
		repositoryErr := errors.New("database unavailable")

		deps.repo.EXPECT().DeleteNote(ctx, dto.DeleteNoteCommand{ID: 42, UserID: userID}).
			Return(dto.DeleteNoteResult{}, repositoryErr)

		output, err := newUsecases(deps).DeleteNote(ctx, usecases.DeleteNoteInput{ID: 42, UserID: userID})
		require.ErrorIs(t, err, repositoryErr)
		require.Zero(t, output)
	})
}
