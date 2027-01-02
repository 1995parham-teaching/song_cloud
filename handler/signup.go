package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/1995parham-teaching/song_cloud/db"
	"github.com/1995parham-teaching/song_cloud/request"
	"github.com/1995parham-teaching/song_cloud/response"
	"github.com/labstack/echo/v4"
)

type SignUp struct {
	Store *sql.DB
}

func (s *SignUp) Create(c echo.Context) error { // nolint: cyclop, funlen
	ctx := c.Request().Context()

	var rq request.Signup
	if err := c.Bind(&rq); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	tx, err := s.Store.BeginTx(ctx, nil)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	{
		stmt, err := tx.PrepareContext(
			ctx,
			"INSERT INTO users (username, password, first_name, last_name, email) VALUES ($1, $2, $3, $4, $5)",
		)
		if err != nil {
			log.Printf("stmt preparation failed %s", err)

			_ = tx.Rollback()

			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		defer stmt.Close()

		if _, err := stmt.ExecContext(ctx, rq.Username, rq.Password, rq.FirstName, rq.LastName, rq.Email); err != nil {
			log.Printf("stmt exec failed %s", err)

			_ = tx.Rollback()

			return db.HandleError(err)
		}
	}

	{
		stmt, err := tx.PrepareContext(ctx, "INSERT INTO wallet (username) VALUES ($1)")
		if err != nil {
			log.Printf("stmt preparation failed %s", err)

			_ = tx.Rollback()

			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		defer stmt.Close()

		if _, err := stmt.ExecContext(ctx, rq.Username); err != nil {
			log.Printf("stmt exec failed %s", err)

			_ = tx.Rollback()

			return db.HandleError(err)
		}
	}

	if rq.Introducer != nil {
		stmt, err := tx.PrepareContext(ctx, "INSERT INTO introduce (username, introducer) VALUES ($1, $2)")
		if err != nil {
			log.Printf("stmt preparation failed %s", err)

			_ = tx.Rollback()

			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		defer stmt.Close()

		if _, err := stmt.ExecContext(ctx, rq.Username, *rq.Introducer); err != nil {
			log.Printf("stmt exec failed %s", err)

			_ = tx.Rollback()

			return db.HandleError(err)
		}
	}

	if err := tx.Commit(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.NoContent(http.StatusCreated)
}

// Retrieve logs a user in and returns the profile, without the password.
// nolint: wrapcheck
func (s *SignUp) Retrieve(c echo.Context) error {
	ctx := c.Request().Context()

	var rq request.Login
	if err := c.Bind(&rq); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	var user response.User

	// nolint: unqueryvet
	stmt, err := s.Store.PrepareContext(ctx, "SELECT * FROM users WHERE username = $1 AND password = $2")
	if err != nil {
		log.Printf("stmt preparation failed %s", err)

		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer stmt.Close()

	if err := stmt.QueryRowContext(ctx, rq.Username, rq.Password).Scan(
		&user.Username, &user.Password, &user.FirstName, &user.LastName,
		&user.Email, &user.SpecialTill); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.ErrUnauthorized
		}

		log.Printf("stmt exec failed %s", err)

		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, user)
}

func (s *SignUp) Update(c echo.Context) error {
	ctx := c.Request().Context()

	var rq request.Signup
	if err := c.Bind(&rq); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// An empty field keeps its current value.
	result, err := s.Store.ExecContext(ctx, `UPDATE users SET
		password = COALESCE(NULLIF($1, ''), password),
		first_name = COALESCE(NULLIF($2, ''), first_name),
		last_name = COALESCE(NULLIF($3, ''), last_name),
		email = COALESCE(NULLIF($4, ''), email)
		WHERE username = $5`, rq.Password, rq.FirstName, rq.LastName, rq.Email, rq.Username)
	if err != nil {
		log.Printf("update failed %s", err)

		return db.HandleError(err)
	}

	n, err := result.RowsAffected()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if n == 0 {
		return echo.ErrNotFound
	}

	return c.NoContent(http.StatusOK)
}

func (s *SignUp) Register(g *echo.Group) {
	g.POST("/login", s.Retrieve)
	g.POST("/signup", s.Create)
	g.POST("/edit", s.Update)
}
