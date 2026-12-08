package store

import (
	"context"
	"database/sql"
	"kanban/internal/models"
)

// #region Save Column
// SaveColumn needs at least the editor role in the board's workspace:
// ErrNotFound if the board is missing or userID isn't a member, ErrForbidden
// for a viewer.
func (s *PostgresStore) SaveColumn(ctx context.Context, col models.Column, userID string) (bool, error) {
	if err := requireBoardRole(ctx, s.db, col.BoardID, userID, "editor"); err != nil {
		return false, err
	}

	query := `INSERT INTO columns (id, board_id, title, position) VALUES ($1, $2, $3, $4)`
	res, err := s.db.ExecContext(ctx, query, col.ID, col.BoardID, col.Title, col.Position)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}

//#endregion

// #region Get Columns With Cards
func (s *PostgresStore) GetColumnsWithCards(ctx context.Context, boardID, userID string) ([]models.Column, error) {
	// GetColumnsWithCards performs a two-step load to construct the full board hierarchy

	// 1. Fetch the board's columns, only if userID is a member of its workspace
	colQuery := `
		SELECT c.id, c.board_id, c.title, c.position
		FROM columns c
		JOIN boards b ON b.id = c.board_id
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE c.board_id = $1 AND m.user_id = $2
		ORDER BY c.position ASC`
	colRows, err := s.db.QueryContext(ctx, colQuery, boardID, userID)
	if err != nil {
		return nil, err
	}
	defer colRows.Close()

	var columns []models.Column
	colMap := make(map[string]int)

	for colRows.Next() {
		var c models.Column
		c.Cards = []models.Card{}
		if err := colRows.Scan(&c.ID, &c.BoardID, &c.Title, &c.Position); err != nil {
			return nil, err
		}
		colMap[c.ID] = len(columns)
		columns = append(columns, c)
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	if len(columns) == 0 {
		return []models.Column{}, nil
	}

	// 2. Fetch only this board's cards (not every card in the database, #9).
	// Step 1 already checked userID is a member.
	cardQuery := `
		SELECT ca.id, ca.column_id, ca.title, ca.description, ca."order", ca.version
		FROM cards ca
		JOIN columns col ON col.id = ca.column_id
		WHERE col.board_id = $1
		ORDER BY ca."order" ASC`
	cardRows, err := s.db.QueryContext(ctx, cardQuery, boardID)
	if err != nil {
		return nil, err
	}
	defer cardRows.Close()

	for cardRows.Next() {
		var card models.Card
		if err := cardRows.Scan(&card.ID, &card.ColumnID, &card.Title, &card.Description, &card.Order, &card.Version); err != nil {
			return nil, err
		}
		if idx, exists := colMap[card.ColumnID]; exists {
			columns[idx].Cards = append(columns[idx].Cards, card)
		}
	}

	return columns, cardRows.Err()
}

//#endregion

// #region Get Column By Id
// GetColumnByID returns an empty Column if it doesn't exist or userID isn't a
// member of its board's workspace. Any role can read.
func (s *PostgresStore) GetColumnByID(ctx context.Context, id, userID string) (models.Column, error) {
	query := `
		SELECT c.id, c.board_id, c.title, c.position, c.created_at
		FROM columns c
		JOIN boards b ON b.id = c.board_id
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE c.id = $1 AND m.user_id = $2`
	var c models.Column
	err := s.db.QueryRowContext(ctx, query, id, userID).Scan(&c.ID, &c.BoardID, &c.Title, &c.Position, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return models.Column{}, nil
	}
	if err != nil {
		return models.Column{}, err
	}
	return c, nil
}

//#endregion

// #region Update Column
// UpdateColumn and DeleteColumn need at least the editor role.
func (s *PostgresStore) UpdateColumn(ctx context.Context, col models.Column, userID string) (bool, error) {
	if err := requireColumnRole(ctx, s.db, col.ID, userID, "editor"); err != nil {
		return false, err
	}

	query := `UPDATE columns SET title = $1, position = $2 WHERE id = $3`
	res, err := s.db.ExecContext(ctx, query, col.Title, col.Position, col.ID)
	if err != nil {
		return false, err
	}

	rows, err := res.RowsAffected()
	return rows > 0, err
}

//#endregion

// #region Delete Column
func (s *PostgresStore) DeleteColumn(ctx context.Context, id, userID string) (bool, error) {
	if err := requireColumnRole(ctx, s.db, id, userID, "editor"); err != nil {
		return false, err
	}

	query := `DELETE FROM columns WHERE id = $1`
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}

//#endregion
