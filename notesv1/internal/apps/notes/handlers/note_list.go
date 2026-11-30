package handlers

import (
	"errors"
	"net/http"
	"notesv1/internal/apps/notes/usecases"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type ListNotesResponseItems struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      *string   `json:"body,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListNotesResponse struct {
	Items []ListNotesResponseItems `json:"items"`
}

func (h *Handlers) ListNotes(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "X-User-ID header is required")

		return
	}

	userIDParsed, err := uuid.Parse(userID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-User-ID header is not a valid UUID")

		return
	}

	ctx := r.Context()

	var tag *string

	if r.URL.Query().Has("tag") {
		value := r.URL.Query().Get("tag")
		tag = &value
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "20"
	}

	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}

	includeArchivedStr := r.URL.Query().Get("include_archived")

	var includeArchived bool
	if includeArchivedStr == "" {
		includeArchived = false
	} else {
		parsed, err := strconv.ParseBool(includeArchivedStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid include_archived value")

			return
		}

		includeArchived = parsed
	}

	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid limit")

		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid offset")

		return
	}

	var query *string
	if q := r.URL.Query().Get("q"); q != "" {
		query = &q
	}

	result, err := h.usecases.ListNotes(ctx, usecases.ListNotesInput{Limit: limit, Offset: offset, IncludeArchived: includeArchived, UserID: userIDParsed, Tag: tag, Query: query})
	if err != nil {
		switch {
		case errors.Is(err, usecases.ErrValidation):
			writeError(w, http.StatusBadRequest, "invalid validation")
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}

		return
	}

	response := ListNotesResponse{
		Items: make([]ListNotesResponseItems, 0, len(result.Items)),
	}
	for _, note := range result.Items {
		response.Items = append(response.Items, ListNotesResponseItems{
			ID:        note.ID,
			Title:     note.Title,
			Body:      note.Body,
			Tags:      note.Tags,
			CreatedAt: note.CreatedAt,
			UpdatedAt: note.UpdatedAt,
		})
	}

	writeJSON(w, http.StatusOK, response)
}
