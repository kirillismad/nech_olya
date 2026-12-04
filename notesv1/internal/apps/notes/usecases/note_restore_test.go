package usecases_test

import (
	"notesv1/internal/apps/notes/dto"
	"notesv1/internal/apps/notes/usecases"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRestoreNote(t *testing.T) {
	t.Parallel()

	t.Run("tc1: ok, restore note", func(t *testing.T) {
		t.Parallel()

		r := require.New(t)
		deps := newDeps(t)
		ctx := newCtx()
		userID := uuid.New()

		deps.repo.EXPECT().RestoreNote(ctx, dto.RestoreNoteQuery{
			ID:     42,
			UserID: userID,
		}).Return(dto.RestoreNoteResult{}, nil)

		output, err := newUsecases(deps).RestoreNote(ctx, usecases.RestoreNoteInput{
			ID:     42,
			UserID: userID,
		})
		r.NoError(err)
		r.Equal(usecases.RestoreNoteOutput{}, output)
	})

	t.Run("tc2: error, invalid id", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		userID := uuid.New()

		output, err := newUsecases(deps).RestoreNote(newCtx(), usecases.RestoreNoteInput{
			ID:     0,
			UserID: userID,
		})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc3: error, note not found", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		ctx := newCtx()
		userID := uuid.New()

		deps.repo.EXPECT().RestoreNote(ctx, dto.RestoreNoteQuery{
			ID:     42,
			UserID: userID,
		}).Return(dto.RestoreNoteResult{}, usecases.ErrNoteNotFound)

		output, err := newUsecases(deps).RestoreNote(ctx, usecases.RestoreNoteInput{
			ID:     42,
			UserID: userID,
		})
		require.ErrorIs(t, err, usecases.ErrNoteNotFound)
		require.Zero(t, output)
	})

	t.Run("tc4: ok, idempotence", func(t *testing.T) {
		t.Parallel()

		r := require.New(t)
		deps := newDeps(t)
		ctx := newCtx()
		userID := uuid.New()

		deps.repo.EXPECT().RestoreNote(ctx, dto.RestoreNoteQuery{
			ID:     42,
			UserID: userID,
		}).Return(dto.RestoreNoteResult{}, nil).Times(2)

		output1, err := newUsecases(deps).RestoreNote(ctx, usecases.RestoreNoteInput{
			ID:     42,
			UserID: userID,
		})
		r.NoError(err)
		r.Equal(usecases.RestoreNoteOutput{}, output1)

		output2, err := newUsecases(deps).RestoreNote(ctx, usecases.RestoreNoteInput{
			ID:     42,
			UserID: userID,
		})
		r.NoError(err)
		r.Equal(usecases.RestoreNoteOutput{}, output2)
	})
}
