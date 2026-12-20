package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func simpleMealColumns() []string {
	return []string{"id", "name", "calories", "meal_time", "grams", "meal_slot", "eaten", "dish_id", "created_at"}
}
func simpleReqWithParam(ctx context.Context, method, target, body, value string) *http.Request {
	r := catalogReq(ctx, method, target, body)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("meal_id", value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}
func TestSimpleDB_ListMeals_Success(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery("SELECT id, name, calories, meal_time").
		WillReturnRows(
			sqlmock.NewRows(simpleMealColumns()).
				AddRow(int64(1), "Овсянка", 300, "08:00", 250, "breakfast", true, int64(3), time.Now()),
		)
	w := httptest.NewRecorder()
	g.listMealsHandler(w, catalogReq(catalogCtx(), "GET", "/api/v1/nutrition/meals", ""))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Овсянка")
	assert.Contains(t, w.Body.String(), "breakfast")
	assert.Contains(t, w.Body.String(), "250")
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestSimpleDB_ListMeals_QueryError(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery("SELECT id, name, calories, meal_time").WillReturnError(errors.New("boom"))
	w := httptest.NewRecorder()
	g.listMealsHandler(w, catalogReq(catalogCtx(), "GET", "/api/v1/nutrition/meals", ""))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestSimpleDB_CreateMeal_Success(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery("INSERT INTO nutrition_meals").
		WillReturnRows(
			sqlmock.NewRows(simpleMealColumns()).
				AddRow(int64(1), "Омлет", 250, "09:00", 180, "breakfast", false, nil, time.Now()),
		)
	w := httptest.NewRecorder()
	g.createMealHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/nutrition/meals",
		`{"name":"Омлет","calories":250,"time":"09:00","grams":180,"meal_slot":"breakfast"}`))
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "Омлет")
	assert.Contains(t, w.Body.String(), "breakfast")
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestSimpleDB_CreateMeal_Error(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery("INSERT INTO nutrition_meals").WillReturnError(errors.New("boom"))
	w := httptest.NewRecorder()
	g.createMealHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/nutrition/meals", `{"name":"x"}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestSimpleDB_UpdateMeal_NotFound(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectExec("UPDATE nutrition_meals").WillReturnResult(sqlmock.NewResult(0, 0))
	w := httptest.NewRecorder()
	g.updateMealHandler(w, simpleReqWithParam(catalogCtx(), "PUT", "/api/v1/nutrition/meals/1", `{"name":"x"}`, "1"))
	assert.Equal(t, http.StatusNotFound, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestSimpleDB_UpdateMeal_Success(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectExec("UPDATE nutrition_meals").WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	g.updateMealHandler(w, simpleReqWithParam(catalogCtx(), "PUT", "/api/v1/nutrition/meals/1", `{"name":"x","eaten":true}`, "1"))
	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestSimpleDB_UpdateMeal_Error(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectExec("UPDATE nutrition_meals").WillReturnError(errors.New("boom"))
	w := httptest.NewRecorder()
	g.updateMealHandler(w, simpleReqWithParam(catalogCtx(), "PUT", "/api/v1/nutrition/meals/1", `{"name":"x"}`, "1"))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestSimpleDB_DeleteMeal_InvalidID(t *testing.T) {
	db, _ := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	w := httptest.NewRecorder()
	g.deleteMealHandler(w, simpleReqWithParam(catalogCtx(), "DELETE", "/api/v1/nutrition/meals/x", "", "x"))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestSimpleDB_DeleteMeal_NotFound(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectExec("DELETE FROM nutrition_meals").WillReturnResult(sqlmock.NewResult(0, 0))
	w := httptest.NewRecorder()
	g.deleteMealHandler(w, simpleReqWithParam(catalogCtx(), "DELETE", "/api/v1/nutrition/meals/1", "", "1"))
	assert.Equal(t, http.StatusNotFound, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestSimpleDB_DeleteMeal_Success(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectExec("DELETE FROM nutrition_meals").WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	g.deleteMealHandler(w, simpleReqWithParam(catalogCtx(), "DELETE", "/api/v1/nutrition/meals/1", "", "1"))
	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestSimpleDB_DeleteMeal_Error(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectExec("DELETE FROM nutrition_meals").WillReturnError(errors.New("boom"))
	w := httptest.NewRecorder()
	g.deleteMealHandler(w, simpleReqWithParam(catalogCtx(), "DELETE", "/api/v1/nutrition/meals/1", "", "1"))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestSimpleDB_UpdateMeal_NoUser(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.updateMealHandler(w, catalogReq(context.Background(), "PUT", "/api/v1/nutrition/meals/1", "{}"))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSimpleDB_UpdateMeal_BadID(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.updateMealHandler(w, simpleReqWithParam(catalogCtx(), "PUT", "/x", "{}", "abc"))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSimpleDB_UpdateMeal_BadBody(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.updateMealHandler(w, simpleReqWithParam(catalogCtx(), "PUT", "/x", "{bad", "1"))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
