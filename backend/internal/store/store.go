package store

import (
	"context"
	"errors"
	"kanban/internal/models"
	"time"
)

// ErrEmailTaken is returned when a user is saved with an email that already belongs to another user.
var ErrEmailTaken = errors.New("email already in use")

// ErrBoardExists is returned when a board is saved with an ID that is already in use.
var ErrBoardExists = errors.New("board already exists")

// ErrColumnNotFound is returned when a card is moved to a column that doesn't
// exist or belongs to another user.
var ErrColumnNotFound = errors.New("column not found")

// ErrNotFound is returned when something doesn't exist, or the caller isn't a
// member of its workspace. The two look the same, so non-members can't learn
// that it exists (404).
var ErrNotFound = errors.New("not found")

// ErrForbidden is returned when the caller is a member of the workspace, but
// their role can't do this, e.g. a viewer creating a board (403).
var ErrForbidden = errors.New("forbidden")

// ErrUserNotFound is returned when an invite's email doesn't belong to any user.
var ErrUserNotFound = errors.New("user not found")

// ErrMemberExists is returned when inviting someone who is already a member.
var ErrMemberExists = errors.New("already a member")

// ErrMemberNotFound is returned when changing or removing someone who isn't
// a member of the workspace.
var ErrMemberNotFound = errors.New("member not found")

// ErrLastOwner is returned when a change would leave a workspace with no owner.
var ErrLastOwner = errors.New("workspace needs an owner")

// ErrVersionConflict is returned when a card is updated with a version that
// isn't its current one: someone else changed it since it was read.
var ErrVersionConflict = errors.New("card version conflict")

type Store interface {
	//#region Card Operations
	SaveCard(ctx context.Context, card models.Card, userID string) (bool, error)
	GetCards(ctx context.Context, userID string) ([]models.Card, error)
	GetCardByID(ctx context.Context, id, userID string) (models.Card, error)
	UpdateCard(ctx context.Context, id string, updated models.Card, userID string) (bool, error)
	MoveCard(ctx context.Context, id, columnID, userID string) (bool, error)
	DeleteCard(ctx context.Context, id, userID string) (bool, error)
	GetCardMovements(ctx context.Context, cardID, userID string) ([]models.CardMovement, error)
	//#endregion

	//#region Column Operations
	SaveColumn(ctx context.Context, col models.Column, userID string) (bool, error)
	GetColumnsWithCards(ctx context.Context, boardID, userID string) ([]models.Column, error)
	GetColumnByID(ctx context.Context, id, userID string) (models.Column, error)
	UpdateColumn(ctx context.Context, col models.Column, userID string) (bool, error)
	DeleteColumn(ctx context.Context, id, userID string) (bool, error)
	//#endregion

	//#region Board operations
	SaveBoard(ctx context.Context, board models.Board, userID string) (time.Time, error)
	GetBoards(ctx context.Context, userID string) ([]models.Board, error)
	GetBoardByID(ctx context.Context, id, userID string) (models.Board, error)
	UpdateBoard(ctx context.Context, board models.Board, userID string) (bool, error)
	DeleteBoard(ctx context.Context, id, userID string) (bool, error)
	//#endregion

	//#region User operations
	SaveUser(ctx context.Context, user models.User) (time.Time, error)
	GetUsers(ctx context.Context) ([]models.User, error)
	GetUserByID(ctx context.Context, id string) (models.User, error)
	UpdateUser(ctx context.Context, user models.User) (bool, error)
	DeleteUser(ctx context.Context, id string) (bool, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
	//#endregion

	//#region Workspace operations
	GetWorkspaces(ctx context.Context, userID string) ([]models.Workspace, error)
	GetMembers(ctx context.Context, workspaceID, userID string) ([]models.Member, error)
	AddMember(ctx context.Context, workspaceID, email, role, userID string) (models.Member, error)
	UpdateMemberRole(ctx context.Context, workspaceID, memberID, role, userID string) error
	RemoveMember(ctx context.Context, workspaceID, memberID, userID string) error
	//#endregion

	//#region Session operations
	CreateSession(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error
	GetSessionUser(ctx context.Context, tokenHash string) (models.User, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	//#endregion
}
