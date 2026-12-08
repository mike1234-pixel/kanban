package store

import (
	"context"
	"testing"

	"kanban/internal/models"
)

// TestSaveUserCreatesPersonalWorkspace checks that SaveUser writes all three
// rows: the user, a workspace named after them, and their owner membership.
func TestSaveUserCreatesPersonalWorkspace(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	var id string
	if err := s.db.QueryRowContext(ctx, `SELECT gen_random_uuid()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	user := models.User{ID: id, Name: "Workspace Test", Email: id + "@example.com", PasswordHash: "x"}
	if _, err := s.SaveUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	// Deleting the user removes the membership (ON DELETE CASCADE), but not
	// the workspace, so delete that first.
	t.Cleanup(func() {
		s.db.Exec(`DELETE FROM workspaces WHERE id IN (SELECT workspace_id FROM workspace_members WHERE user_id = $1)`, id)
		s.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	})

	var name, role string
	err := s.db.QueryRowContext(ctx, `
		SELECT w.name, m.role
		FROM workspace_members m JOIN workspaces w ON w.id = m.workspace_id
		WHERE m.user_id = $1`, id).Scan(&name, &role)
	if err != nil {
		t.Fatalf("no personal workspace: %v", err)
	}
	if name != "Workspace Test's workspace" || role != "owner" {
		t.Fatalf("got workspace %q with role %q, want \"Workspace Test's workspace\" as owner", name, role)
	}
}
