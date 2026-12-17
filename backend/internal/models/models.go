package models

import "time"

// #region Board
type Board struct {
	ID    string `json:"id" validate:"required,uuid"`
	Title string `json:"title" validate:"required,min=3,max=100"`
	// WorkspaceID is the workspace the board belongs to. Creating a board
	// needs at least the editor role in it.
	WorkspaceID string    `json:"workspace_id" validate:"required,uuid"`
	Columns     []Column  `json:"columns" validate:"dive"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

//#endregion

// #region Column
type Column struct {
	ID        string    `json:"id" validate:"required,uuid"`
	BoardID   string    `json:"board_id" validate:"required,uuid"`
	Title     string    `json:"title" validate:"required,min=1,max=100"`
	Position  int       `json:"position" validate:"gte=0"`
	Cards     []Card    `json:"cards,omitempty" validate:"dive"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

//#endregion

// #region Card
type Card struct {
	ID          string `json:"id" validate:"required,uuid"`
	ColumnID    string `json:"column_id" validate:"required,uuid"`
	Title       string `json:"title" validate:"required,min=1,max=150"`
	Description string `json:"description" validate:"max=1000"`
	Order       int    `json:"order" validate:"gte=0"`
	Version     int    `json:"version"` // bumped on every change; PUT must send the version it read
}

//#endregion

// #region Workspace
// Workspace is one of the logged-in user's workspaces, with their role in it.
type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"` // the caller's role: "owner", "editor" or "viewer"
}

//#endregion

// #region Member
// Member is one person in a workspace, with their role there.
type Member struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

//#endregion

// #region User
type User struct {
	ID        string    `json:"id" validate:"required,uuid"`
	Name      string    `json:"name" validate:"required,min=1,max=100"`
	Email     string    `json:"email" validate:"required,email,max=254"`
	CreatedAt time.Time `json:"created_at,omitempty"`

	// PasswordHash is never sent to or read from clients: "-" tells encoding/json to skip it.
	PasswordHash string `json:"-"`
}

//#endregion

// #region Card Movement
type CardMovement struct {
	ID           int64     `json:"id"`
	CardID       string    `json:"card_id"`
	FromColumnID string    `json:"from_column_id"`
	ToColumnID   string    `json:"to_column_id"`
	MovedAt      time.Time `json:"moved_at"`
}

//#endregion
