package store

import (
	"context"
	"errors"
	"testing"

	"kanban/internal/models"
)

// TestSaveBoardRoles checks who may create a board in Ada's personal
// workspace: Ada (owner) can, Bo (viewer) gets ErrForbidden, and Carol
// (not a member) gets ErrNotFound.
func TestSaveBoardRoles(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	ada := seedUser(t, s, "Ada Roles")
	bo := seedUser(t, s, "Bo Roles")
	carol := seedUser(t, s, "Carol Roles")

	var workspaceID string
	if err := s.db.QueryRowContext(ctx,
		`SELECT workspace_id FROM workspace_members WHERE user_id = $1`, ada).Scan(&workspaceID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO workspace_members (workspace_id, user_id, role) VALUES ($1, $2, 'viewer')`, workspaceID, bo); err != nil {
		t.Fatal(err)
	}

	// save creates a new board in Ada's workspace as userID.
	save := func(userID string) error {
		var id string
		if err := s.db.QueryRowContext(ctx, `SELECT gen_random_uuid()`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		_, err := s.SaveBoard(ctx, models.Board{ID: id, Title: "Roles board", WorkspaceID: workspaceID, OwnerID: userID})
		return err
	}

	if err := save(ada); err != nil {
		t.Errorf("owner: got %v, want nil", err)
	}
	if err := save(bo); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer: got %v, want ErrForbidden", err)
	}
	if err := save(carol); !errors.Is(err, ErrNotFound) {
		t.Errorf("not a member: got %v, want ErrNotFound", err)
	}
}
