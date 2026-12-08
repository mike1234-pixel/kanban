package store

import (
	"context"
	"database/sql"
)

// roleRank orders the roles, so a check can ask for "at least editor".
var roleRank = map[string]int{"viewer": 1, "editor": 2, "owner": 3}

// querier is the one method a role lookup needs. *sql.DB and *sql.Tx both
// have it, so a lookup can run on its own or inside a transaction.
type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// requireWorkspaceRole checks userID's role in workspaceID. It returns
// ErrNotFound if they aren't a member (or the workspace doesn't exist),
// ErrForbidden if their role is below minRole, and nil if they're allowed.
// 🧩 Pattern: role-based access control (RBAC).
func requireWorkspaceRole(ctx context.Context, q querier, workspaceID, userID, minRole string) error {
	var role string
	err := q.QueryRowContext(ctx,
		`SELECT role FROM workspace_members WHERE workspace_id = $1 AND user_id = $2`,
		workspaceID, userID).Scan(&role)
	return checkRole(role, err, minRole)
}

// requireBoardRole does the same for a board: it looks up userID's role in
// the board's workspace. No row means the board doesn't exist or userID isn't
// a member, and the two must look the same (404).
func requireBoardRole(ctx context.Context, q querier, boardID, userID, minRole string) error {
	var role string
	err := q.QueryRowContext(ctx, `
		SELECT m.role
		FROM boards b
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE b.id = $1 AND m.user_id = $2`,
		boardID, userID).Scan(&role)
	return checkRole(role, err, minRole)
}

// requireColumnRole does the same for a column, through its board:
// columns → boards → workspace_members.
func requireColumnRole(ctx context.Context, q querier, columnID, userID, minRole string) error {
	var role string
	err := q.QueryRowContext(ctx, `
		SELECT m.role
		FROM columns c
		JOIN boards b ON b.id = c.board_id
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE c.id = $1 AND m.user_id = $2`,
		columnID, userID).Scan(&role)
	return checkRole(role, err, minRole)
}

// requireCardRole does the same for a card:
// cards → columns → boards → workspace_members.
func requireCardRole(ctx context.Context, q querier, cardID, userID, minRole string) error {
	var role string
	err := q.QueryRowContext(ctx, `
		SELECT m.role
		FROM cards ca
		JOIN columns col ON col.id = ca.column_id
		JOIN boards b ON b.id = col.board_id
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE ca.id = $1 AND m.user_id = $2`,
		cardID, userID).Scan(&role)
	return checkRole(role, err, minRole)
}

// checkRole turns a role lookup's result into ErrNotFound, ErrForbidden or nil.
func checkRole(role string, err error, minRole string) error {
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if roleRank[role] < roleRank[minRole] {
		return ErrForbidden
	}
	return nil
}
