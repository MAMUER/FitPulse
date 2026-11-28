package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
)

// GatewayRepository — адаптер доступа к данным для HTTP-хендлеров gateway.
// Вынесен из cmd/gateway, чтобы HTTP-слой не зависел от database/sql.
type GatewayRepository struct {
	db *sql.DB
}

// NewGatewayRepository создаёт репозиторий gateway.
func NewGatewayRepository(db *sql.DB) *GatewayRepository {
	return &GatewayRepository{db: db}
}

// MealRow — строка nutrition_meals.
type MealRow struct {
	ID        int64
	Name      string
	Calories  int
	Time      string
	CreatedAt time.Time
}

// ListMeals возвращает блюда пользователя.
func (r *GatewayRepository) ListMeals(ctx context.Context, userID string) ([]MealRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, calories, meal_time, created_at
		FROM nutrition_meals
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list meals", err)
	}
	defer rows.Close()

	out := make([]MealRow, 0)
	for rows.Next() {
		var m MealRow
		if err := rows.Scan(&m.ID, &m.Name, &m.Calories, &m.Time, &m.CreatedAt); err != nil {
			return nil, apperrors.Internal("failed to scan meal", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CreateMeal добавляет блюдо.
func (r *GatewayRepository) CreateMeal(ctx context.Context, userID, name string, calories int, mealTime string) (MealRow, error) {
	var m MealRow
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO nutrition_meals (user_id, name, calories, meal_time)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, calories, meal_time, created_at`,
		userID, name, calories, mealTime,
	).Scan(&m.ID, &m.Name, &m.Calories, &m.Time, &m.CreatedAt)
	if err != nil {
		return m, apperrors.Internal("failed to create meal", err)
	}
	return m, nil
}

// UpdateMeal обновляет блюдо; возвращает число затронутых строк.
func (r *GatewayRepository) UpdateMeal(ctx context.Context, id int64, userID, name string, calories int, mealTime string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE nutrition_meals SET name = $1, calories = $2, meal_time = $3
		WHERE id = $4 AND user_id = $5`,
		name, calories, mealTime, id, userID)
	if err != nil {
		return 0, apperrors.Internal("failed to update meal", err)
	}
	return res.RowsAffected()
}

// DeleteMeal удаляет блюдо; возвращает число затронутых строк.
func (r *GatewayRepository) DeleteMeal(ctx context.Context, id int64, userID string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM nutrition_meals WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return 0, apperrors.Internal("failed to delete meal", err)
	}
	return res.RowsAffected()
}

// ListDishes возвращает блюда каталога.
func (r *GatewayRepository) ListDishes(ctx context.Context, userID, slot, query string) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, meal_slot, kcal, protein_g, fat_g, carbs_g, image_url
		FROM dishes
		WHERE (owner_user_id IS NULL OR owner_user_id = $1)
		  AND ($2 = '' OR meal_slot = $2 OR meal_slot = 'any')
		  AND ($3 = '' OR name ILIKE '%' || $3 || '%')
		ORDER BY owner_user_id NULLS FIRST, name`, userID, slot, query)
	if err != nil {
		return nil, apperrors.Internal("failed to list dishes", err)
	}
	defer rows.Close()

	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var name, mealSlot, imageURL string
		var kcal, protein, fat, carbs int
		if err := rows.Scan(&id, &name, &mealSlot, &kcal, &protein, &fat, &carbs, &imageURL); err != nil {
			return nil, apperrors.Internal("failed to scan dish", err)
		}
		out = append(out, map[string]interface{}{
			"id": id, "name": name, "meal_slot": mealSlot, "kcal": kcal,
			"protein_g": protein, "fat_g": fat, "carbs_g": carbs, "image_url": imageURL,
		})
	}
	return out, rows.Err()
}

// CountDishes возвращает число собственных блюд пользователя.
func (r *GatewayRepository) CountDishes(ctx context.Context, userID string) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dishes WHERE owner_user_id = $1`, userID).Scan(&count); err != nil {
		return 0, apperrors.Internal("failed to count dishes", err)
	}
	return count, nil
}

// DishInput — параметры нового блюда.
type DishInput struct {
	Name     string
	Slot     string
	ImageURL string
	Kcal     int
	Protein  int
	Fat      int
	Carbs    int
}

// CreateDish добавляет блюдо; возвращает id.
func (r *GatewayRepository) CreateDish(ctx context.Context, userID string, in DishInput) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO dishes (owner_user_id, name, meal_slot, kcal, protein_g, fat_g, carbs_g, image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		userID, in.Name, in.Slot, in.Kcal, in.Protein, in.Fat, in.Carbs, in.ImageURL).Scan(&id)
	if err != nil {
		return 0, apperrors.Internal("failed to create dish", err)
	}
	return id, nil
}

// ListFriends возвращает друзей пользователя.
func (r *GatewayRepository) ListFriends(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, friend_name, friend_user_id, status
		FROM friends WHERE user_id = $1 ORDER BY added_at DESC`, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list friends", err)
	}
	defer rows.Close()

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

// CreateFriend добавляет друга; возвращает id.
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

// DeleteFriend удаляет друга.
func (r *GatewayRepository) DeleteFriend(ctx context.Context, id int64, userID string) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM friends WHERE id = $1 AND user_id = $2`, id, userID); err != nil {
		return apperrors.Internal("failed to delete friend", err)
	}
	return nil
}

// CreateReport сохраняет жалобу.
func (r *GatewayRepository) CreateReport(ctx context.Context, reporterID, reportedID, reason string) error {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO reports (reporter_id, reported_user_id, reason)
		VALUES ($1, $2, $3)`, reporterID, reportedID, reason); err != nil {
		return apperrors.Internal("failed to create report", err)
	}
	return nil
}

// DeleteAccount удаляет пользователя и связанные данные.
func (r *GatewayRepository) DeleteAccount(ctx context.Context, userID string, statements []Statement) error {
	for _, stmt := range statements {
		_, _ = r.db.ExecContext(ctx, stmt.Query, stmt.Args...)
	}
	if _, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", userID); err != nil {
		return apperrors.Internal("failed to delete account", err)
	}
	return nil
}

// Statement — параметризованный запрос для каскадной очистки.
type Statement struct {
	Query string
	Args  []interface{}
}

// GetPasswordHash возвращает хеш пароля пользователя.
func (r *GatewayRepository) GetPasswordHash(ctx context.Context, userID string) (string, error) {
	var hash string
	if err := r.db.QueryRowContext(ctx,
		`SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		return "", err
	}
	return hash, nil
}

// UpdatePasswordHash меняет хеш пароля.
func (r *GatewayRepository) UpdatePasswordHash(ctx context.Context, userID, hash string) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = $1 WHERE id = $2`, hash, userID); err != nil {
		return apperrors.Internal("failed to update password", err)
	}
	return nil
}

// DeleteRefreshTokens отзывав все refresh-токены пользователя.
func (r *GatewayRepository) DeleteRefreshTokens(ctx context.Context, userID string) error {
	if _, err := r.db.ExecContext(ctx,
		`DELETE FROM refresh_tokens WHERE user_id = $1`, userID); err != nil {
		return apperrors.Internal("failed to revoke refresh tokens", err)
	}
	return nil
}

// DietProfileRow — данные профиля для меню.
type DietProfileRow struct {
	Age       int
	Gender    string
	HeightCm  int
	WeightKg  float64
	Nutrition string
	SurveyRaw []byte
}

// LoadDietProfile читает профиль пользователя.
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

// LatestMenstrualPhase возвращает дату начала последнего цикла.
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

// UpdatePasswordByEmail меняет пароль по хешу email.
func (r *GatewayRepository) UpdatePasswordByEmail(ctx context.Context, emailHash, hash string) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = $1 WHERE email_hash = $2`, hash, emailHash); err != nil {
		return apperrors.Internal("failed to update password", err)
	}
	return nil
}

// ListLeaderboard возвращает топ-50 лидерборда.
func (r *GatewayRepository) ListLeaderboard(ctx context.Context) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, display_name, points, xp, workouts
		FROM leaderboard
		ORDER BY points DESC, xp DESC
		LIMIT 50`)
	if err != nil {
		return nil, apperrors.Internal("failed to load leaderboard", err)
	}
	defer rows.Close()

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

// UpsertLeaderboard обновляет запись лидерборда.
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

// SearchUsers ищет пользователей по имени.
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
	defer rows.Close()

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

// CreateFriendRequest создаёт заявку в друзья.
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

// ListFriendRequests возвращает входящие заявки.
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
	defer rows.Close()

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

// GetFriendRequest возвращает отправителя и статус заявки.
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

// UpdateFriendRequestStatus меняет статус заявки.
func (r *GatewayRepository) UpdateFriendRequestStatus(ctx context.Context, id int64, status string) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE friend_requests SET status = $1 WHERE id = $2`, status, id); err != nil {
		return apperrors.Internal("failed to update friend request", err)
	}
	return nil
}

// GetDisplayName возвращает имя пользователя из лидерборда.
func (r *GatewayRepository) GetDisplayName(ctx context.Context, userID string) string {
	var name string
	if err := r.db.QueryRowContext(ctx,
		`SELECT display_name FROM leaderboard WHERE user_id = $1`, userID).Scan(&name); err != nil {
		return ""
	}
	return name
}

// FriendExists проверяет, есть ли пользователь в друзьях.
func (r *GatewayRepository) FriendExists(ctx context.Context, userID, friendID string) bool {
	var exists bool
	if err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM friends WHERE user_id = $1 AND friend_user_id = $2)`,
		userID, friendID).Scan(&exists); err != nil {
		return true
	}
	return exists
}

// AddFriend добавляет друга.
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
