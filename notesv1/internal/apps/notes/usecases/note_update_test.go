package usecases_test

import (
	"errors"
	"notesv1/internal/apps/notes/dto"
	"notesv1/internal/apps/notes/usecases"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUpdateNote(t *testing.T) {
	t.Parallel()

	t.Run("tc1: ok, updates title and body", func(t *testing.T) {
		t.Parallel()

		r := require.New(t)
		deps := newDeps(t)
		ctx := newCtx()

		inputID := int64(42)
		inputTitle := "title1"
		inputBody := new("body1")
		inputUserID := uuid.New()
		now := time.Now()
		tags := []string{"tag1", "tag2"}

		deps.timeProvider.EXPECT().Now().Return(now)
		deps.repo.EXPECT().UpdateNote(ctx, dto.UpdateNoteCommand{
			ID:        inputID,
			Title:     inputTitle,
			Body:      inputBody,
			UserID:    inputUserID,
			UpdatedAt: now,
		}).Return(dto.UpdateNoteResult{}, nil)

		deps.repo.EXPECT().RemoveNoteTags(ctx, dto.RemoveNoteTagsCommand{
			ID:     inputID,
			UserID: inputUserID,
		}).Return(dto.RemoveNoteTagsResult{}, nil)

		deps.repo.EXPECT().AddNoteTags(ctx, dto.AddNoteTagsCommand{
			ID:     inputID,
			UserID: inputUserID,
			Tags:   tags,
		}).Return(dto.AddNoteTagsResult{}, nil)

		output, err := newUsecases(deps).UpdateNote(ctx, usecases.UpdateNoteInput{
			ID:     inputID,
			Title:  inputTitle,
			Body:   inputBody,
			UserID: inputUserID,
			Tags:   tags,
		})
		r.NoError(err)
		r.Equal(usecases.UpdateNoteOutput{Tags: tags}, output)
	})

	t.Run("tc2: ok, nil body", func(t *testing.T) {
		t.Parallel()

		r := require.New(t)
		deps := newDeps(t)
		ctx := newCtx()
		now := time.Now()

		userID := uuid.New()
		id := int64(42)
		tags := []string{"tag1", "tag2"}

		deps.timeProvider.EXPECT().Now().Return(now)
		deps.repo.EXPECT().UpdateNote(ctx, dto.UpdateNoteCommand{
			ID:        id,
			Title:     "title1",
			Body:      nil,
			UserID:    userID,
			UpdatedAt: now,
		}).Return(dto.UpdateNoteResult{}, nil)

		deps.repo.EXPECT().RemoveNoteTags(ctx, dto.RemoveNoteTagsCommand{
			ID:     id,
			UserID: userID,
		}).Return(dto.RemoveNoteTagsResult{}, nil)

		deps.repo.EXPECT().AddNoteTags(ctx, dto.AddNoteTagsCommand{
			ID:     id,
			UserID: userID,
			Tags:   tags,
		}).Return(dto.AddNoteTagsResult{}, nil)

		output, err := newUsecases(deps).UpdateNote(ctx, usecases.UpdateNoteInput{
			ID:     id,
			Title:  "title1",
			UserID: userID,
			Tags:   tags,
		})
		r.NoError(err)
		r.Equal(usecases.UpdateNoteOutput{Tags: tags}, output)
	})

	t.Run("tc3: ok, title has 256 symbols", func(t *testing.T) {
		t.Parallel()

		r := require.New(t)
		deps := newDeps(t)
		ctx := newCtx()
		now := time.Now()

		userID := uuid.New()
		title := strings.Repeat("я", 256)
		id := int64(42)
		tags := []string{"tag1", "tag2"}

		deps.timeProvider.EXPECT().Now().Return(now)
		deps.repo.EXPECT().UpdateNote(ctx, dto.UpdateNoteCommand{
			ID:        id,
			Title:     title,
			Body:      nil,
			UserID:    userID,
			UpdatedAt: now,
		}).Return(dto.UpdateNoteResult{}, nil)

		deps.repo.EXPECT().RemoveNoteTags(ctx, dto.RemoveNoteTagsCommand{
			ID:     id,
			UserID: userID,
		}).Return(dto.RemoveNoteTagsResult{}, nil)

		deps.repo.EXPECT().AddNoteTags(ctx, dto.AddNoteTagsCommand{
			ID:     id,
			UserID: userID,
			Tags:   tags,
		}).Return(dto.AddNoteTagsResult{}, nil)

		output, err := newUsecases(deps).UpdateNote(ctx, usecases.UpdateNoteInput{
			ID:     id,
			Title:  title,
			UserID: userID,
			Tags:   tags,
		})
		r.NoError(err)
		r.Equal(usecases.UpdateNoteOutput{Tags: tags}, output)
	})

	t.Run("tc4: error, zero id", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		title := "title1"
		userID := uuid.New()
		tags := []string{"tag1", "tag2"}

		output, err := newUsecases(deps).UpdateNote(newCtx(), usecases.UpdateNoteInput{
			Title:  title,
			UserID: userID,
			Tags:   tags,
		})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc5: error, negative id", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		title := "title1"
		userID := uuid.New()
		tags := []string{"tag1", "tag2"}

		output, err := newUsecases(deps).UpdateNote(newCtx(), usecases.UpdateNoteInput{
			ID:     -1,
			Title:  title,
			UserID: userID,
			Tags:   tags,
		})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc6: error, empty title", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		id := int64(42)
		userID := uuid.New()
		tags := []string{"tag1", "tag2"}

		output, err := newUsecases(deps).UpdateNote(newCtx(), usecases.UpdateNoteInput{
			ID:     id,
			UserID: userID,
			Tags:   tags,
		})
		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc7: error, title is longer than 256 symbols", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		title := strings.Repeat("я", 257)
		userID := uuid.New()
		tags := []string{"tag1", "tag2"}
		id := int64(42)

		output, err := newUsecases(deps).UpdateNote(newCtx(), usecases.UpdateNoteInput{
			ID:     id,
			Title:  title,
			UserID: userID,
			Tags:   tags,
		})

		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc8: error, empty body", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		id := int64(42)
		userID := uuid.New()
		tags := []string{"tag1", "tag2"}

		output, err := newUsecases(deps).UpdateNote(newCtx(), usecases.UpdateNoteInput{
			ID:     id,
			Title:  "title1",
			Body:   new(""),
			UserID: userID,
			Tags:   tags,
		})

		require.Error(t, err)
		require.ErrorIs(t, err, usecases.ErrValidation)
		require.Zero(t, output)
	})

	t.Run("tc9: error, note not found", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		ctx := newCtx()
		now := time.Now()

		userID := uuid.New()
		id := int64(42)
		title := "title1"
		tags := []string{"tag1", "tag2"}

		deps.timeProvider.EXPECT().Now().Return(now)
		deps.repo.EXPECT().UpdateNote(ctx, dto.UpdateNoteCommand{ID: id, Title: title, UserID: userID, UpdatedAt: now}).
			Return(dto.UpdateNoteResult{}, usecases.ErrNoteNotFound)

		output, err := newUsecases(deps).UpdateNote(ctx, usecases.UpdateNoteInput{
			ID:     id,
			Title:  title,
			UserID: userID,
			Tags:   tags,
		})
		require.ErrorIs(t, err, usecases.ErrNoteNotFound)
		require.Zero(t, output)
	})

	t.Run("tc10: error, repository failure", func(t *testing.T) {
		t.Parallel()

		deps := newDeps(t)
		ctx := newCtx()
		repositoryErr := errors.New("database unavailable")
		now := time.Now()
		userID := uuid.New()

		deps.timeProvider.EXPECT().Now().Return(now)
		deps.repo.EXPECT().UpdateNote(ctx, dto.UpdateNoteCommand{ID: 42, Title: "title1", UserID: userID, UpdatedAt: now}).
			Return(dto.UpdateNoteResult{}, repositoryErr)

		output, err := newUsecases(deps).UpdateNote(ctx, usecases.UpdateNoteInput{ID: 42, Title: "title1", UserID: userID})
		require.ErrorIs(t, err, repositoryErr)
		require.Zero(t, output)
	})
}
