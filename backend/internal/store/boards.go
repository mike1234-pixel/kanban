package store

import (
	"context"
	"database/sql"
	"kanban/internal/models"
	"time"
)

// #region Save Board
// SaveBoard returns ErrNotFound if the caller (board.OwnerID) isn't a member
// of board.WorkspaceID, and ErrForbidden if they're only a viewer.
func (s *PostgresStore) SaveBoard(ctx context.Context, board models.Board) (time.Time, error) {
	if err := requireWorkspaceRole(ctx, s.db, board.WorkspaceID, board.OwnerID, "editor"); err != nil {
		return time.Time{}, err
	}

	// owner_id is still written until the contract migration drops it.
	query := `INSERT INTO boards (id, title, owner_id, workspace_id) VALUES ($1, $2, $3, $4) RETURNING created_at`
	var createdAt time.Time
	err := s.db.QueryRowContext(ctx, query, board.ID, board.Title, board.OwnerID, board.WorkspaceID).Scan(&createdAt)
	if isUniqueViolation(err) {
		return time.Time{}, ErrBoardExists
	}
	return createdAt, err
}

//#endregion

// #region Get Boards
// GetBoards lists every board in every workspace userID is a member of,
// whatever their role.
func (s *PostgresStore) GetBoards(ctx context.Context, userID string) ([]models.Board, error) {
	query := `
		SELECT b.id, b.title, b.workspace_id, b.created_at
		FROM boards b
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE m.user_id = $1
		ORDER BY b.created_at DESC`
	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	boards := []models.Board{}
	for rows.Next() {
		var b models.Board
		b.Columns = []models.Column{}
		if err := rows.Scan(&b.ID, &b.Title, &b.WorkspaceID, &b.CreatedAt); err != nil {
			return nil, err
		}
		boards = append(boards, b)
	}
	return boards, rows.Err()
}

//#endregion

// #region Get Board By Id
// GetBoardByID returns an empty Board both when the board doesn't exist and
// when userID isn't a member of its workspace, so callers can't tell the two
// apart. Any role can read.
func (s *PostgresStore) GetBoardByID(ctx context.Context, id, userID string) (models.Board, error) {
	// 1. Fetch Board
	var b models.Board
	query := `
		SELECT b.id, b.title, b.workspace_id, b.created_at
		FROM boards b
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE b.id = $1 AND m.user_id = $2`
	err := s.db.QueryRowContext(ctx, query, id, userID).Scan(&b.ID, &b.Title, &b.WorkspaceID, &b.CreatedAt)
	if err == sql.ErrNoRows {
		return models.Board{}, nil
	}
	if err != nil {
		return models.Board{}, err
	}

	// 2. Load nested Columns with Cards
	cols, err := s.GetColumnsWithCards(ctx, b.ID, userID)
	if err != nil {
		return models.Board{}, err
	}
	b.Columns = cols

	return b, nil
}

//#endregion

// #region Update Board
// UpdateBoard and DeleteBoard need at least the editor role in the board's
// workspace: ErrNotFound for non-members, ErrForbidden for viewers.
func (s *PostgresStore) UpdateBoard(ctx context.Context, board models.Board, userID string) (bool, error) {
	if err := requireBoardRole(ctx, s.db, board.ID, userID, "editor"); err != nil {
		return false, err
	}

	query := `UPDATE boards SET title = $1 WHERE id = $2`
	res, err := s.db.ExecContext(ctx, query, board.Title, board.ID)
	if err != nil {
		return false, err
	}

	rows, err := res.RowsAffected()
	return rows > 0, err
}

func (s *PostgresStore) DeleteBoard(ctx context.Context, id, userID string) (bool, error) {
	if err := requireBoardRole(ctx, s.db, id, userID, "editor"); err != nil {
		return false, err
	}

	query := `DELETE FROM boards WHERE id = $1`
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}

//#endregion
