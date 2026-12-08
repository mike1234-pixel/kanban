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
