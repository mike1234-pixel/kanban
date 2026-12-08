package store

import (
	"context"
	"kanban/internal/models"
)

// #region Get Workspaces
// GetWorkspaces lists the workspaces userID belongs to, with their role in
// each, oldest membership first (so the personal workspace comes first).
// WHERE m.user_id uses workspace_members_user_id_idx.
func (s *PostgresStore) GetWorkspaces(ctx context.Context, userID string) ([]models.Workspace, error) {
	query := `
		SELECT w.id, w.name, m.role
		FROM workspace_members m
		JOIN workspaces w ON w.id = m.workspace_id
		WHERE m.user_id = $1
		ORDER BY m.created_at`
	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	workspaces := []models.Workspace{}
	for rows.Next() {
		var w models.Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Role); err != nil {
			return nil, err
		}
		workspaces = append(workspaces, w)
	}
	return workspaces, rows.Err()
}

//#endregion
