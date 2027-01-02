package handler_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/1995parham-teaching/song_cloud/config"
	"github.com/1995parham-teaching/song_cloud/db"
	"github.com/1995parham-teaching/song_cloud/handler"
	"github.com/labstack/echo/v4"
)

const signupCredit = 100

// accounts serves the handlers on the configured database. These tests need a
// migrated database, so they are skipped locally when it is not reachable and fail on CI.
type accounts struct {
	db  *sql.DB
	app *echo.Echo
}

func newAccounts(t *testing.T) accounts {
	t.Helper()

	database, err := db.New(config.Read().Database)
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("database is required on CI: %s", err)
		}

		t.Skipf("database is not available: %s", err)
	}

	t.Cleanup(func() { _ = database.Close() })

	app := echo.New()
	signup := handler.SignUp{Store: database}
	signup.Register(app.Group("/api"))

	wallet := handler.Wallet{Store: database}
	wallet.Register(app.Group("/api"))

	song := handler.Song{Store: database}
	song.Register(app.Group("/api"))

	purchase := handler.Purchase{Store: database}
	purchase.Register(app.Group("/api"))

	return accounts{db: database, app: app}
}

func (a accounts) post(t *testing.T, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	a.app.ServeHTTP(rec, req)

	return rec
}

// user signs a user up with a random name and some credit, and removes it when the test finishes.
func (a accounts) user(t *testing.T) string {
	t.Helper()

	name := "test_" + strings.ToLower(rand.Text())

	t.Cleanup(func() {
		ctx := context.WithoutCancel(t.Context())
		_, _ = a.db.ExecContext(ctx, "DELETE FROM wallet WHERE username = $1", name)
		_, _ = a.db.ExecContext(ctx, "DELETE FROM users WHERE username = $1", name)
	})

	assertStatus(t, a.post(t, "/api/signup", fmt.Sprintf(
		`{"username": %q, "password": "123456abc", "first_name": "First", "email": "%s@example.com"}`, name, name,
	)), http.StatusCreated)
	assertStatus(t, a.post(t, "/api/wallet", fmt.Sprintf(
		`{"username": %q, "credit": %d}`, name, signupCredit,
	)), http.StatusOK)

	return name
}

func (a accounts) credit(t *testing.T, username string) int {
	t.Helper()

	var credit int
	if err := a.db.QueryRowContext(
		t.Context(), "SELECT credit FROM wallet WHERE username = $1", username,
	).Scan(&credit); err != nil {
		t.Fatalf("cannot read the credit of %s: %s", username, err)
	}

	return credit
}

func (a accounts) firstName(t *testing.T, username string) string {
	t.Helper()

	var name string
	if err := a.db.QueryRowContext(
		t.Context(), "SELECT first_name FROM users WHERE username = $1", username,
	).Scan(&name); err != nil {
		t.Fatalf("cannot read the first name of %s: %s", username, err)
	}

	return name
}

func TestEditTreatsInputAsData(t *testing.T) {
	t.Parallel()

	a := newAccounts(t)
	victim, attacker := a.user(t), a.user(t)

	const injection = "x' WHERE true --"

	assertStatus(t, a.post(t, "/api/edit", fmt.Sprintf(
		`{"username": %q, "first_name": %q}`, attacker, injection,
	)), http.StatusOK)

	if got := a.firstName(t, victim); got != "First" {
		t.Errorf("first name of the other user = %q, want it unchanged", got)
	}

	if got := a.firstName(t, attacker); got != injection {
		t.Errorf("first name = %q, want %q", got, injection)
	}
}

func TestEditUnknownUser(t *testing.T) {
	t.Parallel()

	rec := newAccounts(t).post(t, "/api/edit", `{"username": "nobody", "first_name": "x"}`)
	assertStatus(t, rec, http.StatusNotFound)
}

func TestSignupRollsBack(t *testing.T) {
	t.Parallel()

	a := newAccounts(t)
	name := "test_" + strings.ToLower(rand.Text())

	// The introducer does not exist, so the last insert fails and the first two must not stay.
	assertStatus(t, a.post(t, "/api/signup", fmt.Sprintf(
		`{"username": %q, "password": "123456abc", "email": "%s@example.com", "introducer": "nobody"}`, name, name,
	)), http.StatusConflict)

	var users int
	if err := a.db.QueryRowContext(
		t.Context(), "SELECT count(*) FROM users WHERE username = $1", name,
	).Scan(&users); err != nil {
		t.Fatal(err)
	}

	if users != 0 {
		t.Errorf("found %d users after a failed signup, want 0", users)
	}
}

func TestLoginHidesPassword(t *testing.T) {
	t.Parallel()

	a := newAccounts(t)
	rec := a.post(t, "/api/login", fmt.Sprintf(`{"username": %q, "password": "123456abc"}`, a.user(t)))

	assertStatus(t, rec, http.StatusOK)

	if strings.Contains(rec.Body.String(), "123456abc") {
		t.Errorf("response has the password: %s", rec.Body.String())
	}
}

func TestTransfer(t *testing.T) {
	t.Parallel()

	a := newAccounts(t)

	cases := map[string]struct {
		credit int
		known  bool
		status int
		moved  int
	}{
		"moves credit":     {credit: 30, known: true, status: http.StatusOK, moved: 30},
		"unknown receiver": {credit: 30, known: false, status: http.StatusNotFound, moved: 0},
		"not enough":       {credit: signupCredit + 1, known: true, status: http.StatusBadRequest, moved: 0},
		"negative":         {credit: -30, known: true, status: http.StatusBadRequest, moved: 0},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			from, to := a.user(t), a.user(t)

			receiver := to
			if !tc.known {
				receiver = "nobody"
			}

			assertStatus(t, a.post(t, "/api/transfer", fmt.Sprintf(
				`{"username": %q, "end_user": %q, "credit": %d}`, from, receiver, tc.credit,
			)), tc.status)

			if got := a.credit(t, from); got != signupCredit-tc.moved {
				t.Errorf("credit of the sender = %d, want %d", got, signupCredit-tc.moved)
			}

			if got := a.credit(t, to); got != signupCredit+tc.moved {
				t.Errorf("credit of the receiver = %d, want %d", got, signupCredit+tc.moved)
			}
		})
	}
}

func TestPlayNeedsPurchase(t *testing.T) {
	t.Parallel()

	a := newAccounts(t)
	username := a.user(t)

	var song int
	if err := a.db.QueryRowContext(
		t.Context(), "INSERT INTO song (name, file, price) VALUES ('paid', 'paid.mp3', $1) RETURNING id", signupCredit,
	).Scan(&song); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx := context.WithoutCancel(t.Context())
		_, _ = a.db.ExecContext(ctx, "DELETE FROM purchase WHERE song_id = $1", song)
		_, _ = a.db.ExecContext(ctx, "DELETE FROM song WHERE id = $1", song)
	})

	play := fmt.Sprintf(`{"username": %q, "id": %d}`, username, song)
	buy := fmt.Sprintf(`{"username": %q, "song": %d}`, username, song)

	assertStatus(t, a.post(t, "/api/play", play), http.StatusBadRequest)
	assertStatus(t, a.post(t, "/api/buy", buy), http.StatusNoContent)
	assertStatus(t, a.post(t, "/api/play", play), http.StatusNoContent)

	if got := a.credit(t, username); got != 0 {
		t.Errorf("credit = %d after the purchase, want 0", got)
	}
}
