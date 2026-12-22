package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
)

type GatewayRepository struct {
	db *sql.DB
}

func NewGatewayRepository(db *sql.DB) *GatewayRepository {
	return &GatewayRepository{db: db}
}

type MealRow struct {
	ID        int64
	Name      string
	Calories  int
	Time      string
	Grams     int
	MealSlot  string
	Eaten     bool
	DishID    sql.NullInt64
	CreatedAt time.Time
}

type MealInput struct {
	Name     string
	Calories int
	Time     string
	Grams    int
	MealSlot string
	Eaten    bool
	DishID   sql.NullInt64
}

type PlanGenerationRow struct {
	ID             string
	UserID         string
	Status         string
	PlanID         sql.NullString
	GeneratedAt    sql.NullTime
	NextUpdateAt   sql.NullTime
	ErrorMessage   sql.NullString
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (r *GatewayRepository) ListMeals(ctx context.Context, userID string) ([]MealRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, calories, meal_time, grams, meal_slot, eaten, dish_id, created_at
		FROM nutrition_meals
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list meals", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]MealRow, 0)
	for rows.Next() {
		var m MealRow
		if err := rows.Scan(
			&m.ID, &m.Name, &m.Calories, &m.Time, &m.Grams,
			&m.MealSlot, &m.Eaten, &m.DishID, &m.CreatedAt,
		); err != nil {
			return nil, apperrors.Internal("failed to scan meal", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func (r *GatewayRepository) CreateMeal(ctx context.Context, userID string, in MealInput) (MealRow, error) {
	var m MealRow
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO nutrition_meals
			(user_id, name, calories, meal_time, grams, meal_slot, eaten, dish_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, name, calories, meal_time, grams, meal_slot, eaten, dish_id, created_at`,
		userID, in.Name, in.Calories, in.Time, in.Grams,
		in.MealSlot, in.Eaten, in.DishID,
	).Scan(
		&m.ID, &m.Name, &m.Calories, &m.Time, &m.Grams,
		&m.MealSlot, &m.Eaten, &m.DishID, &m.CreatedAt,
	)
	if err != nil {
		return m, apperrors.Internal("failed to create meal", err)
	}
	return m, nil
}
func (r *GatewayRepository) UpdateMeal(ctx context.Context, id int64, userID string, in MealInput) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE nutrition_meals
		SET name = $1, calories = $2, meal_time = $3, grams = $4,
			meal_slot = $5, eaten = $6, dish_id = $7
		WHERE id = $8 AND user_id = $9`,
		in.Name, in.Calories, in.Time, in.Grams,
		in.MealSlot, in.Eaten, in.DishID, id, userID)
	if err != nil {
		return 0, apperrors.Internal("failed to update meal", err)
	}
	return res.RowsAffected()
}
func (r *GatewayRepository) DeleteMeal(ctx context.Context, id int64, userID string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM nutrition_meals WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return 0, apperrors.Internal("failed to delete meal", err)
	}
	return res.RowsAffected()
}
func (r *GatewayRepository) ListDishes(ctx context.Context, userID, slot, query string) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, meal_slot, kcal, protein_g, fat_g, carbs_g
		FROM dishes
		WHERE (owner_user_id IS NULL OR owner_user_id = $1)
		  AND ($2 = '' OR meal_slot = $2 OR meal_slot = 'any')
		  AND ($3 = '' OR name ILIKE '%' || $3 || '%')
		ORDER BY owner_user_id NULLS FIRST, name`, userID, slot, query)
	if err != nil {
		return nil, apperrors.Internal("failed to list dishes", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var name, mealSlot string
		var kcal, protein, fat, carbs int
		if err := rows.Scan(&id, &name, &mealSlot, &kcal, &protein, &fat, &carbs); err != nil {
			return nil, apperrors.Internal("failed to scan dish", err)
		}
		out = append(out, map[string]interface{}{
			"id": id, "name": name, "meal_slot": mealSlot, "kcal": kcal,
			"protein_g": protein, "fat_g": fat, "carbs_g": carbs,
		})
	}
	return out, rows.Err()
}
func (r *GatewayRepository) CountDishes(ctx context.Context, userID string) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dishes WHERE owner_user_id = $1`, userID).Scan(&count); err != nil {
		return 0, apperrors.Internal("failed to count dishes", err)
	}
	return count, nil
}

type DishInput struct {
	Name    string
	Slot    string
	Kcal    int
	Protein int
	Fat     int
	Carbs   int
}

func (r *GatewayRepository) CreateDish(ctx context.Context, userID string, in DishInput) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO dishes (owner_user_id, name, meal_slot, kcal, protein_g, fat_g, carbs_g)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		userID, in.Name, in.Slot, in.Kcal, in.Protein, in.Fat, in.Carbs).Scan(&id)
	if err != nil {
		return 0, apperrors.Internal("failed to create dish", err)
	}
	return id, nil
}
func (r *GatewayRepository) ListFriends(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, friend_name, friend_user_id, status
		FROM friends WHERE user_id = $1 ORDER BY added_at DESC`, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list friends", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var name string
		var friendID sql.NullString
		var status string
		if err := rows.Scan(&id, &name, &friendID, &status); err != nil {
			return nil, apperrors.Internal("failed to scan friend", err)
		}
		item := map[string]interface{}{"id": id, "friend_name": name, "status": status}
		if friendID.Valid {
			item["friend_user_id"] = friendID.String
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
func (r *GatewayRepository) CreateFriend(ctx context.Context, userID, name string, friendUserID sql.NullString, status string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO friends (user_id, friend_name, friend_user_id, status)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		userID, name, friendUserID, status).Scan(&id)
	if err != nil {
		return 0, apperrors.Internal("failed to create friend", err)
	}
	return id, nil
}
func (r *GatewayRepository) DeleteFriend(ctx context.Context, id int64, userID string) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM friends WHERE id = $1 AND user_id = $2`, id, userID); err != nil {
		return apperrors.Internal("failed to delete friend", err)
	}
	return nil
}
func (r *GatewayRepository) CreateReport(ctx context.Context, reporterID, reportedID, reason string) error {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO reports (reporter_id, reported_user_id, reason)
		VALUES ($1, $2, $3)`, reporterID, reportedID, reason); err != nil {
		return apperrors.Internal("failed to create report", err)
	}
	return nil
}
func (r *GatewayRepository) DeleteAccount(ctx context.Context, userID string, statements []Statement) error {
	for _, stmt := range statements {
		_, _ = r.db.ExecContext(ctx, stmt.Query, stmt.Args...)
	}
	if _, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", userID); err != nil {
		return apperrors.Internal("failed to delete account", err)
	}
	return nil
}

type Statement struct {
	Query string
	Args  []interface{}
}

func (r *GatewayRepository) GetPasswordHash(ctx context.Context, userID string) (string, error) {
	var hash string
	if err := r.db.QueryRowContext(ctx,
		`SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		return "", err
	}
	return hash, nil
}
func (r *GatewayRepository) UpdatePasswordHash(ctx context.Context, userID, hash string) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = $1 WHERE id = $2`, hash, userID); err != nil {
		return apperrors.Internal("failed to update password", err)
	}
	return nil
}
func (r *GatewayRepository) DeleteRefreshTokens(ctx context.Context, userID string) error {
	if _, err := r.db.ExecContext(ctx,
		`DELETE FROM refresh_tokens WHERE user_id = $1`, userID); err != nil {
		return apperrors.Internal("failed to revoke refresh tokens", err)
	}
	return nil
}

type DietProfileRow struct {
	Age       int
	Gender    string
	HeightCm  int
	WeightKg  float64
	Nutrition string
	SurveyRaw []byte
}

func (r *GatewayRepository) LoadDietProfile(ctx context.Context, userID string) (*DietProfileRow, error) {
	row := &DietProfileRow{}
	err := r.db.QueryRowContext(ctx, `
		SELECT age, gender, height_cm, weight_kg, nutrition, survey_data
		FROM user_profiles WHERE user_id = $1`, userID).
		Scan(&row.Age, &row.Gender, &row.HeightCm, &row.WeightKg, &row.Nutrition, &row.SurveyRaw)
	if err != nil {
		return nil, err
	}
	return row, nil
}
func (r *GatewayRepository) LatestMenstrualPhase(ctx context.Context, userID string) string {
	var start string
	err := r.db.QueryRowContext(ctx, `
		SELECT cycle_start_date FROM user_menstrual_cycles
		WHERE user_id = $1
		ORDER BY cycle_start_date DESC
		LIMIT 1`, userID).Scan(&start)
	if err != nil {
		return ""
	}
	return start
}
func (r *GatewayRepository) UserExistsByEmailHash(ctx context.Context, emailHash string) (bool, error) {
	var exists bool
	if err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE email_hash = $1)`, emailHash).Scan(&exists); err != nil {
		return false, apperrors.Internal("failed to check user email", err)
	}
	return exists, nil
}

func (r *GatewayRepository) UpdatePasswordByEmail(ctx context.Context, emailHash, hash string) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = $1 WHERE email_hash = $2`, hash, emailHash); err != nil {
		return apperrors.Internal("failed to update password", err)
	}
	return nil
}
func (r *GatewayRepository) ListLeaderboard(ctx context.Context) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, display_name, points, xp, workouts
		FROM leaderboard
		ORDER BY points DESC, xp DESC
		LIMIT 50`)
	if err != nil {
		return nil, apperrors.Internal("failed to load leaderboard", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, name string
		var points, xp, workouts int
		if err := rows.Scan(&id, &name, &points, &xp, &workouts); err != nil {
			return nil, apperrors.Internal("failed to scan leaderboard", err)
		}
		out = append(out, map[string]interface{}{
			"user_id": id, "display_name": name,
			"points": points, "xp": xp, "workouts": workouts,
		})
	}
	return out, rows.Err()
}
func (r *GatewayRepository) UpsertLeaderboard(ctx context.Context, userID, name string, points, xp, workouts int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO leaderboard (user_id, display_name, points, xp, workouts, updated_at)
		VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id) DO UPDATE SET
		  display_name = EXCLUDED.display_name,
		  points       = EXCLUDED.points,
		  xp           = EXCLUDED.xp,
		  workouts     = EXCLUDED.workouts,
		  updated_at   = CURRENT_TIMESTAMP`,
		userID, name, points, xp, workouts)
	if err != nil {
		return apperrors.Internal("failed to sync leaderboard", err)
	}
	return nil
}
func (r *GatewayRepository) SearchUsers(ctx context.Context, q, userID string) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, display_name, points
		FROM leaderboard
		WHERE display_name ILIKE '%' || $1 || '%' AND user_id <> $2
		ORDER BY points DESC
		LIMIT 20`, q, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to search users", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, name string
		var points int
		if err := rows.Scan(&id, &name, &points); err != nil {
			return nil, apperrors.Internal("failed to scan user", err)
		}
		out = append(out, map[string]interface{}{"user_id": id, "display_name": name, "points": points})
	}
	return out, rows.Err()
}
func (r *GatewayRepository) CreateFriendRequest(ctx context.Context, fromID, toID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO friend_requests (from_user_id, to_user_id, status)
		VALUES ($1, $2, 'pending')
		ON CONFLICT (from_user_id, to_user_id) DO NOTHING`, fromID, toID)
	if err != nil {
		return apperrors.Internal("failed to create friend request", err)
	}
	return nil
}
func (r *GatewayRepository) ListFriendRequests(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT fr.id, fr.from_user_id, COALESCE(l.display_name, '') AS display_name
		FROM friend_requests fr
		LEFT JOIN leaderboard l ON l.user_id = fr.from_user_id
		WHERE fr.to_user_id = $1 AND fr.status = 'pending'
		ORDER BY fr.created_at DESC`, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list friend requests", err)
	}
	defer func() { _ = rows.Close() }()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var fromID, displayName string
		if err := rows.Scan(&id, &fromID, &displayName); err != nil {
			return nil, apperrors.Internal("failed to scan friend request", err)
		}
		out = append(out, map[string]interface{}{
			"id": id, "from_user_id": fromID, "display_name": displayName,
		})
	}
	return out, rows.Err()
}
func (r *GatewayRepository) GetFriendRequest(ctx context.Context, id int64, toID string) (string, string, error) {
	var fromID, status string
	err := r.db.QueryRowContext(ctx,
		`SELECT from_user_id, status FROM friend_requests WHERE id = $1 AND to_user_id = $2`,
		id, toID).Scan(&fromID, &status)
	if err != nil {
		return "", "", err
	}
	return fromID, status, nil
}
func (r *GatewayRepository) UpdateFriendRequestStatus(ctx context.Context, id int64, status string) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE friend_requests SET status = $1 WHERE id = $2`, status, id); err != nil {
		return apperrors.Internal("failed to update friend request", err)
	}
	return nil
}
func (r *GatewayRepository) GetDisplayName(ctx context.Context, userID string) string {
	var name string
	if err := r.db.QueryRowContext(ctx,
		`SELECT display_name FROM leaderboard WHERE user_id = $1`, userID).Scan(&name); err != nil {
		return ""
	}
	return name
}
func (r *GatewayRepository) FriendExists(ctx context.Context, userID, friendID string) bool {
	var exists bool
	if err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM friends WHERE user_id = $1 AND friend_user_id = $2)`,
		userID, friendID).Scan(&exists); err != nil {
		return true
	}
	return exists
}
func (r *GatewayRepository) AddFriend(ctx context.Context, userID, name, friendID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO friends (user_id, friend_name, friend_user_id, status)
		VALUES ($1, $2, $3, 'offline')`,
		userID, name, sql.NullString{String: friendID, Valid: true})
	if err != nil {
		return apperrors.Internal("failed to add friend", err)
	}
	return nil
}

func (r *GatewayRepository) ListMealSlots(ctx context.Context, userID string) ([]*entity.MealSlot, error) {
	query := `
		SELECT id, slot_name, slot_time, is_active, sort_order, created_at
		FROM meal_slots
		WHERE user_id = $1
		ORDER BY sort_order, created_at
	`
	rows, err := r.db.QueryContext(ctx, query, userID) //nolint:rowserrcheck // scan below checks rows.Err
	if err != nil {
		return nil, apperrors.Internal("failed to list meal slots", err)
	}
	defer func() { _ = rows.Close() }()
	var slots []*entity.MealSlot
	for rows.Next() {
		s := &entity.MealSlot{UserID: userID}
		var slotTime []byte
		if err := rows.Scan(&s.ID, &s.SlotName, &slotTime, &s.IsActive, &s.SortOrder, &s.CreatedAt); err != nil {
			return nil, apperrors.Internal("failed to scan meal slot", err)
		}
		if len(slotTime) > 0 {
			if t, perr := time.Parse("15:04:05", string(slotTime)); perr == nil {
				s.SlotTime = &t
			} else if t, perr := time.Parse("15:04", string(slotTime)); perr == nil {
				s.SlotTime = &t
			}
		}
		slots = append(slots, s)
	}
	return slots, rows.Err()
}

func (r *GatewayRepository) CreateMealSlot(ctx context.Context, slot *entity.MealSlot) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO meal_slots (id, user_id, slot_name, slot_time, is_active, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, slot.ID, slot.UserID, slot.SlotName, slot.SlotTime, slot.IsActive, slot.SortOrder)
	if err != nil {
		return apperrors.Internal("failed to create meal slot", err)
	}
	return nil
}

func (r *GatewayRepository) UpdateMealSlot(ctx context.Context, slot *entity.MealSlot) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE meal_slots
		SET slot_time = $1, is_active = $2, sort_order = $3
		WHERE id = $4 AND user_id = $5
	`, slot.SlotTime, slot.IsActive, slot.SortOrder, slot.ID, slot.UserID)
	if err != nil {
		return apperrors.Internal("failed to update meal slot", err)
	}
	return nil
}
func (r *GatewayRepository) DeleteMealSlot(ctx context.Context, slotID string) error {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM meal_entries WHERE meal_slot_id = $1`, slotID).Scan(&count); err != nil {
		return apperrors.Internal("failed to check meal slot usage", err)
	}
	if count > 0 {
		return apperrors.Conflict("meal slot is not empty")
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM meal_slots WHERE id = $1`, slotID)
	if err != nil {
		return apperrors.Internal("failed to delete meal slot", err)
	}
	return nil
}
func (r *GatewayRepository) AddDishToSlot(ctx context.Context, slotID, dishID string, portionGrams int, date, eatenAt string) error {
	var dishInt int
	if _, err := fmt.Sscanf(dishID, "%d", &dishInt); err != nil {
		return apperrors.Validation("invalid dish id")
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO meal_entries (user_id, meal_slot_id, dish_id, date, portion_grams, eaten_at)
		VALUES (
			(SELECT user_id FROM meal_slots WHERE id = $1),
			$1, $2, $3, $4,
			NULLIF($5, '')::time
		)
	`, slotID, dishInt, date, portionGrams, eatenAt)
	if err != nil {
		return apperrors.Internal("failed to add dish to slot", err)
	}
	return nil
}
func (r *GatewayRepository) RemoveDishFromSlot(ctx context.Context, slotID, dishID string) error {
	var dishInt int
	if _, err := fmt.Sscanf(dishID, "%d", &dishInt); err != nil {
		return apperrors.Validation("invalid dish id")
	}
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM meal_entries
		WHERE meal_slot_id = $1 AND dish_id = $2
	`, slotID, dishInt)
	if err != nil {
		return apperrors.Internal("failed to remove dish from slot", err)
	}
	return nil
}
func (r *GatewayRepository) GetWaterIntake(ctx context.Context, userID, date string) (int, error) {
	var glasses int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(glasses, 0) FROM water_intake
		WHERE user_id = $1 AND date = $2
	`, userID, date).Scan(&glasses); err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, apperrors.Internal("failed to get water intake", err)
	}
	return glasses, nil
}
func (r *GatewayRepository) SetWaterIntake(ctx context.Context, userID, date string, glasses int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO water_intake (user_id, glasses, date)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, date) DO UPDATE SET glasses = $2
	`, userID, glasses, date)
	if err != nil {
		return apperrors.Internal("failed to set water intake", err)
	}
	return nil
}
func (r *GatewayRepository) GetDailyWaterGoal(ctx context.Context, userID string) (int, error) {
	var glasses int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(glasses_per_day, 8) FROM daily_water_goal
		WHERE user_id = $1
	`, userID).Scan(&glasses); err != nil {
		if err == sql.ErrNoRows {
			return 8, nil
		}
		return 0, apperrors.Internal("failed to get daily water goal", err)
	}
	return glasses, nil
}
func (r *GatewayRepository) SetDailyWaterGoal(ctx context.Context, userID string, glasses int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO daily_water_goal (user_id, glasses_per_day, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET glasses_per_day = $2, updated_at = NOW()
	`, userID, glasses)
	if err != nil {
		return apperrors.Internal("failed to set daily water goal", err)
	}
	return nil
}

func (r *GatewayRepository) GetPlanGeneration(ctx context.Context, userID string) (*PlanGenerationRow, error) {
	row := &PlanGenerationRow{}
	if err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, status, plan_id, generated_at, next_update_at, error_message, created_at, updated_at
		FROM plan_generations
		WHERE user_id = $1
		ORDER BY updated_at DESC
		LIMIT 1
	`, userID).Scan(
		&row.ID, &row.UserID, &row.Status, &row.PlanID, &row.GeneratedAt, &row.NextUpdateAt, &row.ErrorMessage, &row.CreatedAt, &row.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, apperrors.Internal("failed to get plan generation", err)
	}
	return row, nil
}

func (r *GatewayRepository) CreatePlanGeneration(ctx context.Context, userID string) (*PlanGenerationRow, error) {
	row := &PlanGenerationRow{}
	if err := r.db.QueryRowContext(ctx, `
		INSERT INTO plan_generations (user_id, status, next_update_at, updated_at)
		VALUES ($1, 'pending', NOW(), NOW())
		RETURNING id, user_id, status, plan_id, generated_at, next_update_at, error_message, created_at, updated_at
	`, userID).Scan(
		&row.ID, &row.UserID, &row.Status, &row.PlanID, &row.GeneratedAt, &row.NextUpdateAt, &row.ErrorMessage, &row.CreatedAt, &row.UpdatedAt,
	); err != nil {
		return nil, apperrors.Internal("failed to create plan generation", err)
	}
	return row, nil
}

func (r *GatewayRepository) UpdatePlanGenerationStatus(ctx context.Context, userID, status, planID string, generatedAt, nextUpdateAt *time.Time, errorMessage string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO plan_generations (user_id, status, plan_id, generated_at, next_update_at, error_message, updated_at)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5, NULLIF($6, ''), NOW())
	`, userID, status, planID, generatedAt, nextUpdateAt, errorMessage)
	if err != nil {
		return apperrors.Internal("failed to update plan generation status", err)
	}
	return nil
}

func (r *GatewayRepository) CanGeneratePlan(ctx context.Context, userID string) (bool, error) {
	row, err := r.GetPlanGeneration(ctx, userID)
	if err != nil {
		return false, err
	}
	if row == nil {
		return true, nil
	}
	switch row.Status {
	case "ready", "failed":
		if row.NextUpdateAt.Valid && row.NextUpdateAt.Time.After(time.Now()) {
			return false, nil
		}
		return true, nil
	default: // pending / generating
		return false, nil
	}
}
