package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"kanban/internal/models"
)

// SaveCard needs at least the editor role in the column's workspace:
// ErrNotFound if the column is missing or userID isn't a member, ErrForbidden
// for a viewer.
func (s *PostgresStore) SaveCard(ctx context.Context, card models.Card, userID string) (bool, error) {
	if err := requireColumnRole(ctx, s.db, card.ColumnID, userID, "editor"); err != nil {
		return false, err
	}

	query := `INSERT INTO cards (id, column_id, title, description, "order") VALUES ($1, $2, $3, $4, $5)`
	res, err := s.db.ExecContext(ctx, query, card.ID, card.ColumnID, card.Title, card.Description, card.Order)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}

// #region Get Cards
// GetCards lists the cards on every board userID can read.
func (s *PostgresStore) GetCards(ctx context.Context, userID string) ([]models.Card, error) {

	query := `
		SELECT ca.id, ca.column_id, ca.title, ca.description, ca."order", ca.version
		FROM cards ca
		JOIN columns col ON col.id = ca.column_id
		JOIN boards b ON b.id = col.board_id
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE m.user_id = $1`

	rows, err := s.db.QueryContext(ctx, query, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close() // release the network connection back to the pool. Defer executes just before the method returns.

	cards := []models.Card{} // for less verbose mapping, consider sqlx - helpers for mapping SQL results into Go structs, sqlc - generates go code from SQL, ORM - generates SQL from go code

	for rows.Next() {
		var c models.Card

		if err := rows.Scan(&c.ID, &c.ColumnID, &c.Title, &c.Description, &c.Order, &c.Version); err != nil {
			return nil, err
		}

		cards = append(cards, c)
	}

	if err := rows.Err(); err != nil { // After iteration has stopped, check for streaming/network errors that occurred during iteration
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return cards, nil // when to return more than just nil - when the database generates data during the insert that your application needs to know (e.g., auto-incrementing IDs or default timestamps)
}

//#endregion

// #region Get Card By Id
// GetCardByID returns an empty Card if it doesn't exist or userID isn't a
// member of its workspace. Any role can read.
func (s *PostgresStore) GetCardByID(ctx context.Context, id, userID string) (models.Card, error) {

	query := `
		SELECT ca.id, ca.column_id, ca.title, ca.description, ca."order", ca.version
		FROM cards ca
		JOIN columns col ON col.id = ca.column_id
		JOIN boards b ON b.id = col.board_id
		JOIN workspace_members m ON m.workspace_id = b.workspace_id
		WHERE ca.id = $1 AND m.user_id = $2`

	var c models.Card

	err := s.db.QueryRowContext(ctx, query, id, userID).Scan(&c.ID, &c.ColumnID, &c.Title, &c.Description, &c.Order, &c.Version)

	if err == sql.ErrNoRows { // query ran successfully, but there wasn't a card matching what I asked for.
		return models.Card{}, nil // return empty card to signal not found
	}

	if err != nil {
		return models.Card{}, err
	}

	return c, nil
}

//#endregion

// #region Update Card
// UpdateCard needs at least the editor role for the card and for the column
// it's saved into: ErrNotFound / ErrForbidden for the card, ErrColumnNotFound
// / ErrForbidden for the column. It also only updates if updated.Version is
// still the card's version (optimistic concurrency), and bumps the version;
// if someone changed the card first, it returns ErrVersionConflict.
func (s *PostgresStore) UpdateCard(ctx context.Context, id string, updated models.Card, userID string) (bool, error) {
	if err := requireCardRole(ctx, s.db, id, userID, "editor"); err != nil {
		return false, err
	}
	err := requireColumnRole(ctx, s.db, updated.ColumnID, userID, "editor")
	if errors.Is(err, ErrNotFound) {
		return false, ErrColumnNotFound
	}
	if err != nil {
		return false, err
	}

	query := `
		UPDATE cards
		SET column_id = $1, title = $2, description = $3, "order" = $4, version = version + 1
		WHERE id = $5 AND version = $6`
	result, err := s.db.ExecContext(ctx, query, updated.ColumnID, updated.Title, updated.Description, updated.Order, id, updated.Version)

	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return false, err
	}
	if rowsAffected > 0 {
		return true, nil
	}

	// No row matched. If the card is still there but its version has moved
	// on, someone saved first; otherwise it was deleted in the meantime.
	current, err := s.GetCardByID(ctx, id, userID)
	if err != nil {
		return false, err
	}
	if current.ID != "" && current.Version != updated.Version {
		return false, ErrVersionConflict
	}
	return false, nil
}

// MoveCard changes a card's column and records the move atomically. It needs
// at least the editor role for the card and the destination column. It
// returns false if the card is missing or userID isn't a member,
// ErrColumnNotFound if the destination column is, and ErrForbidden for a viewer.
func (s *PostgresStore) MoveCard(ctx context.Context, id, columnID, userID string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	// Lock the card on its own. With a join in this query, a move that waited
	// for the lock would recheck the card's new column against the old joined
	// column, match nothing and report "not found" (#8).
	var fromColumnID string
	err = tx.QueryRowContext(ctx, `SELECT column_id FROM cards WHERE id = $1 FOR UPDATE`, id).Scan(&fromColumnID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// Now the card is locked, check userID's role on it, through the column it
	// is in. On tx, not s.db: part of this transaction, on its connection.
	err = requireColumnRole(ctx, tx, fromColumnID, userID, "editor")
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err // ErrForbidden, or a database error
	}
	// Already there: nothing to change or record. The deferred Rollback ends
	// the transaction.
	if fromColumnID == columnID {
		return true, nil
	}

	err = requireColumnRole(ctx, tx, columnID, userID, "editor")
	if errors.Is(err, ErrNotFound) {
		return false, ErrColumnNotFound
	}
	if err != nil {
		return false, err
	}
	// Bump the version too, so an edit form opened before this move gets a
	// conflict instead of saving the old column back.
	if _, err := tx.ExecContext(ctx, `UPDATE cards SET column_id = $1, version = version + 1 WHERE id = $2`, columnID, id); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO card_movements (card_id, from_column_id, to_column_id) VALUES ($1, $2, $3)`, id, fromColumnID, columnID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

//#endregion

// #region Delete Card
// DeleteCard needs at least the editor role.
func (s *PostgresStore) DeleteCard(ctx context.Context, id, userID string) (bool, error) {
	if err := requireCardRole(ctx, s.db, id, userID, "editor"); err != nil {
		return false, err
	}

	query := `DELETE FROM cards WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)

	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

//#endregion

// #region Get Card Movements
func (s *PostgresStore) GetCardMovements(ctx context.Context, cardID, userID string) ([]models.CardMovement, error) {
	if err := requireCardRole(ctx, s.db, cardID, userID, "viewer"); err != nil {
		return nil, err
	}

	query :=
		`SELECT mo.id, mo.card_id, mo.from_column_id, mo.to_column_id, mo.moved_at
		 FROM card_movements mo
		 WHERE mo.card_id = $1
		 ORDER BY mo.moved_at`

	rows, err := s.db.QueryContext(ctx, query, cardID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	cardMovements := []models.CardMovement{}

	for rows.Next() {
		var m models.CardMovement

		if err := rows.Scan(&m.ID, &m.CardID, &m.FromColumnID, &m.ToColumnID, &m.MovedAt); err != nil {
			return nil, err
		}

		cardMovements = append(cardMovements, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return cardMovements, nil
}

//#endregion
