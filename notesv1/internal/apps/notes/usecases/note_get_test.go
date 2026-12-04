package usecases_test

import (
	"errors"
	"notesv1/internal/apps/notes/dto"
	"notesv1/internal/apps/notes/models"
	"notesv1/internal/apps/notes/usecases"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestGetNote(t *testing.T) {
	t.Parallel()

	t.Run("tc1: ok, returns note by id", func(t *testing.T) {
		t.Parallel()

		r := require.New(t)
		deps := newDeps(t)
		ctx := newCtx()

		inputID := int64(42)
		userID := uuid.New()
		tags := []string{"tag1", "tag2"}

		note := &models.Note{
			ID:        inputID,
			Title:     "title1",
			Body:      new(string),
			Tags:      tags,
			CreatedAt: time.Now(),
			UserID:    userID,
		}

		deps.repo.EXPECT().GetNote(ctx, dto.GetNoteQuery{
			ID:     inputID,
			UserID: userID,
		}).Return(dto.GetNoteResult{Note: note}, nil).Times(1)

		output, err := newUsecases(deps).GetNote(ctx, usecases.GetNoteInput{ID: inputID, UserID: userID})
		r.NoError(err)
		r.Equal(note, output.Note)
	})

	t.Run("tc2: error, zero id", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		userID := uuid.New()

		output, err := newUsecases(deps).GetNote(newCtx(), usecases.GetNoteInput{UserID: userID})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc3: error, negative id", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		userID := uuid.New()

		output, err := newUsecases(deps).GetNote(newCtx(), usecases.GetNoteInput{ID: -1, UserID: userID})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc4: error, note not found", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		ctx := newCtx()
		userID := uuid.New()

		deps.repo.EXPECT().GetNote(ctx, dto.GetNoteQuery{ID: 42, UserID: userID}).
			Return(dto.GetNoteResult{}, usecases.ErrNoteNotFound)

		output, err := newUsecases(deps).GetNote(ctx, usecases.GetNoteInput{ID: 42, UserID: userID})
		require.ErrorIs(t, err, usecases.ErrNoteNotFound)
		require.Zero(t, output)
	})

	t.Run("tc5: error, repository failure", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		ctx := newCtx()
		repositoryErr := errors.New("database unavailable")

		userID := uuid.New()

		deps.repo.EXPECT().GetNote(ctx, dto.GetNoteQuery{ID: 42, UserID: userID}).
			Return(dto.GetNoteResult{}, repositoryErr)

		output, err := newUsecases(deps).GetNote(ctx, usecases.GetNoteInput{ID: 42, UserID: userID})
		require.ErrorIs(t, err, repositoryErr)
		require.Zero(t, output)
	})
}
