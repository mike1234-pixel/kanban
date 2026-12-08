package store

import (
	"context"
	"database/sql"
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

// #region Get Members
// GetMembers lists workspaceID's members. Any member can see them; anyone
// else gets ErrNotFound.
func (s *PostgresStore) GetMembers(ctx context.Context, workspaceID, userID string) ([]models.Member, error) {
	if err := requireWorkspaceRole(ctx, s.db, workspaceID, userID, "viewer"); err != nil {
		return nil, err
	}

	query := `
		SELECT u.id, u.name, u.email, m.role
		FROM workspace_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.workspace_id = $1
		ORDER BY m.created_at`
	rows, err := s.db.QueryContext(ctx, query, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []models.Member{}
	for rows.Next() {
		var m models.Member
		if err := rows.Scan(&m.UserID, &m.Name, &m.Email, &m.Role); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

//#endregion

// #region Add Member
// AddMember adds the user with this email to workspaceID with role. Only an
// owner can: ErrNotFound for non-members, ErrForbidden for editors and
// viewers. ErrUserNotFound if nobody has the email, ErrMemberExists if
// they're already in (the composite primary key rejects the second row).
func (s *PostgresStore) AddMember(ctx context.Context, workspaceID, email, role, userID string) (models.Member, error) {
	if err := requireWorkspaceRole(ctx, s.db, workspaceID, userID, "owner"); err != nil {
		return models.Member{}, err
	}

	m := models.Member{Email: email, Role: role}
	err := s.db.QueryRowContext(ctx, `SELECT id, name FROM users WHERE email = $1`, email).Scan(&m.UserID, &m.Name)
	if err == sql.ErrNoRows {
		return models.Member{}, ErrUserNotFound
	}
	if err != nil {
		return models.Member{}, err
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO workspace_members (workspace_id, user_id, role) VALUES ($1, $2, $3)`,
		workspaceID, m.UserID, role)
	if isUniqueViolation(err) {
		return models.Member{}, ErrMemberExists
	}
	if err != nil {
		return models.Member{}, err
	}
	return m, nil
}

//#endregion

// #region Update Member Role
// UpdateMemberRole changes memberID's role in workspaceID. Owners only
// (ErrNotFound / ErrForbidden), and ErrMemberNotFound if memberID isn't in it.
func (s *PostgresStore) UpdateMemberRole(ctx context.Context, workspaceID, memberID, role, userID string) error {
	if err := requireWorkspaceRole(ctx, s.db, workspaceID, userID, "owner"); err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx,
		`UPDATE workspace_members SET role = $1 WHERE workspace_id = $2 AND user_id = $3`,
		role, workspaceID, memberID)
	return memberRowsAffected(res, err)
}

//#endregion

// #region Remove Member
// RemoveMember takes memberID out of workspaceID. Owners only. The boards
// stay (they belong to the workspace); memberID now gets 404s for them.
func (s *PostgresStore) RemoveMember(ctx context.Context, workspaceID, memberID, userID string) error {
	if err := requireWorkspaceRole(ctx, s.db, workspaceID, userID, "owner"); err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx,
		`DELETE FROM workspace_members WHERE workspace_id = $1 AND user_id = $2`,
		workspaceID, memberID)
	return memberRowsAffected(res, err)
}

// memberRowsAffected turns "no row changed" into ErrMemberNotFound.
func memberRowsAffected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrMemberNotFound
	}
	return nil
}

//#endregion
