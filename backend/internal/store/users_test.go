package store

import (
	"context"
	"errors"
	"sync"
	"testing"

	"kanban/internal/models"
)

// #region Helpers
// seedUser signs up a user through SaveUser, so they also get a personal
// workspace, and returns their id. The cleanup deletes the workspaces they
// own before the user; DeleteUser itself would refuse while a test's other
// members are still in them.
func seedUser(t *testing.T, s *PostgresStore, name string) string {
	t.Helper()
	ctx := context.Background()

	var id string
	if err := s.db.QueryRowContext(ctx, `SELECT gen_random_uuid()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	user := models.User{ID: id, Name: name, Email: id + "@example.com", PasswordHash: "x"}
	if _, err := s.SaveUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.db.Exec(`DELETE FROM workspaces WHERE id IN (SELECT workspace_id FROM workspace_members WHERE user_id = $1)`, id)
		s.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	})
	return id
}

// personalWorkspace returns the id of the workspace SaveUser created for userID.
func personalWorkspace(t *testing.T, s *PostgresStore, userID string) string {
	t.Helper()
	var id string
	if err := s.db.QueryRowContext(context.Background(),
		`SELECT workspace_id FROM workspace_members WHERE user_id = $1 AND role = 'owner'`, userID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// addMember puts userID into workspaceID with role.
func addMember(t *testing.T, s *PostgresStore, workspaceID, userID, role string) {
	t.Helper()
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO workspace_members (workspace_id, user_id, role) VALUES ($1, $2, $3)`, workspaceID, userID, role); err != nil {
		t.Fatal(err)
	}
}

// #endregion

// #region Save User Creates Personal Workspace
// TestSaveUserCreatesPersonalWorkspace checks that SaveUser writes all three
// rows: the user, a workspace named after them, and their owner membership.
func TestSaveUserCreatesPersonalWorkspace(t *testing.T) {
	s := testStore(t)
	id := seedUser(t, s, "Workspace Test")

	var name, role string
	err := s.db.QueryRowContext(context.Background(), `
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

// #endregion

// #region Get Workspaces
// TestGetWorkspaces checks a new user sees exactly one workspace: their
// personal one, as owner.
func TestGetWorkspaces(t *testing.T) {
	s := testStore(t)
	id := seedUser(t, s, "List Test")

	got, err := s.GetWorkspaces(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "List Test's workspace" || got[0].Role != "owner" {
		t.Fatalf("got %+v, want one \"List Test's workspace\" as owner", got)
	}
}

// #endregion

// #region Add Member
// TestAddMember checks that an owner can invite by email, the invitee then
// sees the workspace, a second invite is ErrMemberExists, and an editor
// can't invite (ErrForbidden).
func TestAddMember(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	ada := seedUser(t, s, "Ada Invite")
	bo := seedUser(t, s, "Bo Invite")
	carol := seedUser(t, s, "Carol Invite")
	workspaceID := personalWorkspace(t, s, ada)

	if _, err := s.AddMember(ctx, workspaceID, bo+"@example.com", "editor", ada); err != nil {
		t.Fatalf("owner invite: %v", err)
	}
	members, err := s.GetMembers(ctx, workspaceID, bo)
	if err != nil || len(members) != 2 {
		t.Fatalf("members as Bo: got %d, %v; want 2", len(members), err)
	}

	if _, err := s.AddMember(ctx, workspaceID, bo+"@example.com", "viewer", ada); !errors.Is(err, ErrMemberExists) {
		t.Errorf("second invite: got %v, want ErrMemberExists", err)
	}
	if _, err := s.AddMember(ctx, workspaceID, carol+"@example.com", "viewer", bo); !errors.Is(err, ErrForbidden) {
		t.Errorf("editor invite: got %v, want ErrForbidden", err)
	}
	if _, err := s.AddMember(ctx, workspaceID, "nobody@example.com", "viewer", ada); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("unknown email: got %v, want ErrUserNotFound", err)
	}
}

// #endregion

// #region Update And Remove Member
// TestUpdateAndRemoveMember checks that an owner can change a role and
// remove a member, an editor can't, and a non-member target is
// ErrMemberNotFound.
func TestUpdateAndRemoveMember(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	ada := seedUser(t, s, "Ada Manage")
	bo := seedUser(t, s, "Bo Manage")
	carol := seedUser(t, s, "Carol Manage")
	workspaceID := personalWorkspace(t, s, ada)
	addMember(t, s, workspaceID, bo, "editor")

	if err := s.UpdateMemberRole(ctx, workspaceID, ada, "viewer", bo); !errors.Is(err, ErrForbidden) {
		t.Errorf("editor changes a role: got %v, want ErrForbidden", err)
	}
	if err := s.UpdateMemberRole(ctx, workspaceID, carol, "viewer", ada); !errors.Is(err, ErrMemberNotFound) {
		t.Errorf("change a non-member: got %v, want ErrMemberNotFound", err)
	}
	if err := s.UpdateMemberRole(ctx, workspaceID, bo, "viewer", ada); err != nil {
		t.Errorf("owner changes a role: %v", err)
	}
	if err := s.RemoveMember(ctx, workspaceID, bo, ada); err != nil {
		t.Errorf("owner removes a member: %v", err)
	}
	if _, err := s.GetMembers(ctx, workspaceID, bo); !errors.Is(err, ErrNotFound) {
		t.Errorf("removed member lists members: got %v, want ErrNotFound", err)
	}
}

// #endregion

// #region Last Owner
// TestLastOwner checks that the only owner can't be demoted or removed.
func TestLastOwner(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	ada := seedUser(t, s, "Ada Last")
	workspaceID := personalWorkspace(t, s, ada)

	if err := s.UpdateMemberRole(ctx, workspaceID, ada, "editor", ada); !errors.Is(err, ErrLastOwner) {
		t.Errorf("demote the only owner: got %v, want ErrLastOwner", err)
	}
	if err := s.RemoveMember(ctx, workspaceID, ada, ada); !errors.Is(err, ErrLastOwner) {
		t.Errorf("remove the only owner: got %v, want ErrLastOwner", err)
	}
}

// #endregion

// #region Last Owner Concurrent
// TestLastOwnerConcurrent has two owners demote each other at the same moment,
// many times. Without the FOR UPDATE lock, both could see "two owners" and
// both succeed, leaving none. With it, exactly one succeeds every time.
func TestLastOwnerConcurrent(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	ada := seedUser(t, s, "Ada Race")
	bo := seedUser(t, s, "Bo Race")
	workspaceID := personalWorkspace(t, s, ada)
	addMember(t, s, workspaceID, bo, "owner")

	for i := 0; i < 20; i++ {
		var wg sync.WaitGroup
		errs := make(chan error, 2)
		wg.Add(2)
		go func() { defer wg.Done(); errs <- s.UpdateMemberRole(ctx, workspaceID, bo, "editor", ada) }()
		go func() { defer wg.Done(); errs <- s.UpdateMemberRole(ctx, workspaceID, ada, "editor", bo) }()
		wg.Wait()
		close(errs)

		succeeded := 0
		for err := range errs {
			if err == nil {
				succeeded++
			}
		}
		if succeeded != 1 {
			t.Fatalf("round %d: %d demotions succeeded, want exactly 1", i, succeeded)
		}

		// Make both owners again for the next round.
		if _, err := s.db.ExecContext(ctx, `UPDATE workspace_members SET role = 'owner' WHERE workspace_id = $1`, workspaceID); err != nil {
			t.Fatal(err)
		}
	}
}

// #endregion

// #region Delete User Workspaces
// TestDeleteUserWorkspaces checks that deleting a user deletes the
// workspace only they were in, along with its boards, and refuses while
// they're the only owner of a workspace that others are in.
func TestDeleteUserWorkspaces(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	b := seedBoard(t, s) // Race Test, alone in their workspace, with a board
	ada := seedUser(t, s, "Ada Delete")
	bo := seedUser(t, s, "Bo Delete")
	addMember(t, s, personalWorkspace(t, s, ada), bo, "editor")

	if _, err := s.DeleteUser(ctx, ada); !errors.Is(err, ErrLastOwner) {
		t.Errorf("only owner with an editor: got %v, want ErrLastOwner", err)
	}

	if ok, err := s.DeleteUser(ctx, b.ownerID); err != nil || !ok {
		t.Fatalf("alone in workspace: got %v, %v; want true, nil", ok, err)
	}
	var left int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM boards WHERE id = $1`, b.boardID).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Error("their workspace's board is still there")
	}
}

// #endregion
