package store

import (
	"context"
	"errors"
	"testing"

	"kanban/internal/models"
)

// #region Get Columns With Cards One Board
// TestGetColumnsWithCardsOneBoard checks a board only gets its own cards,
// with another user's board and card in the database too (#9).
func TestGetColumnsWithCardsOneBoard(t *testing.T) {
	s := testStore(t)
	ada := seedBoard(t, s)
	seedBoard(t, s) // someone else's board, with its own card

	var boardID string
	if err := s.db.QueryRow(`SELECT board_id FROM columns WHERE id = $1`, ada.todo).Scan(&boardID); err != nil {
		t.Fatal(err)
	}

	columns, err := s.GetColumnsWithCards(context.Background(), boardID, ada.ownerID)
	if err != nil {
		t.Fatal(err)
	}
	cards := 0
	for _, col := range columns {
		for _, card := range col.Cards {
			if card.ID != ada.cardID {
				t.Fatalf("got card %s, which isn't on this board", card.ID)
			}
			cards++
		}
	}
	if len(columns) != 3 || cards != 1 {
		t.Fatalf("got %d columns and %d cards; want 3 and 1", len(columns), cards)
	}
}

// #endregion

// #region Columns By Role
// TestColumnsByRole checks that any member can read a column, an editor can
// add, rename and delete one, a viewer gets ErrForbidden, and a non-member
// gets ErrNotFound.
func TestColumnsByRole(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	b := seedBoard(t, s)
	editor := seedUser(t, s, "Ed Columns")
	viewer := seedUser(t, s, "Bo Columns")
	carol := seedUser(t, s, "Carol Columns")
	addMember(t, s, b.workspaceID, editor, "editor")
	addMember(t, s, b.workspaceID, viewer, "viewer")

	if col, err := s.GetColumnByID(ctx, b.todo, viewer); err != nil || col.ID != b.todo {
		t.Errorf("viewer read: got %q, %v; want the column", col.ID, err)
	}
	if col, err := s.GetColumnByID(ctx, b.todo, carol); err != nil || col.ID != "" {
		t.Errorf("non-member read: got %q, %v; want none", col.ID, err)
	}

	var id string
	if err := s.db.QueryRowContext(ctx, `SELECT gen_random_uuid()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	col := models.Column{ID: id, BoardID: b.boardID, Title: "review", Position: 3}

	if _, err := s.SaveColumn(ctx, col, viewer); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer create: got %v, want ErrForbidden", err)
	}
	if _, err := s.SaveColumn(ctx, col, carol); !errors.Is(err, ErrNotFound) {
		t.Errorf("non-member create: got %v, want ErrNotFound", err)
	}
	if ok, err := s.SaveColumn(ctx, col, editor); err != nil || !ok {
		t.Fatalf("editor create: got %v, %v; want true, nil", ok, err)
	}

	col.Title = "in review"
	if _, err := s.UpdateColumn(ctx, col, viewer); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer update: got %v, want ErrForbidden", err)
	}
	if ok, err := s.UpdateColumn(ctx, col, editor); err != nil || !ok {
		t.Errorf("editor update: got %v, %v; want true, nil", ok, err)
	}

	if _, err := s.DeleteColumn(ctx, col.ID, viewer); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer delete: got %v, want ErrForbidden", err)
	}
	if ok, err := s.DeleteColumn(ctx, col.ID, editor); err != nil || !ok {
		t.Errorf("editor delete: got %v, %v; want true, nil", ok, err)
	}
}

// #endregion
