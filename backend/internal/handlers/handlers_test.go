package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kanban/internal/models"
	"kanban/internal/store"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

// #region Fake Store and Helpers
// testStore overrides only the operations exercised by a test. Embedding the
// interface keeps the fake focused; an unexpected store call will still fail
// immediately with a nil-interface panic.
type testStore struct {
	store.Store
	saveBoard        func(board models.Board, userID string) error
	getBoard         func(id, ownerID string) (models.Board, error)
	getColumns       func(boardID, ownerID string) ([]models.Column, error)
	moveCard         func(id, columnID, ownerID string) (bool, error)
	getCardMovements func(cardID, userID string) ([]models.CardMovement, error)

	saveUser   func(models.User) error
	getUser    func(string) (models.User, error)
	updateUser func(models.User) (bool, error)

	getUserByEmail func(string) (models.User, error)
	createSession  func(tokenHash, userID string) error
	getSessionUser func(tokenHash string) (models.User, error)
	deleteSession  func(tokenHash string) error

	updateBoard func(board models.Board, userID string) (bool, error)
	deleteBoard func(id, userID string) (bool, error)

	saveCard   func(card models.Card, ownerID string) (bool, error)
	updateCard func(id string, card models.Card, ownerID string) (bool, error)
	getCard    func(id, ownerID string) (models.Card, error)

	saveColumn   func(col models.Column, ownerID string) (bool, error)
	getColumn    func(id, ownerID string) (models.Column, error)
	updateColumn func(col models.Column, ownerID string) (bool, error)
}

func (s testStore) SaveCard(_ context.Context, card models.Card, ownerID string) (bool, error) {
	return s.saveCard(card, ownerID)
}

func (s testStore) UpdateCard(_ context.Context, id string, card models.Card, ownerID string) (bool, error) {
	return s.updateCard(id, card, ownerID)
}

func (s testStore) GetCardByID(_ context.Context, id, ownerID string) (models.Card, error) {
	return s.getCard(id, ownerID)
}

func (s testStore) SaveColumn(_ context.Context, col models.Column, ownerID string) (bool, error) {
	return s.saveColumn(col, ownerID)
}

func (s testStore) GetColumnByID(_ context.Context, id, ownerID string) (models.Column, error) {
	return s.getColumn(id, ownerID)
}

func (s testStore) UpdateColumn(_ context.Context, col models.Column, ownerID string) (bool, error) {
	return s.updateColumn(col, ownerID)
}

func (s testStore) UpdateBoard(_ context.Context, board models.Board, userID string) (bool, error) {
	return s.updateBoard(board, userID)
}

func (s testStore) DeleteBoard(_ context.Context, id, userID string) (bool, error) {
	return s.deleteBoard(id, userID)
}

// testUser is the logged-in user for handlers behind RequireAuth.
var testUser = models.User{ID: "9a1b2c3d-0000-4000-8000-000000000001", Name: "Ada", Email: "ada@example.com"}

// asUser returns a copy of r whose context holds testUser, as RequireAuth would.
func asUser(r *http.Request) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), userKey, testUser))
}

func (s testStore) DeleteSession(_ context.Context, tokenHash string) error {
	return s.deleteSession(tokenHash)
}

func (s testStore) GetSessionUser(_ context.Context, tokenHash string) (models.User, error) {
	return s.getSessionUser(tokenHash)
}

func (s testStore) GetUserByEmail(_ context.Context, email string) (models.User, error) {
	return s.getUserByEmail(email)
}

func (s testStore) CreateSession(_ context.Context, tokenHash, userID string, _ time.Time) error {
	return s.createSession(tokenHash, userID)
}

func (s testStore) SaveUser(_ context.Context, user models.User) (time.Time, error) {
	return testCreatedAt, s.saveUser(user)
}

func (s testStore) GetUserByID(_ context.Context, id string) (models.User, error) {
	return s.getUser(id)
}

func (s testStore) UpdateUser(_ context.Context, user models.User) (bool, error) {
	return s.updateUser(user)
}

func (s testStore) SaveBoard(_ context.Context, board models.Board, userID string) (time.Time, error) {
	return testCreatedAt, s.saveBoard(board, userID)
}

// testCreatedAt stands in for the timestamp the database assigns on insert.
var testCreatedAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func (s testStore) GetBoardByID(_ context.Context, id, ownerID string) (models.Board, error) {
	return s.getBoard(id, ownerID)
}

func (s testStore) GetColumnsWithCards(_ context.Context, boardID, ownerID string) ([]models.Column, error) {
	return s.getColumns(boardID, ownerID)
}

func (s testStore) GetCardMovements(_ context.Context, cardID, userID string) ([]models.CardMovement, error) {
	return s.getCardMovements(cardID, userID)
}

func (s testStore) MoveCard(_ context.Context, id, columnID, ownerID string) (bool, error) {
	return s.moveCard(id, columnID, ownerID)
}

func testValidator() *validator.Validate {
	return validator.New()
}

// #endregion

// #region Create Board
func TestCreateBoard(t *testing.T) {
	t.Run("creates a valid board", func(t *testing.T) {
		called := false
		handler := BoardHandler{
			Store: testStore{saveBoard: func(board models.Board, _ string) error {
				called = true
				if board.Title != "Sprint planning" {
					t.Fatalf("saved title = %q, want Sprint planning", board.Title)
				}
				return nil
			}},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/boards", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","workspace_id":"6b057c00-017a-4916-913d-c6e521930e89","title":"Sprint planning","columns":[]}`))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		if response.Code != 201 || !called {
			t.Fatalf("status = %d, store called = %v; want 201 and true", response.Code, called)
		}
		if got := response.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}
		var created models.Board
		if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if !created.CreatedAt.Equal(testCreatedAt) {
			t.Errorf("created_at = %v, want %v", created.CreatedAt, testCreatedAt)
		}
	})

	t.Run("rejects invalid JSON", func(t *testing.T) {
		handler := BoardHandler{Store: testStore{}, Validate: testValidator()}
		request := httptest.NewRequest("POST", "/boards", strings.NewReader("{"))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		assertError(t, response, 400, codeInvalidJSON)
	})

	t.Run("rejects invalid board fields", func(t *testing.T) {
		called := false
		handler := BoardHandler{
			Store:    testStore{saveBoard: func(models.Board, string) error { called = true; return nil }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/boards", strings.NewReader(`{"id":"not-a-uuid","title":"x"}`))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		if called {
			t.Fatal("store was called for an invalid board")
		}
		assertError(t, response, 400, codeValidationFailed)
	})

	t.Run("returns conflict when the board ID already exists", func(t *testing.T) {
		handler := BoardHandler{
			Store:    testStore{saveBoard: func(models.Board, string) error { return store.ErrBoardExists }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/boards", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","workspace_id":"6b057c00-017a-4916-913d-c6e521930e89","title":"Sprint planning"}`))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		assertError(t, response, 409, codeBoardExists)
	})

	t.Run("returns 404 when the caller isn't a member of the workspace", func(t *testing.T) {
		handler := BoardHandler{
			Store:    testStore{saveBoard: func(models.Board, string) error { return store.ErrNotFound }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/boards", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","workspace_id":"6b057c00-017a-4916-913d-c6e521930e89","title":"Sprint planning"}`))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		assertError(t, response, 404, codeWorkspaceNotFound)
	})

	t.Run("returns 403 when the caller's role is too low", func(t *testing.T) {
		handler := BoardHandler{
			Store:    testStore{saveBoard: func(models.Board, string) error { return store.ErrForbidden }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/boards", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","workspace_id":"6b057c00-017a-4916-913d-c6e521930e89","title":"Sprint planning"}`))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		assertError(t, response, 403, codeForbidden)
	})

	t.Run("returns an internal error when persistence fails", func(t *testing.T) {
		handler := BoardHandler{
			Store:    testStore{saveBoard: func(models.Board, string) error { return errors.New("database unavailable") }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/boards", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","workspace_id":"6b057c00-017a-4916-913d-c6e521930e89","title":"Sprint planning"}`))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		if strings.Contains(response.Body.String(), "database unavailable") {
			t.Fatalf("response leaked internal error: %s", response.Body.String())
		}
		assertError(t, response, 500, codeInternalError)
	})
}

// #endregion

// #region Get Board
func TestGetBoard(t *testing.T) {
	handler := BoardHandler{
		Store: testStore{getBoard: func(id, ownerID string) (models.Board, error) {
			if id != "board-id" || ownerID != testUser.ID {
				t.Fatalf("requested id = %q, owner = %q; want board-id and the logged-in user", id, ownerID)
			}
			return models.Board{}, nil // "not found" and "not yours" look the same
		}},
		Validate: testValidator(),
	}
	request := httptest.NewRequest("GET", "/boards/board-id", nil)
	request.SetPathValue("id", "board-id")
	response := httptest.NewRecorder()

	handler.GetBoard(response, asUser(request))

	assertError(t, response, 404, codeBoardNotFound)
}

// #endregion

// #region List Columns Requires Board ID
func TestListColumnsRequiresBoardID(t *testing.T) {
	handler := ColumnHandler{Store: testStore{}, Validate: testValidator()}
	request := httptest.NewRequest("GET", "/columns", nil)
	response := httptest.NewRecorder()

	handler.ListColumns(response, asUser(request))

	assertError(t, response, 400, codeBoardIDRequired)
}

// #endregion

// #region Move Card
func TestMoveCard(t *testing.T) {
	t.Run("moves a card", func(t *testing.T) {
		called := false
		handler := CardHandler{
			Store: testStore{moveCard: func(id, columnID, ownerID string) (bool, error) {
				called = true
				if id != "card-id" || columnID != "a5fc3aed-6138-4e57-a8ec-3059d343eb83" || ownerID != testUser.ID {
					t.Fatalf("move arguments = (%q, %q, %q), unexpected", id, columnID, ownerID)
				}
				return true, nil
			}},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/cards/card-id/move", strings.NewReader(`{"column_id":"a5fc3aed-6138-4e57-a8ec-3059d343eb83"}`))
		request.SetPathValue("id", "card-id")
		response := httptest.NewRecorder()

		handler.MoveCard(response, asUser(request))

		if response.Code != 204 || !called {
			t.Fatalf("status = %d, store called = %v; want 204 and true", response.Code, called)
		}
	})

	t.Run("rejects an invalid destination column", func(t *testing.T) {
		called := false
		handler := CardHandler{
			Store:    testStore{moveCard: func(string, string, string) (bool, error) { called = true; return true, nil }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/cards/card-id/move", strings.NewReader(`{"column_id":"invalid"}`))
		request.SetPathValue("id", "card-id")
		response := httptest.NewRecorder()

		handler.MoveCard(response, asUser(request))

		if called {
			t.Fatal("store was called for an invalid destination column")
		}
		assertError(t, response, 400, codeValidationFailed)
	})

	t.Run("returns not found when the card does not exist", func(t *testing.T) {
		handler := CardHandler{
			Store:    testStore{moveCard: func(string, string, string) (bool, error) { return false, nil }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/cards/card-id/move", strings.NewReader(`{"column_id":"a5fc3aed-6138-4e57-a8ec-3059d343eb83"}`))
		request.SetPathValue("id", "card-id")
		response := httptest.NewRecorder()

		handler.MoveCard(response, asUser(request))

		assertError(t, response, 404, codeCardNotFound)
	})

	t.Run("returns column not found when the destination isn't the user's", func(t *testing.T) {
		handler := CardHandler{
			Store:    testStore{moveCard: func(string, string, string) (bool, error) { return false, store.ErrColumnNotFound }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/cards/card-id/move", strings.NewReader(`{"column_id":"a5fc3aed-6138-4e57-a8ec-3059d343eb83"}`))
		request.SetPathValue("id", "card-id")
		response := httptest.NewRecorder()

		handler.MoveCard(response, asUser(request))

		assertError(t, response, 404, codeColumnNotFound)
	})

	t.Run("returns 403 for a viewer", func(t *testing.T) {
		handler := CardHandler{
			Store:    testStore{moveCard: func(string, string, string) (bool, error) { return false, store.ErrForbidden }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/cards/c1/move", strings.NewReader(`{"column_id":"7d1e2f3a-0000-4000-8000-0000000000c1"}`))
		request.SetPathValue("id", "c1")
		response := httptest.NewRecorder()

		handler.MoveCard(response, asUser(request))

		assertError(t, response, 403, codeForbidden)
	})
}

// #endregion

// #region Get Card Movements
func TestGetCardMovements(t *testing.T) {
	t.Run("returns the card's movements", func(t *testing.T) {
		handler := CardHandler{
			Store: testStore{getCardMovements: func(cardID, userID string) ([]models.CardMovement, error) {
				if cardID != "card-id" {
					t.Fatalf("cardID = %q, want %q", cardID, "card-id")
				}
				if userID != testUser.ID {
					t.Fatalf("userID = %q, want %q", userID, testUser.ID)
				}

				return []models.CardMovement{
					{ID: 1, CardID: "card-id", FromColumnID: "todo-id", ToColumnID: "done-id"},
				}, nil
			}},
		}

		request := httptest.NewRequest("GET", "/cards/card-id/movements", nil)
		request.SetPathValue("id", "card-id")
		response := httptest.NewRecorder()

		handler.GetCardMovements(response, asUser(request))

		if response.Code != 200 {
			t.Fatalf("status = %d, want 200", response.Code)
		}
		if !strings.Contains(response.Body.String(), "done-id") {
			t.Fatalf("body = %s, want it to contain done-id", response.Body.String())
		}
	})

	t.Run("returns not found when the card doesn't exist", func(t *testing.T) {
		handler := CardHandler{
			Store: testStore{getCardMovements: func(string, string) ([]models.CardMovement, error) {
				return nil, store.ErrNotFound
			}},
		}

		request := httptest.NewRequest("GET", "/cards/card-id/movements", nil)
		request.SetPathValue("id", "card-id")
		response := httptest.NewRecorder()

		handler.GetCardMovements(response, asUser(request))

		assertError(t, response, 404, codeCardNotFound)
	})
}

// #endregion

// #region Update Card
func TestUpdateCard(t *testing.T) {
	const cardID = "c2ee0000-0000-4000-8000-000000000001"
	body := func(version int) string {
		return fmt.Sprintf(`{"id":%q,"column_id":"a5fc3aed-6138-4e57-a8ec-3059d343eb83","title":"Fix bug","order":0,"version":%d}`, cardID, version)
	}
	put := func(handler CardHandler, version int) *httptest.ResponseRecorder {
		request := httptest.NewRequest("PUT", "/cards/"+cardID, strings.NewReader(body(version)))
		request.SetPathValue("id", cardID)
		response := httptest.NewRecorder()
		handler.UpdateCard(response, asUser(request))
		return response
	}

	t.Run("saves with the version it read", func(t *testing.T) {
		handler := CardHandler{
			Store: testStore{
				updateCard: func(_ string, card models.Card, _ string) (bool, error) {
					if card.Version != 3 {
						t.Fatalf("store got version %d, want 3", card.Version)
					}
					return true, nil
				},
				getCard: func(string, string) (models.Card, error) {
					return models.Card{ID: cardID, Title: "Fix bug", Version: 4}, nil
				},
			},
			Validate: testValidator(),
		}

		response := put(handler, 3)

		if response.Code != 200 || !strings.Contains(response.Body.String(), `"version":4`) {
			t.Fatalf("status = %d, body = %s; want 200 with the new version 4", response.Code, response.Body)
		}
	})

	t.Run("returns 409 when someone else saved first", func(t *testing.T) {
		handler := CardHandler{
			Store:    testStore{updateCard: func(string, models.Card, string) (bool, error) { return false, store.ErrVersionConflict }},
			Validate: testValidator(),
		}

		assertError(t, put(handler, 3), 409, codeCardVersionConflict)
	})

	t.Run("returns 403 for a viewer", func(t *testing.T) {
		handler := CardHandler{
			Store:    testStore{updateCard: func(string, models.Card, string) (bool, error) { return false, store.ErrForbidden }},
			Validate: testValidator(),
		}

		assertError(t, put(handler, 3), 403, codeForbidden)
	})

	t.Run("rejects a save without a version", func(t *testing.T) {
		called := false
		handler := CardHandler{
			Store:    testStore{updateCard: func(string, models.Card, string) (bool, error) { called = true; return true, nil }},
			Validate: testValidator(),
		}

		response := put(handler, 0)

		if called {
			t.Fatal("store was called without a version")
		}
		assertError(t, response, 400, codeValidationFailed)
	})
}

// #endregion

// #region Create User
func TestCreateUser(t *testing.T) {
	t.Run("creates a valid user", func(t *testing.T) {
		called := false
		handler := UserHandler{
			Store: testStore{saveUser: func(user models.User) error {
				called = true
				if user.Email != "ada@example.com" {
					t.Fatalf("saved email = %q, want ada@example.com", user.Email)
				}
				if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("correct-horse")); err != nil {
					t.Fatalf("saved hash doesn't match the password: %v", err)
				}
				return nil
			}},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/users", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","name":"Ada","email":"ada@example.com","password":"correct-horse"}`))
		response := httptest.NewRecorder()

		handler.CreateUser(response, request)

		if response.Code != 201 || !called {
			t.Fatalf("status = %d, store called = %v; want 201 and true", response.Code, called)
		}
		if body := response.Body.String(); strings.Contains(body, "password") || strings.Contains(body, "$2a$") {
			t.Fatalf("response leaks the password or its hash: %s", body)
		}
		var created models.User
		if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if !created.CreatedAt.Equal(testCreatedAt) {
			t.Errorf("created_at = %v, want %v", created.CreatedAt, testCreatedAt)
		}
	})

	t.Run("rejects an invalid email", func(t *testing.T) {
		called := false
		handler := UserHandler{
			Store:    testStore{saveUser: func(models.User) error { called = true; return nil }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/users", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","name":"Ada","email":"not-an-email"}`))
		response := httptest.NewRecorder()

		handler.CreateUser(response, request)

		if called {
			t.Fatal("store was called for an invalid user")
		}
		assertError(t, response, 400, codeValidationFailed)
	})

	t.Run("returns conflict when the email is taken", func(t *testing.T) {
		handler := UserHandler{
			Store:    testStore{saveUser: func(models.User) error { return store.ErrEmailTaken }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/users", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","name":"Ada","email":"ada@example.com","password":"correct-horse"}`))
		response := httptest.NewRecorder()

		handler.CreateUser(response, request)

		assertError(t, response, 409, codeUserEmailTaken)
	})

	t.Run("rejects a password shorter than 8 characters", func(t *testing.T) {
		called := false
		handler := UserHandler{
			Store:    testStore{saveUser: func(models.User) error { called = true; return nil }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("POST", "/users", strings.NewReader(`{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","name":"Ada","email":"ada@example.com","password":"short"}`))
		response := httptest.NewRecorder()

		handler.CreateUser(response, request)

		if called {
			t.Fatal("store was called with a too-short password")
		}
		assertError(t, response, 400, codeValidationFailed)
	})
}

// #endregion

// #region Update User
func TestUpdateUser(t *testing.T) {
	existing := func(string) (models.User, error) {
		return models.User{ID: "user-id", Name: "Ada", Email: "ada@example.com"}, nil
	}

	t.Run("updates name and email", func(t *testing.T) {
		handler := UserHandler{
			Store: testStore{getUser: existing, updateUser: func(user models.User) (bool, error) {
				if user.ID != "user-id" || user.Name != "Ada Lovelace" || user.Email != "ada@lovelace.dev" {
					t.Fatalf("updated user = %+v, unexpected", user)
				}
				return true, nil
			}},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("PUT", "/users/user-id", strings.NewReader(`{"name":"Ada Lovelace","email":"ada@lovelace.dev"}`))
		request.SetPathValue("id", "user-id")
		response := httptest.NewRecorder()

		handler.UpdateUser(response, request)

		if response.Code != 200 {
			t.Fatalf("status = %d, want 200", response.Code)
		}
	})

	t.Run("returns not found for a missing user", func(t *testing.T) {
		handler := UserHandler{
			Store:    testStore{getUser: func(string) (models.User, error) { return models.User{}, nil }},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("PUT", "/users/user-id", strings.NewReader(`{"name":"Ada","email":"ada@example.com"}`))
		request.SetPathValue("id", "user-id")
		response := httptest.NewRecorder()

		handler.UpdateUser(response, request)

		assertError(t, response, 404, codeUserNotFound)
	})

	t.Run("returns conflict when the email is taken", func(t *testing.T) {
		handler := UserHandler{
			Store: testStore{getUser: existing, updateUser: func(models.User) (bool, error) {
				return false, store.ErrEmailTaken
			}},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("PUT", "/users/user-id", strings.NewReader(`{"name":"Ada","email":"taken@example.com"}`))
		request.SetPathValue("id", "user-id")
		response := httptest.NewRecorder()

		handler.UpdateUser(response, request)

		assertError(t, response, 409, codeUserEmailTaken)
	})
}

// #endregion

// #region Login
func TestLogin(t *testing.T) {
	const userID = "4c85d3f2-e917-4a3f-929a-11b02499a33f"
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-horse"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ada := models.User{ID: userID, Name: "Ada", Email: "ada@example.com", PasswordHash: string(hash)}

	login := func(store testStore, body string) *httptest.ResponseRecorder {
		handler := AuthHandler{Store: store, Validate: testValidator()}
		request := httptest.NewRequest("POST", "/login", strings.NewReader(body))
		response := httptest.NewRecorder()
		handler.Login(response, request)
		return response
	}

	t.Run("sets an HttpOnly session cookie and stores only its hash", func(t *testing.T) {
		var storedHash, storedUserID string
		response := login(testStore{
			getUserByEmail: func(string) (models.User, error) { return ada, nil },
			createSession: func(tokenHash, userID string) error {
				storedHash, storedUserID = tokenHash, userID
				return nil
			},
		}, `{"email":"ada@example.com","password":"correct-horse"}`)

		if response.Code != 200 {
			t.Fatalf("status = %d, want 200", response.Code)
		}
		cookies := response.Result().Cookies()
		if len(cookies) != 1 || cookies[0].Name != sessionCookieName {
			t.Fatalf("cookies = %v, want one %q cookie", cookies, sessionCookieName)
		}
		cookie := cookies[0]
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
			t.Errorf("cookie flags: HttpOnly=%v Secure=%v SameSite=%v; want true, true, Lax", cookie.HttpOnly, cookie.Secure, cookie.SameSite)
		}
		if storedHash == cookie.Value {
			t.Error("the store received the raw session token; it should only get the hash")
		}
		if storedHash != hashToken(cookie.Value) {
			t.Error("stored hash doesn't match the cookie's token")
		}
		if storedUserID != userID {
			t.Errorf("session user = %q, want %q", storedUserID, userID)
		}
		if strings.Contains(response.Body.String(), "$2a$") {
			t.Error("response leaks the password hash")
		}
	})

	t.Run("rejects a wrong password", func(t *testing.T) {
		response := login(testStore{
			getUserByEmail: func(string) (models.User, error) { return ada, nil },
			createSession: func(string, string) error {
				t.Fatal("session created for a wrong password")
				return nil
			},
		}, `{"email":"ada@example.com","password":"wrong-password"}`)

		assertError(t, response, 401, codeInvalidCredentials)
	})

	t.Run("rejects an unknown email with the same error", func(t *testing.T) {
		response := login(testStore{
			getUserByEmail: func(string) (models.User, error) { return models.User{}, nil },
		}, `{"email":"nobody@example.com","password":"correct-horse"}`)

		assertError(t, response, 401, codeInvalidCredentials)
	})
}

// #endregion

// #region RequireAuth
func TestRequireAuth(t *testing.T) {
	ada := models.User{ID: "4c85d3f2-e917-4a3f-929a-11b02499a33f", Name: "Ada", Email: "ada@example.com"}

	// next records whether it ran, and which user it found in the context.
	var nextCalled bool
	var gotUser models.User
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		gotUser, _ = userFromContext(r.Context())
	})

	run := func(store testStore, cookie *http.Cookie) *httptest.ResponseRecorder {
		nextCalled, gotUser = false, models.User{}
		handler := AuthHandler{Store: store}
		request := httptest.NewRequest("GET", "/me", nil)
		if cookie != nil {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.RequireAuth(next).ServeHTTP(response, request)
		return response
	}

	t.Run("rejects a request without a session cookie", func(t *testing.T) {
		response := run(testStore{}, nil)

		assertError(t, response, 401, codeUnauthenticated)
		if nextCalled {
			t.Error("next handler ran without a session")
		}
	})

	t.Run("rejects an unknown or expired session", func(t *testing.T) {
		response := run(testStore{
			getSessionUser: func(string) (models.User, error) { return models.User{}, nil },
		}, &http.Cookie{Name: sessionCookieName, Value: "not-a-real-token"})

		assertError(t, response, 401, codeUnauthenticated)
		if nextCalled {
			t.Error("next handler ran with an invalid session")
		}
	})

	t.Run("passes a valid session through with the user in the context", func(t *testing.T) {
		var lookedUp string
		response := run(testStore{
			getSessionUser: func(tokenHash string) (models.User, error) {
				lookedUp = tokenHash
				return ada, nil
			},
		}, &http.Cookie{Name: sessionCookieName, Value: "real-token"})

		if response.Code != 200 || !nextCalled {
			t.Fatalf("status = %d, next called = %v; want 200 and true", response.Code, nextCalled)
		}
		if lookedUp != hashToken("real-token") {
			t.Error("the store wasn't given the hash of the cookie's token")
		}
		if gotUser.ID != ada.ID {
			t.Errorf("user in context = %q, want %q", gotUser.ID, ada.ID)
		}
	})
}

// #endregion

// #region Me Without RequireAuth
func TestMeWithoutRequireAuthIsAServerError(t *testing.T) {
	handler := AuthHandler{}
	response := httptest.NewRecorder()

	handler.Me(response, httptest.NewRequest("GET", "/me", nil))

	assertError(t, response, 500, codeInternalError)
}

// #endregion

// #region Logout
func TestLogout(t *testing.T) {
	logout := func(store testStore, cookie *http.Cookie) *httptest.ResponseRecorder {
		handler := AuthHandler{Store: store}
		request := httptest.NewRequest("POST", "/logout", nil)
		if cookie != nil {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.Logout(response, request)
		return response
	}

	// assertCookieCleared checks the response tells the browser to delete the session cookie.
	assertCookieCleared := func(t *testing.T, response *httptest.ResponseRecorder) {
		t.Helper()
		cookies := response.Result().Cookies()
		if len(cookies) != 1 || cookies[0].Name != sessionCookieName {
			t.Fatalf("cookies = %v, want one %q cookie", cookies, sessionCookieName)
		}
		if cookies[0].Value != "" || cookies[0].MaxAge >= 0 {
			t.Errorf("cookie value = %q, MaxAge = %d; want empty and deleted", cookies[0].Value, cookies[0].MaxAge)
		}
	}

	t.Run("deletes the session and clears the cookie", func(t *testing.T) {
		var deleted string
		response := logout(testStore{
			deleteSession: func(tokenHash string) error { deleted = tokenHash; return nil },
		}, &http.Cookie{Name: sessionCookieName, Value: "real-token"})

		if response.Code != 204 {
			t.Fatalf("status = %d, want 204", response.Code)
		}
		if deleted != hashToken("real-token") {
			t.Error("the store wasn't asked to delete the hash of the cookie's token")
		}
		assertCookieCleared(t, response)
	})

	t.Run("succeeds without a cookie", func(t *testing.T) {
		response := logout(testStore{
			deleteSession: func(string) error {
				t.Fatal("DeleteSession called without a cookie")
				return nil
			},
		}, nil)

		if response.Code != 204 {
			t.Fatalf("status = %d, want 204", response.Code)
		}
		assertCookieCleared(t, response)
	})

	t.Run("returns 500 if the session can't be deleted", func(t *testing.T) {
		response := logout(testStore{
			deleteSession: func(string) error { return errors.New("database unavailable") },
		}, &http.Cookie{Name: sessionCookieName, Value: "real-token"})

		assertError(t, response, 500, codeInternalError)
	})
}

// #endregion

// #region Board Ownership
func TestBoardOwnership(t *testing.T) {
	const otherUserID = "9a1b2c3d-0000-4000-8000-000000000002"

	t.Run("create uses the user from the session, not the body", func(t *testing.T) {
		var savedBy string
		handler := BoardHandler{
			Store:    testStore{saveBoard: func(_ models.Board, userID string) error { savedBy = userID; return nil }},
			Validate: testValidator(),
		}
		body := `{"id":"4c85d3f2-e917-4a3f-929a-11b02499a33f","workspace_id":"6b057c00-017a-4916-913d-c6e521930e89","title":"Hack","owner_id":"` + otherUserID + `"}`
		request := httptest.NewRequest("POST", "/boards", strings.NewReader(body))
		response := httptest.NewRecorder()

		handler.CreateBoard(response, asUser(request))

		if response.Code != 201 {
			t.Fatalf("status = %d, want 201", response.Code)
		}
		if savedBy != testUser.ID {
			t.Errorf("saved by %q, want the logged-in user %q", savedBy, testUser.ID)
		}
		if strings.Contains(response.Body.String(), "owner_id") {
			t.Errorf("response includes owner_id: %s", response.Body.String())
		}
	})

	t.Run("update checks the logged-in user's role", func(t *testing.T) {
		var updatedBy string
		handler := BoardHandler{
			Store: testStore{
				getBoard: func(id, _ string) (models.Board, error) {
					return models.Board{ID: id, Title: "Old title"}, nil
				},
				updateBoard: func(_ models.Board, userID string) (bool, error) { updatedBy = userID; return true, nil },
			},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("PUT", "/boards/board-id", strings.NewReader(`{"title":"New title"}`))
		request.SetPathValue("id", "board-id")
		response := httptest.NewRecorder()

		handler.UpdateBoard(response, asUser(request))

		if response.Code != 200 {
			t.Fatalf("status = %d, want 200", response.Code)
		}
		if updatedBy != testUser.ID {
			t.Errorf("UpdateBoard user = %q, want the logged-in user %q", updatedBy, testUser.ID)
		}
	})

	t.Run("a viewer can't update a board", func(t *testing.T) {
		handler := BoardHandler{
			Store: testStore{
				getBoard: func(id, _ string) (models.Board, error) {
					return models.Board{ID: id, Title: "Old title"}, nil // viewers can read it
				},
				updateBoard: func(models.Board, string) (bool, error) { return false, store.ErrForbidden },
			},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("PUT", "/boards/board-id", strings.NewReader(`{"title":"New title"}`))
		request.SetPathValue("id", "board-id")
		response := httptest.NewRecorder()

		handler.UpdateBoard(response, asUser(request))

		assertError(t, response, 403, codeForbidden)
	})

	t.Run("a viewer can't delete a board", func(t *testing.T) {
		handler := BoardHandler{
			Store: testStore{deleteBoard: func(string, string) (bool, error) { return false, store.ErrForbidden }},
		}
		request := httptest.NewRequest("DELETE", "/boards/board-id", nil)
		request.SetPathValue("id", "board-id")
		response := httptest.NewRecorder()

		handler.DeleteBoard(response, asUser(request))

		assertError(t, response, 403, codeForbidden)
	})

	t.Run("a non-member gets 404 when deleting", func(t *testing.T) {
		handler := BoardHandler{
			Store: testStore{deleteBoard: func(string, string) (bool, error) { return false, store.ErrNotFound }},
		}
		request := httptest.NewRequest("DELETE", "/boards/board-id", nil)
		request.SetPathValue("id", "board-id")
		response := httptest.NewRecorder()

		handler.DeleteBoard(response, asUser(request))

		assertError(t, response, 404, codeBoardNotFound)
	})

	t.Run("a handler without RequireAuth is a server error", func(t *testing.T) {
		handler := BoardHandler{Store: testStore{}, Validate: testValidator()}
		response := httptest.NewRecorder()

		handler.ListBoards(response, httptest.NewRequest("GET", "/boards", nil)) // no asUser

		assertError(t, response, 500, codeInternalError)
	})
}

// #endregion

// #region Column Ownership
func TestColumnOwnership(t *testing.T) {
	const columnJSON = `{"id":"7d1e2f3a-0000-4000-8000-0000000000c1","board_id":"7d1e2f3a-0000-4000-8000-0000000000b1","title":"To do","position":0}`

	t.Run("create passes the logged-in user to the store", func(t *testing.T) {
		var gotOwner string
		handler := ColumnHandler{
			Store:    testStore{saveColumn: func(_ models.Column, ownerID string) (bool, error) { gotOwner = ownerID; return true, nil }},
			Validate: testValidator(),
		}
		response := httptest.NewRecorder()

		handler.CreateColumn(response, asUser(httptest.NewRequest("POST", "/columns", strings.NewReader(columnJSON))))

		if response.Code != 201 || gotOwner != testUser.ID {
			t.Fatalf("status = %d, owner = %q; want 201 and %q", response.Code, gotOwner, testUser.ID)
		}
	})

	t.Run("create on someone else's (or a missing) board is 404", func(t *testing.T) {
		handler := ColumnHandler{
			Store:    testStore{saveColumn: func(models.Column, string) (bool, error) { return false, nil }},
			Validate: testValidator(),
		}
		response := httptest.NewRecorder()

		handler.CreateColumn(response, asUser(httptest.NewRequest("POST", "/columns", strings.NewReader(columnJSON))))

		assertError(t, response, 404, codeBoardNotFound)
	})

	t.Run("list passes the logged-in user to the store", func(t *testing.T) {
		var gotOwner string
		handler := ColumnHandler{
			Store: testStore{getColumns: func(_, ownerID string) ([]models.Column, error) {
				gotOwner = ownerID
				return []models.Column{}, nil
			}},
			Validate: testValidator(),
		}
		response := httptest.NewRecorder()

		handler.ListColumns(response, asUser(httptest.NewRequest("GET", "/columns?board_id=b1", nil)))

		if response.Code != 200 || gotOwner != testUser.ID {
			t.Fatalf("status = %d, owner = %q; want 200 and %q", response.Code, gotOwner, testUser.ID)
		}
	})

	t.Run("a viewer can't create a column", func(t *testing.T) {
		handler := ColumnHandler{
			Store:    testStore{saveColumn: func(models.Column, string) (bool, error) { return false, store.ErrForbidden }},
			Validate: testValidator(),
		}
		response := httptest.NewRecorder()

		handler.CreateColumn(response, asUser(httptest.NewRequest("POST", "/columns", strings.NewReader(columnJSON))))

		assertError(t, response, 403, codeForbidden)
	})

	t.Run("update that changes no rows is 404, not 200", func(t *testing.T) {
		handler := ColumnHandler{
			Store: testStore{
				getColumn:    func(id, _ string) (models.Column, error) { return models.Column{ID: id}, nil },
				updateColumn: func(models.Column, string) (bool, error) { return false, nil },
			},
			Validate: testValidator(),
		}
		request := httptest.NewRequest("PUT", "/columns/c1", strings.NewReader(`{"title":"Done","position":1}`))
		request.SetPathValue("id", "c1")
		response := httptest.NewRecorder()

		handler.UpdateColumn(response, asUser(request))

		assertError(t, response, 404, codeColumnNotFound)
	})
}

// #endregion

// #region Create Card On Someone Else's Column
func TestCreateCardOnSomeoneElsesColumnIs404(t *testing.T) {
	var gotOwner string
	handler := CardHandler{
		Store: testStore{saveCard: func(_ models.Card, ownerID string) (bool, error) {
			gotOwner = ownerID
			return false, nil // the column isn't this user's
		}},
		Validate: testValidator(),
	}
	body := `{"id":"5e6f7a8b-0000-4000-8000-0000000000d1","column_id":"7d1e2f3a-0000-4000-8000-0000000000c1","title":"Write tests","order":0}`
	response := httptest.NewRecorder()

	handler.CreateCard(response, asUser(httptest.NewRequest("POST", "/cards", strings.NewReader(body))))

	if gotOwner != testUser.ID {
		t.Errorf("owner = %q, want %q", gotOwner, testUser.ID)
	}
	assertError(t, response, 404, codeColumnNotFound)
}

// #endregion

// #region Create Card As Viewer
func TestCreateCardAsViewerIs403(t *testing.T) {
	handler := CardHandler{
		Store:    testStore{saveCard: func(models.Card, string) (bool, error) { return false, store.ErrForbidden }},
		Validate: testValidator(),
	}
	body := `{"id":"5e6f7a8b-0000-4000-8000-0000000000d1","column_id":"7d1e2f3a-0000-4000-8000-0000000000c1","title":"Write tests","order":0}`
	response := httptest.NewRecorder()

	handler.CreateCard(response, asUser(httptest.NewRequest("POST", "/cards", strings.NewReader(body))))

	assertError(t, response, 403, codeForbidden)
}

// #endregion
