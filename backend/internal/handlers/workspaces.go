package handlers

import (
	"net/http"

	"kanban/internal/store"
)

type WorkspaceHandler struct {
	Store store.Store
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
