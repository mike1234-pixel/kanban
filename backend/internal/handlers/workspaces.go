package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"kanban/internal/store"

	"github.com/go-playground/validator/v10"
)

type WorkspaceHandler struct {
	Store    store.Store
	Validate *validator.Validate
}

// #region List Workspaces
func (h *WorkspaceHandler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	workspaces, err := h.Store.GetWorkspaces(r.Context(), user.ID)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, workspaces)
}

//#endregion

// #region List Members
func (h *WorkspaceHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	members, err := h.Store.GetMembers(r.Context(), r.PathValue("id"), user.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeWorkspaceNotFound, "Workspace not found")
		return
	case err != nil:
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, members)
}

//#endregion

// #region Add Member
// AddMember invites an existing user, by email, with a role. Owners only.
func (h *WorkspaceHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	var payload struct {
		Email string `json:"email" validate:"required,email,max=254"`
		Role  string `json:"role" validate:"required,oneof=owner editor viewer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidJSON, "Invalid JSON payload")
		return
	}
	if err := h.Validate.Struct(payload); err != nil {
		writeError(w, http.StatusBadRequest, codeValidationFailed, err.Error())
		return
	}

	member, err := h.Store.AddMember(r.Context(), r.PathValue("id"), payload.Email, payload.Role, user.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeWorkspaceNotFound, "Workspace not found")
		return
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, codeForbidden, "Only owners can invite members")
		return
	case errors.Is(err, store.ErrUserNotFound):
		writeError(w, http.StatusNotFound, codeUserNotFound, "No user has that email")
		return
	case errors.Is(err, store.ErrMemberExists):
		writeError(w, http.StatusConflict, codeMemberExists, "That user is already a member")
		return
	case err != nil:
		writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, member)
}

//#endregion
