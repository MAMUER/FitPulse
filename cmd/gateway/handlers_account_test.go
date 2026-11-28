package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteAccount_Unauthorized(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()

	g.deleteAccountHandler(w, catalogReq(context.Background(), "DELETE", "/api/v1/account", ""))

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), msgUnauthorized)
}

func TestDeleteAccount_NilDB(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()

	g.deleteAccountHandler(w, catalogReq(catalogCtx(), "DELETE", "/api/v1/account", ""))

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestDeleteAccount_Success(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)

	explicit := []string{
		"DELETE FROM friends",
		"DELETE FROM friend_requests",
		"DELETE FROM nutrition_meals",
		"DELETE FROM calendar_events",
		"DELETE FROM menstrual_cycles",
		"DELETE FROM leaderboard",
		"DELETE FROM reports",
	}
	for _, query := range explicit {
		mock.ExpectExec(query).WithArgs("u1").WillReturnResult(sqlmock.NewResult(0, 1))
	}
	mock.ExpectExec("DELETE FROM users").WithArgs("u1").WillReturnResult(sqlmock.NewResult(0, 1))

	w := httptest.NewRecorder()
	g.deleteAccountHandler(w, catalogReq(catalogCtx(), "DELETE", "/api/v1/account", ""))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "account deleted")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteAccount_IgnoresExplicitDeleteErrors(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)

	for _, query := range []string{
		"DELETE FROM friends",
		"DELETE FROM friend_requests",
		"DELETE FROM nutrition_meals",
		"DELETE FROM calendar_events",
		"DELETE FROM menstrual_cycles",
		"DELETE FROM leaderboard",
		"DELETE FROM reports",
	} {
		mock.ExpectExec(query).WithArgs("u1").WillReturnError(errors.New("relation does not exist"))
	}
	mock.ExpectExec("DELETE FROM users").WithArgs("u1").WillReturnResult(sqlmock.NewResult(0, 1))

	w := httptest.NewRecorder()
	g.deleteAccountHandler(w, catalogReq(catalogCtx(), "DELETE", "/api/v1/account", ""))

	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteAccount_UserDeleteError(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)

	for _, query := range []string{
		"DELETE FROM friends",
		"DELETE FROM friend_requests",
		"DELETE FROM nutrition_meals",
		"DELETE FROM calendar_events",
		"DELETE FROM menstrual_cycles",
		"DELETE FROM leaderboard",
		"DELETE FROM reports",
	} {
		mock.ExpectExec(query).WithArgs("u1").WillReturnResult(sqlmock.NewResult(0, 0))
	}
	mock.ExpectExec("DELETE FROM users").WithArgs("u1").WillReturnError(errors.New("updateviolates"))

	w := httptest.NewRecorder()
	g.deleteAccountHandler(w, catalogReq(catalogCtx(), "DELETE", "/api/v1/account", ""))

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "failed to delete account")
}
