package store

import (
	"context"
	"database/sql"
	"kanban/internal/models"
	"time"
)

// #region Save User
// SaveUser writes three rows in one transaction: the user, their personal
// workspace, and their owner membership of it. If any insert fails, none
// are kept, so a user never exists without a workspace.
func (s *PostgresStore) SaveUser(ctx context.Context, user models.User) (time.Time, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback()

	var createdAt time.Time
	err = tx.QueryRowContext(ctx,
		`INSERT INTO users (id, name, email, password_hash) VALUES ($1, $2, $3, $4) RETURNING created_at`,
		user.ID, user.Name, user.Email, user.PasswordHash).Scan(&createdAt)
	if isUniqueViolation(err) {
		return time.Time{}, ErrEmailTaken
	}
	if err != nil {
		return time.Time{}, err
	}

	// Postgres picks the workspace's id; RETURNING hands it back for the membership.
	var workspaceID string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO workspaces (id, name) VALUES (gen_random_uuid(), $1) RETURNING id`,
		user.Name+"'s workspace").Scan(&workspaceID)
	if err != nil {
		return time.Time{}, err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO workspace_members (workspace_id, user_id, role) VALUES ($1, $2, 'owner')`,
		workspaceID, user.ID)
	if err != nil {
		return time.Time{}, err
	}

	if err := tx.Commit(); err != nil {
		return time.Time{}, err
	}
	return createdAt, nil
}

//#endregion

// #region Get Users
func (s *PostgresStore) GetUsers(ctx context.Context) ([]models.User, error) {
	query := `SELECT id, name, email, created_at FROM users ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

//#endregion

// #region Get User By Id
func (s *PostgresStore) GetUserByID(ctx context.Context, id string) (models.User, error) {
	var u models.User
	query := `SELECT id, name, email, created_at FROM users WHERE id = $1`
	err := s.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return models.User{}, nil
	}
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

//#endregion

// #region Get User By Email
// GetUserByEmail is for login, so unlike the other reads it also loads the password hash.
func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	var u models.User
	query := `SELECT id, name, email, password_hash, created_at FROM users WHERE email = $1`
	err := s.db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return models.User{}, nil
	}
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

//#endregion

// #region Update User
func (s *PostgresStore) UpdateUser(ctx context.Context, user models.User) (bool, error) {
	query := `UPDATE users SET name = $1, email = $2 WHERE id = $3`
	res, err := s.db.ExecContext(ctx, query, user.Name, user.Email, user.ID)
	if isUniqueViolation(err) {
		return false, ErrEmailTaken
	}
	if err != nil {
		return false, err
	}

	rows, err := res.RowsAffected()
	return rows > 0, err
}

//#endregion

// #region Delete User
func (s *PostgresStore) DeleteUser(ctx context.Context, id string) (bool, error) {
	query := `DELETE FROM users WHERE id = $1`
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}

//#endregion
