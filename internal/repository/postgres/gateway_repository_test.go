package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newGatewayRepoMock(t *testing.T) (*GatewayRepository, sqlmock.Sqlmock) {
	t.Helper()
	dbConn, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = dbConn.Close() })
	return NewGatewayRepository(dbConn), mock
}

func mealRowColumns() []string {
	return []string{"id", "name", "calories", "meal_time", "grams", "meal_slot", "eaten", "dish_id", "created_at"}
}

func TestGatewayRepository_ListMeals(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	now := time.Now()
	rows := sqlmock.NewRows(mealRowColumns()).
		AddRow(1, "Овсянка", 350, "08:00", 250, "breakfast", true, int64(4), now).
		AddRow(2, "Курица", 500, "13:00", 300, "lunch", false, nil, now)
	mock.ExpectQuery(`(?s)SELECT id, name, calories, meal_time, grams.*FROM nutrition_meals`).
		WithArgs("user-1").
		WillReturnRows(rows)
	out, err := repo.ListMeals(context.Background(), "user-1")
	require.NoError(t, err)
	require.Len(t, out, 2)
	assert.Equal(t, "Овсянка", out[0].Name)
	assert.Equal(t, 250, out[0].Grams)
	assert.Equal(t, "breakfast", out[0].MealSlot)
	assert.True(t, out[0].Eaten)
	require.True(t, out[0].DishID.Valid)
	assert.Equal(t, int64(4), out[0].DishID.Int64)
	assert.False(t, out[1].DishID.Valid)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_ListMeals_Error(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT id, name.*FROM nutrition_meals`).
		WithArgs("user-1").
		WillReturnError(errors.New("db down"))
	_, err := repo.ListMeals(context.Background(), "user-1")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func sampleMealInput() MealInput {
	return MealInput{
		Name:     "Борщ",
		Calories: 400,
		Time:     "12:00",
		Grams:    300,
		MealSlot: "lunch",
		Eaten:    true,
		DishID:   sql.NullInt64{Int64: 7, Valid: true},
	}
}

func TestGatewayRepository_CreateMeal(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	now := time.Now()
	in := sampleMealInput()
	mock.ExpectQuery(`(?s)INSERT INTO nutrition_meals`).
		WithArgs("user-1", "Борщ", 400, "12:00", 300, "lunch", true, in.DishID).
		WillReturnRows(sqlmock.NewRows(mealRowColumns()).
			AddRow(5, "Борщ", 400, "12:00", 300, "lunch", true, int64(7), now))
	m, err := repo.CreateMeal(context.Background(), "user-1", in)
	require.NoError(t, err)
	assert.Equal(t, int64(5), m.ID)
	assert.Equal(t, 300, m.Grams)
	assert.True(t, m.Eaten)
	require.True(t, m.DishID.Valid)
	assert.Equal(t, int64(7), m.DishID.Int64)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_CreateMeal_Error(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	in := sampleMealInput()
	mock.ExpectQuery(`(?s)INSERT INTO nutrition_meals`).
		WithArgs("user-1", "Борщ", 400, "12:00", 300, "lunch", true, in.DishID).
		WillReturnError(errors.New("insert failed"))
	_, err := repo.CreateMeal(context.Background(), "user-1", in)
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_UpdateMeal(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	in := sampleMealInput()
	mock.ExpectExec(`(?s)UPDATE nutrition_meals SET`).
		WithArgs("Борщ", 400, "12:00", 300, "lunch", true, in.DishID, int64(7), "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	affected, err := repo.UpdateMeal(context.Background(), 7, "user-1", in)
	require.NoError(t, err)
	assert.Equal(t, int64(1), affected)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_UpdateMeal_Error(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	in := sampleMealInput()
	mock.ExpectExec(`(?s)UPDATE nutrition_meals SET`).
		WithArgs("Борщ", 400, "12:00", 300, "lunch", true, in.DishID, int64(7), "user-1").
		WillReturnError(errors.New("update failed"))
	_, err := repo.UpdateMeal(context.Background(), 7, "user-1", in)
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_DeleteMeal(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectExec(`(?s)DELETE FROM nutrition_meals`).
		WithArgs(int64(7), "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	affected, err := repo.DeleteMeal(context.Background(), 7, "user-1")
	require.NoError(t, err)
	assert.Equal(t, int64(1), affected)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_DeleteMeal_Error(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectExec(`(?s)DELETE FROM nutrition_meals`).
		WithArgs(int64(7), "user-1").
		WillReturnError(errors.New("delete failed"))
	_, err := repo.DeleteMeal(context.Background(), 7, "user-1")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_ListDishes(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	rows := sqlmock.NewRows([]string{"id", "name", "meal_slot", "kcal", "protein_g", "fat_g", "carbs_g"}).
		AddRow(1, "Салат", "lunch", 250, 10, 5, 20)
	mock.ExpectQuery(`(?s)SELECT id, name, meal_slot, kcal.*FROM dishes`).
		WithArgs("user-1", "", "").
		WillReturnRows(rows)
	out, err := repo.ListDishes(context.Background(), "user-1", "", "")
	require.NoError(t, err)
	require.Len(t, out, 1)
	assert.Equal(t, "Салат", out[0]["name"])
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_ListDishes_Error(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT id, name, meal_slot.*FROM dishes`).
		WithArgs("user-1", "", "").
		WillReturnError(errors.New("query failed"))
	_, err := repo.ListDishes(context.Background(), "user-1", "", "")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_CountDishes(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT COUNT\(\*\) FROM dishes`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	n, err := repo.CountDishes(context.Background(), "user-1")
	require.NoError(t, err)
	assert.Equal(t, 3, n)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_CreateDish(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	in := DishInput{Name: "Борщ", Slot: "lunch", Kcal: 300, Protein: 15, Fat: 10, Carbs: 40}
	mock.ExpectQuery(`(?s)INSERT INTO dishes`).
		WithArgs("user-1", "Борщ", "lunch", 300, 15, 10, 40).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	id, err := repo.CreateDish(context.Background(), "user-1", in)
	require.NoError(t, err)
	assert.Equal(t, int64(42), id)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_ListFriends(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	rows := sqlmock.NewRows([]string{"id", "friend_name", "friend_user_id", "status"}).
		AddRow(1, "Аня", "u2", "online").
		AddRow(2, "Борис", nil, "offline")
	mock.ExpectQuery(`(?s)SELECT id, friend_name, friend_user_id, status.*FROM friends`).
		WithArgs("user-1").
		WillReturnRows(rows)
	out, err := repo.ListFriends(context.Background(), "user-1")
	require.NoError(t, err)
	require.Len(t, out, 2)
	assert.Equal(t, "u2", out[0]["friend_user_id"])
	_, has := out[1]["friend_user_id"]
	assert.False(t, has)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_CreateFriendAndDelete(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)INSERT INTO friends`).
		WithArgs("user-1", "Аня", sql.NullString{String: "u2", Valid: true}, "offline").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))
	id, err := repo.CreateFriend(context.Background(), "user-1", "Аня", sql.NullString{String: "u2", Valid: true}, "offline")
	require.NoError(t, err)
	assert.Equal(t, int64(9), id)
	mock.ExpectExec(`(?s)DELETE FROM friends`).
		WithArgs(int64(9), "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.DeleteFriend(context.Background(), 9, "user-1"))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_CreateReport(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectExec(`(?s)INSERT INTO reports`).
		WithArgs("u1", "u2", "spam").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.CreateReport(context.Background(), "u1", "u2", "spam"))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_DeleteAccount(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectExec(`(?s)DELETE FROM biometric_data`).
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`(?s)DELETE FROM users`).
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	err := repo.DeleteAccount(context.Background(), "u1", []Statement{{Query: "DELETE FROM biometric_data WHERE user_id = $1", Args: []interface{}{"u1"}}})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_PasswordAndTokens(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT password_hash FROM users`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"password_hash"}).AddRow("argon2id-hash"))
	hash, err := repo.GetPasswordHash(context.Background(), "u1")
	require.NoError(t, err)
	assert.Equal(t, "argon2id-hash", hash)
	mock.ExpectExec(`(?s)UPDATE users SET password_hash`).
		WithArgs("new-hash", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.UpdatePasswordHash(context.Background(), "u1", "new-hash"))
	mock.ExpectExec(`(?s)UPDATE users SET password_hash = \$1 WHERE email_hash`).
		WithArgs("new-hash", "hash").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.UpdatePasswordByEmail(context.Background(), "hash", "new-hash"))
	mock.ExpectExec(`(?s)DELETE FROM refresh_tokens`).
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.DeleteRefreshTokens(context.Background(), "u1"))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_LoadDietProfile(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT age, gender, height_cm, weight_kg, nutrition, survey_data.*FROM user_profiles`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"age", "gender", "height_cm", "weight_kg", "nutrition", "survey_data"}).
			AddRow(30, "m", 180, 80.5, "balanced", []byte("{}")))
	p, err := repo.LoadDietProfile(context.Background(), "u1")
	require.NoError(t, err)
	assert.Equal(t, 30, p.Age)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_LatestMenstrualPhase(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT cycle_start_date FROM user_menstrual_cycles`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"cycle_start_date"}).AddRow("2026-01-01"))
	assert.Equal(t, "2026-01-01", repo.LatestMenstrualPhase(context.Background(), "u1"))
	mock.ExpectQuery(`(?s)SELECT cycle_start_date FROM user_menstrual_cycles`).
		WithArgs("u2").
		WillReturnError(errors.New("no rows"))
	assert.Equal(t, "", repo.LatestMenstrualPhase(context.Background(), "u2"))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_Leaderboard(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT user_id, display_name, points, xp, workouts.*FROM leaderboard`).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "display_name", "points", "xp", "workouts"}).
			AddRow("u1", "Аня", 100, 10, 5))
	out, err := repo.ListLeaderboard(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	assert.Equal(t, "Аня", out[0]["display_name"])
	mock.ExpectExec(`(?s)INSERT INTO leaderboard`).
		WithArgs("u1", "Аня", 100, 10, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.UpsertLeaderboard(context.Background(), "u1", "Аня", 100, 10, 5))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_SearchUsers(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT user_id, display_name, points.*FROM leaderboard`).
		WithArgs("ан", "u1").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "display_name", "points"}).AddRow("u2", "Аня", 5))
	out, err := repo.SearchUsers(context.Background(), "ан", "u1")
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_FriendRequests(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectExec(`(?s)INSERT INTO friend_requests`).
		WithArgs("u1", "u2").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.CreateFriendRequest(context.Background(), "u1", "u2"))
	mock.ExpectQuery(`(?s)SELECT fr.id, fr.from_user_id.*FROM friend_requests fr`).
		WithArgs("u2").
		WillReturnRows(sqlmock.NewRows([]string{"id", "from_user_id", "display_name"}).AddRow(3, "u1", "Аня"))
	reqs, err := repo.ListFriendRequests(context.Background(), "u2")
	require.NoError(t, err)
	require.Len(t, reqs, 1)
	mock.ExpectQuery(`(?s)SELECT from_user_id, status FROM friend_requests`).
		WithArgs(int64(3), "u2").
		WillReturnRows(sqlmock.NewRows([]string{"from_user_id", "status"}).AddRow("u1", "pending"))
	from, status, err := repo.GetFriendRequest(context.Background(), 3, "u2")
	require.NoError(t, err)
	assert.Equal(t, "u1", from)
	assert.Equal(t, "pending", status)
	mock.ExpectExec(`(?s)UPDATE friend_requests SET status`).
		WithArgs("accepted", int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.UpdateFriendRequestStatus(context.Background(), 3, "accepted"))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_DisplayNameAndFriendExists(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT display_name FROM leaderboard`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"display_name"}).AddRow("Аня"))
	assert.Equal(t, "Аня", repo.GetDisplayName(context.Background(), "u1"))
	mock.ExpectQuery(`(?s)SELECT EXISTS\(SELECT 1 FROM friends`).
		WithArgs("u1", "u2").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	assert.True(t, repo.FriendExists(context.Background(), "u1", "u2"))
	mock.ExpectExec(`(?s)INSERT INTO friends`).
		WithArgs("u1", "Аня", sql.NullString{String: "u2", Valid: true}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.AddFriend(context.Background(), "u1", "Аня", "u2"))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestGatewayRepository_Errors(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT password_hash FROM users`).
		WithArgs("u1").WillReturnError(errors.New("no rows"))
	_, err := repo.GetPasswordHash(context.Background(), "u1")
	require.Error(t, err)
	mock.ExpectExec(`(?s)UPDATE users SET password_hash`).
		WithArgs("h", "u1").WillReturnError(errors.New("upd"))
	require.Error(t, repo.UpdatePasswordHash(context.Background(), "u1", "h"))
	mock.ExpectExec(`(?s)DELETE FROM refresh_tokens`).
		WithArgs("u1").WillReturnError(errors.New("del"))
	require.Error(t, repo.DeleteRefreshTokens(context.Background(), "u1"))
	mock.ExpectQuery(`(?s)SELECT age, gender.*FROM user_profiles`).
		WithArgs("u1").WillReturnError(errors.New("no rows"))
	_, err = repo.LoadDietProfile(context.Background(), "u1")
	require.Error(t, err)
	mock.ExpectQuery(`(?s)SELECT user_id, display_name, points, xp, workouts.*FROM leaderboard`).
		WillReturnError(errors.New("lb"))
	_, err = repo.ListLeaderboard(context.Background())
	require.Error(t, err)
	mock.ExpectExec(`(?s)INSERT INTO leaderboard`).
		WithArgs("u1", "Аня", 1, 1, 1).WillReturnError(errors.New("up"))
	require.Error(t, repo.UpsertLeaderboard(context.Background(), "u1", "Аня", 1, 1, 1))
	mock.ExpectQuery(`(?s)SELECT user_id, display_name, points.*FROM leaderboard`).
		WithArgs("q", "u1").WillReturnError(errors.New("s"))
	_, err = repo.SearchUsers(context.Background(), "q", "u1")
	require.Error(t, err)
	mock.ExpectExec(`(?s)INSERT INTO friend_requests`).
		WithArgs("u1", "u2").WillReturnError(errors.New("fr"))
	require.Error(t, repo.CreateFriendRequest(context.Background(), "u1", "u2"))
	mock.ExpectQuery(`(?s)SELECT fr.id, fr.from_user_id.*FROM friend_requests fr`).
		WithArgs("u2").WillReturnError(errors.New("l"))
	_, err = repo.ListFriendRequests(context.Background(), "u2")
	require.Error(t, err)
	mock.ExpectQuery(`(?s)SELECT from_user_id, status FROM friend_requests`).
		WithArgs(int64(1), "u2").WillReturnError(errors.New("g"))
	_, _, err = repo.GetFriendRequest(context.Background(), 1, "u2")
	require.Error(t, err)
	mock.ExpectExec(`(?s)UPDATE friend_requests SET status`).
		WithArgs("x", int64(1)).WillReturnError(errors.New("u"))
	require.Error(t, repo.UpdateFriendRequestStatus(context.Background(), 1, "x"))
	mock.ExpectExec(`(?s)DELETE FROM friends`).
		WithArgs(int64(1), "u1").WillReturnError(errors.New("d"))
	require.Error(t, repo.DeleteFriend(context.Background(), 1, "u1"))
	mock.ExpectExec(`(?s)INSERT INTO reports`).
		WithArgs("a", "b", "c").WillReturnError(errors.New("r"))
	require.Error(t, repo.CreateReport(context.Background(), "a", "b", "c"))
	mock.ExpectExec(`(?s)DELETE FROM users`).
		WithArgs("u1").WillReturnError(errors.New("a"))
	require.Error(t, repo.DeleteAccount(context.Background(), "u1", nil))
	mock.ExpectQuery(`(?s)INSERT INTO dishes`).
		WithArgs("u1", "n", "s", 1, 1, 1, 1).
		WillReturnError(errors.New("d"))
	_, err = repo.CreateDish(context.Background(), "u1", DishInput{Name: "n", Slot: "s", Kcal: 1, Protein: 1, Fat: 1, Carbs: 1})
	require.Error(t, err)
	mock.ExpectQuery(`(?s)SELECT COUNT\(\*\) FROM dishes`).
		WithArgs("u1").WillReturnError(errors.New("c"))
	_, err = repo.CountDishes(context.Background(), "u1")
	require.Error(t, err)
	mock.ExpectQuery(`(?s)SELECT id, friend_name.*FROM friends`).
		WithArgs("u1").WillReturnError(errors.New("f"))
	_, err = repo.ListFriends(context.Background(), "u1")
	require.Error(t, err)
	mock.ExpectQuery(`(?s)INSERT INTO friends`).
		WithArgs("u1", "n", sql.NullString{String: "f", Valid: true}, "offline").
		WillReturnError(errors.New("f"))
	_, err = repo.CreateFriend(context.Background(), "u1", "n", sql.NullString{String: "f", Valid: true}, "offline")
	require.Error(t, err)
	mock.ExpectQuery(`(?s)SELECT display_name FROM leaderboard`).
		WithArgs("u1").WillReturnError(errors.New("n"))
	assert.Equal(t, "", repo.GetDisplayName(context.Background(), "u1"))
	mock.ExpectQuery(`(?s)SELECT EXISTS\(SELECT 1 FROM friends`).
		WithArgs("u1", "u2").WillReturnError(errors.New("e"))
	assert.True(t, repo.FriendExists(context.Background(), "u1", "u2"))
	mock.ExpectExec(`(?s)INSERT INTO friends`).
		WithArgs("u1", "n", sql.NullString{String: "f", Valid: true}).
		WillReturnError(errors.New("a"))
	require.Error(t, repo.AddFriend(context.Background(), "u1", "n", "f"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGatewayRepository_ListMeals_ScanError(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT id, name.*FROM nutrition_meals`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	_, err := repo.ListMeals(context.Background(), "u1")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGatewayRepository_ListDishes_ScanError(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT.*FROM dishes`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	_, err := repo.ListDishes(context.Background(), "u1", "", "")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGatewayRepository_ListFriends_ScanError(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT.*FROM friends`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	_, err := repo.ListFriends(context.Background(), "u1")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGatewayRepository_UpdatePasswordByEmail_Error(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectExec(`(?s)UPDATE users SET password_hash`).
		WillReturnError(errors.New("db"))
	require.Error(t, repo.UpdatePasswordByEmail(context.Background(), "h", "x"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGatewayRepository_ListLeaderboard_ScanError(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT.*FROM leaderboard`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	_, err := repo.ListLeaderboard(context.Background())
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGatewayRepository_SearchUsers_ScanError(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	_, err := repo.SearchUsers(context.Background(), "q", "u1")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGatewayRepository_ListFriendRequests_ScanError(t *testing.T) {
	repo, mock := newGatewayRepoMock(t)
	mock.ExpectQuery(`(?s)SELECT.*FROM friend_requests`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	_, err := repo.ListFriendRequests(context.Background(), "u1")
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
