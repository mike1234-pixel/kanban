package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"kanban/internal/models"
	"kanban/internal/store"

	"github.com/go-playground/validator/v10"
)

type CardHandler struct {
	Store    store.Store
	Validate *validator.Validate
}

// #region Create Card
func (h *CardHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	var card models.Card

	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidJSON, "Invalid JSON payload")
		return
	}

	if err := h.Validate.Struct(card); err != nil {
		writeError(w, http.StatusBadRequest, codeValidationFailed, err.Error())
		return
	}

	saved, err := h.Store.SaveCard(r.Context(), card, user.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeColumnNotFound, "Column not found")
		return
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, codeForbidden, "Your role in this workspace can't do this")
		return
	case err != nil:
		writeInternalError(w, r, err)
		return
	case !saved:
		writeError(w, http.StatusNotFound, codeColumnNotFound, "Column not found")
		return
	}

	card.Version = 1 // the insert doesn't set version, so the column's DEFAULT 1 applies
	writeJSON(w, http.StatusCreated, card)
}

// #endregion

// #region List Cards
func (h *CardHandler) ListCards(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	cards, err := h.Store.GetCards(r.Context(), user.ID)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, cards)
}

// #endregion

// #region Get Card
func (h *CardHandler) GetCard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")

	card, err := h.Store.GetCardByID(r.Context(), id, user.ID)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}
	if card.ID == "" {
		writeError(w, http.StatusNotFound, codeCardNotFound, "Card not found")
		return
	}

	writeJSON(w, http.StatusOK, card)
}

// #endregion

// #region Update Card
func (h *CardHandler) UpdateCard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")

	var card models.Card
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidJSON, "Invalid JSON payload")
		return
	}

	if err := h.Validate.Struct(card); err != nil {
		writeError(w, http.StatusBadRequest, codeValidationFailed, err.Error())
		return
	}
	// The version the client read. Without it there's nothing to compare, and
	// the save could overwrite someone else's change.
	if card.Version < 1 {
		writeError(w, http.StatusBadRequest, codeValidationFailed, "version is required")
		return
	}

	success, err := h.Store.UpdateCard(r.Context(), id, card, user.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeCardNotFound, "Card not found")
		return
	case errors.Is(err, store.ErrColumnNotFound):
		writeError(w, http.StatusNotFound, codeColumnNotFound, "Column not found")
		return
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, codeForbidden, "Your role in this workspace can't do this")
		return
	case errors.Is(err, store.ErrVersionConflict):
		writeError(w, http.StatusConflict, codeCardVersionConflict, "Someone else changed this card. Reload it and try again.")
		return
	case err != nil:
		writeInternalError(w, r, err)
		return
	case !success:
		writeError(w, http.StatusNotFound, codeCardNotFound, "Card not found")
		return
	}

	updatedCard, err := h.Store.GetCardByID(r.Context(), id, user.ID)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, updatedCard)
}

//# endregion

// #region Delete Card
func (h *CardHandler) DeleteCard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")

	success, err := h.Store.DeleteCard(r.Context(), id, user.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeCardNotFound, "Card not found")
		return
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, codeForbidden, "Your role in this workspace can't do this")
		return
	case err != nil:
		writeInternalError(w, r, err)
		return
	case !success:
		writeError(w, http.StatusNotFound, codeCardNotFound, "Card not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

//# endregion

// #region Move Card
func (h *CardHandler) MoveCard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	var request struct {
		ColumnID string `json:"column_id" validate:"required,uuid"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidJSON, "Invalid JSON payload")
		return
	}
	if err := h.Validate.Struct(request); err != nil {
		writeError(w, http.StatusBadRequest, codeValidationFailed, err.Error())
		return
	}

	moved, err := h.Store.MoveCard(r.Context(), r.PathValue("id"), request.ColumnID, user.ID)
	switch {
	case errors.Is(err, store.ErrColumnNotFound):
		writeError(w, http.StatusNotFound, codeColumnNotFound, "Column not found")
		return
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, codeForbidden, "Your role in this workspace can't do this")
		return
	case err != nil:
		writeInternalError(w, r, err)
		return
	case !moved:
		writeError(w, http.StatusNotFound, codeCardNotFound, "Card not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

//#endregion

// #region Get Card Movements
func (h *CardHandler) GetCardMovements(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)

	if !ok {
		return
	}

	id := r.PathValue("id")

	cardMovements, err := h.Store.GetCardMovements(r.Context(), id, user.ID)

	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeCardNotFound, "Card not found")
		return
	case err != nil:
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, cardMovements)
}

// #endregion
