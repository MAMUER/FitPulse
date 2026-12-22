package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/MAMUER/project/internal/chat"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func chatRequest(t *testing.T, userID, body string) *http.Request {
	t.Helper()
	ctx := context.Background()
	if userID != "" {
		ctx = withUserID(ctx, userID)
	}
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/chat", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	return req
}
func chatDecodeResponse(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

type chatFailingWriter struct{}

func (chatFailingWriter) Header() http.Header        { return http.Header{} }
func (chatFailingWriter) Write([]byte) (int, error)  { return 0, errors.New("write failed") }
func (chatFailingWriter) WriteHeader(statusCode int) {}
func TestChatHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.chatHandler(w, chatRequest(t, "user-1", `{"message":"Как отменить тренировку?"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	resp := chatDecodeResponse(t, w)
	assert.Equal(t, "ok", resp["status"])
	assert.Equal(t, "Как отменить тренировку?", resp["message"])
	assert.Equal(t, "user-1", resp["user_id"])
	assert.Equal(t, chat.FindAnswer("Как отменить тренировку?"), resp["answer"])
	assert.NotNil(t, resp["timestamp"])
}
func TestChatHandler_SuccessUnknownQuestion(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.chatHandler(w, chatRequest(t, "user-42", `{"message":"zzzz"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	resp := chatDecodeResponse(t, w)
	assert.Equal(t, "user-42", resp["user_id"])
	assert.Equal(t, chat.FindAnswer("zzzz"), resp["answer"])
}
func TestChatHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.chatHandler(w, chatRequest(t, "user-1", `{invalid`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Неверный запрос")
}
func TestChatHandler_EmptyBody(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.chatHandler(w, chatRequest(t, "user-1", ""))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Неверный запрос")
}
func TestChatHandler_EmptyMessage(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.chatHandler(w, chatRequest(t, "user-1", `{"message":""}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Неверный запрос")
}
func TestChatHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.chatHandler(w, chatRequest(t, "", `{"message":"привет"}`))
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "Страница не найдена")
}
func TestChatHandler_EncodeError(t *testing.T) {
	g := newTestGateway()
	assert.NotPanics(t, func() {
		g.chatHandler(chatFailingWriter{}, chatRequest(t, "user-1", `{"message":"привет"}`))
	})
}
func TestLoadDietProfile_NoRepo(t *testing.T) {
	g := newTestGateway()
	g.repo = nil
	p := g.loadDietProfile(context.Background(), "u1")
	assert.Equal(t, "balance", p.Goal)
}
func TestLoadDietProfile_EmptyUser(t *testing.T) {
	g := newTestGateway()
	p := g.loadDietProfile(context.Background(), "")
	assert.Equal(t, "balance", p.Goal)
}
func TestLoadDietProfile_QueryError(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery(`(?s)SELECT age, gender.*FROM user_profiles`).
		WithArgs("u1").
		WillReturnError(errors.New("db down"))
	p := g.loadDietProfile(context.Background(), "u1")
	assert.Equal(t, "balance", p.Goal)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestLoadDietProfile_Full(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	survey := `{"allergies":["орехи"],"restrictions":["без сахара"],"diet":"vegan","activity":"high","goals":["набор массы"],"stress":4}`
	mock.ExpectQuery(`(?s)SELECT age, gender.*FROM user_profiles`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"age", "gender", "height_cm", "weight_kg", "nutrition", "survey_data"}).
			AddRow(25, "m", 180, 75.0, "vegan", []byte(survey)))
	p := g.loadDietProfile(context.Background(), "u1")
	assert.Equal(t, 25, p.Age)
	assert.Equal(t, "m", p.Gender)
	assert.Equal(t, float64(180), p.HeightCm)
	assert.Equal(t, 75.0, p.WeightKg)
	assert.Equal(t, "vegan", p.Diet)
	assert.Equal(t, "high", p.Activity)
	assert.Equal(t, "muscle_gain", p.Goal)
	assert.Equal(t, float64(4), p.StressLevel)
	assert.Equal(t, []string{"орехи"}, p.Allergies)
	assert.Equal(t, []string{"без сахара"}, p.Restrictions)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestLoadDietProfile_Female(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	survey := `{"gender":"f","goals":["стресс"]}`
	mock.ExpectQuery(`(?s)SELECT age, gender.*FROM user_profiles`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"age", "gender", "height_cm", "weight_kg", "nutrition", "survey_data"}).
			AddRow(30, "f", 165, 60.0, "balance", []byte(survey)))
	mock.ExpectQuery(`(?s)SELECT cycle_start_date FROM user_menstrual_cycles`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"cycle_start_date"}).
			AddRow(time.Now().AddDate(0, 0, -3).Format("2006-01-02")))
	p := g.loadDietProfile(context.Background(), "u1")
	assert.Equal(t, "menstruation", p.MenstrualPhase)
	assert.Equal(t, float64(6), p.StressLevel)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestStringSlice(t *testing.T) {
	assert.Equal(t, []string{"a", "b"}, stringSlice([]interface{}{"a", "b"}))
	assert.Equal(t, []string{"a"}, stringSlice([]string{"a"}))
	assert.Equal(t, []string{"a"}, stringSlice("a"))
	assert.Nil(t, stringSlice(""))
	assert.Nil(t, stringSlice(42))
	assert.Equal(t, []string{"a"}, stringSlice([]interface{}{"a", 1, "  "}))
}
func TestStringValue(t *testing.T) {
	assert.Equal(t, "x", stringValue(" x "))
	assert.Equal(t, "", stringValue(1))
}
func TestFirstNonEmpty(t *testing.T) {
	assert.Equal(t, "a", firstNonEmpty("", "a", "b"))
	assert.Equal(t, "", firstNonEmpty("", "  "))
}
func TestGoalKey(t *testing.T) {
	assert.Equal(t, "weight_loss", goalKey([]interface{}{"Хочу похудеть"}))
	assert.Equal(t, "muscle_gain", goalKey([]interface{}{"Набор массы"}))
	assert.Equal(t, "", goalKey([]interface{}{"Другое"}))
}
func TestIsFemaleProfile(t *testing.T) {
	assert.True(t, isFemaleProfile("F"))
	assert.True(t, isFemaleProfile("женский"))
	assert.False(t, isFemaleProfile("m"))
}
func TestStressFromSurvey(t *testing.T) {
	assert.Equal(t, float64(3), stressFromSurvey(map[string]interface{}{"stress": 3}))
	assert.Equal(t, float64(6), stressFromSurvey(map[string]interface{}{"goals": []interface{}{"сильный стресс"}}))
	assert.Equal(t, float64(0), stressFromSurvey(map[string]interface{}{}))
}
func TestFirstNumber(t *testing.T) {
	assert.Equal(t, float64(2), firstNumber(float64(2)))
	assert.Equal(t, float64(3), firstNumber(3))
	assert.Equal(t, float64(4), firstNumber("4"))
	assert.Equal(t, float64(0), firstNumber("abc"))
	assert.Equal(t, float64(0), firstNumber(nil))
}
func TestLatestMenstrualPhase_Invalid(t *testing.T) {
	g := newTestGateway()
	g.repo = nil
	assert.Equal(t, "", g.latestMenstrualPhase(context.Background(), "u1"))
	db, mock := newCatalogMockDB(t)
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery(`(?s)SELECT cycle_start_date FROM user_menstrual_cycles`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"cycle_start_date"}).AddRow("bad"))
	assert.Equal(t, "", g.latestMenstrualPhase(context.Background(), "u1"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestChatHandler_MenuResponse(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.chatHandler(w, chatRequest(t, "user-1", `{"message":"Составь меню на сегодня"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	resp := chatDecodeResponse(t, w)
	assert.NotNil(t, resp["diet"])
}

func TestLatestMenstrualPhase_UnparsableLongDate(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery(`(?s)SELECT cycle_start_date FROM user_menstrual_cycles`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"cycle_start_date"}).AddRow("abcdefghij"))
	assert.Equal(t, "", g.latestMenstrualPhase(context.Background(), "u1"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestLatestMenstrualPhase_Phases(t *testing.T) {
	cases := []struct {
		name string
		days int
		want string
	}{
		{"day_before_start", -2, ""},
		{"day_before_start_negative", -3, ""},
		{"follicular", 8, "follicular"},
		{"ovulation", 14, "ovulation"},
		{"luteal", 20, "luteal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newCatalogMockDB(t)
			g := newTestGateway()
			g.repo = pgrepo.NewGatewayRepository(db)
			mock.ExpectQuery(`(?s)SELECT cycle_start_date FROM user_menstrual_cycles`).
				WithArgs("u1").
				WillReturnRows(sqlmock.NewRows([]string{"cycle_start_date"}).
					AddRow(time.Now().AddDate(0, 0, -tc.days).Format("2006-01-02")))
			assert.Equal(t, tc.want, g.latestMenstrualPhase(context.Background(), "u1"))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
