package store

import (
	"context"
	"errors"
	"testing"

	"kanban/internal/models"
)

// #region Save Board Roles
// TestSaveBoardRoles checks who may create a board in Ada's personal
// workspace: Ada (owner) can, Bo (viewer) gets ErrForbidden, and Carol
// (not a member) gets ErrNotFound.
func TestSaveBoardRoles(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	ada := seedUser(t, s, "Ada Roles")
	bo := seedUser(t, s, "Bo Roles")
	carol := seedUser(t, s, "Carol Roles")

	workspaceID := personalWorkspace(t, s, ada)
	addMember(t, s, workspaceID, bo, "viewer")

	// save creates a new board in Ada's workspace as userID.
	save := func(userID string) error {
		var id string
		if err := s.db.QueryRowContext(ctx, `SELECT gen_random_uuid()`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		_, err := s.SaveBoard(ctx, models.Board{ID: id, Title: "Roles board", WorkspaceID: workspaceID}, userID)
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

// #endregion

// #region Board Reads By Membership
// TestBoardReadsByMembership checks that any member can read a board in
// their workspace, and a non-member can't see it at all.
func TestBoardReadsByMembership(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	b := seedBoard(t, s) // Race Test's board, with three columns
	bo := seedUser(t, s, "Bo Reads")
	carol := seedUser(t, s, "Carol Reads")
	addMember(t, s, b.workspaceID, bo, "viewer")

	board, err := s.GetBoardByID(ctx, b.boardID, bo)
	if err != nil {
		t.Fatal(err)
	}
	if board.ID == "" || len(board.Columns) != 3 {
		t.Fatalf("viewer: got board %q with %d columns, want the board with 3", board.ID, len(board.Columns))
	}

	boards, err := s.GetBoards(ctx, carol)
	if err != nil {
		t.Fatal(err)
	}
	for _, other := range boards {
		if other.ID == board.ID {
			t.Fatal("non-member: GetBoards includes the board")
		}
	}
	if got, err := s.GetBoardByID(ctx, board.ID, carol); err != nil || got.ID != "" {
		t.Fatalf("non-member: got board %q, err %v; want none", got.ID, err)
	}
}

// #endregion

// #region Board Writes By Role
// TestBoardWritesByRole checks that an editor can rename and delete a board,
// a viewer gets ErrForbidden, and a non-member gets ErrNotFound.
func TestBoardWritesByRole(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	b := seedBoard(t, s)
	editor := seedUser(t, s, "Ed Writes")
	viewer := seedUser(t, s, "Bo Writes")
	carol := seedUser(t, s, "Carol Writes")
	addMember(t, s, b.workspaceID, editor, "editor")
	addMember(t, s, b.workspaceID, viewer, "viewer")

	rename := models.Board{ID: b.boardID, Title: "Renamed"}
	if _, err := s.UpdateBoard(ctx, rename, viewer); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer update: got %v, want ErrForbidden", err)
	}
	if _, err := s.UpdateBoard(ctx, rename, carol); !errors.Is(err, ErrNotFound) {
		t.Errorf("non-member update: got %v, want ErrNotFound", err)
	}
	if ok, err := s.UpdateBoard(ctx, rename, editor); err != nil || !ok {
		t.Errorf("editor update: got %v, %v; want true, nil", ok, err)
	}

	if _, err := s.DeleteBoard(ctx, b.boardID, viewer); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer delete: got %v, want ErrForbidden", err)
	}
	if ok, err := s.DeleteBoard(ctx, b.boardID, editor); err != nil || !ok {
		t.Errorf("editor delete: got %v, %v; want true, nil", ok, err)
	}
}

// #endregion
