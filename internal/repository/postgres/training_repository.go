package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/domain/port"
	"github.com/MAMUER/project/internal/repository/shared"
)

type TrainingRepository struct {
	db    *sql.DB
	stmts map[string]*sql.Stmt
}

func NewTrainingRepository(db *sql.DB) *TrainingRepository {
	repo := &TrainingRepository{db: db}
	repo.prepareStatements()
	return repo
}
func (r *TrainingRepository) prepareStatements() {
	r.stmts = map[string]*sql.Stmt{}
	var err error
	if r.stmts["getPlan"], err = r.db.PrepareContext(context.Background(), shared.QueryGetPlan); err != nil {
		panic(err)
	}
	if r.stmts["listPlans"], err = r.db.PrepareContext(context.Background(), shared.QueryListPlans); err != nil {
		panic(err)
	}
	if r.stmts["getProgress"], err = r.db.PrepareContext(context.Background(), shared.QueryGetProgress); err != nil {
		panic(err)
	}
}
func (r *TrainingRepository) CreatePlan(ctx context.Context, plan *entity.TrainingPlan) (*entity.TrainingPlan, error) {
	planDataJSON, err := json.Marshal(plan.PlanData)
	if err != nil {
		return nil, apperrors.Internal("failed to marshal plan data", err)
	}
	query := `
		INSERT INTO training_plans (id, user_id, classification, duration_weeks, available_days, plan_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`
	err = r.db.QueryRowContext(ctx, query,
		plan.ID, plan.UserID, plan.Classification, plan.DurationWeeks, plan.AvailableDays,
		planDataJSON, plan.CreatedAt, plan.UpdatedAt,
	).Scan(&plan.ID)
	if err != nil {
		return nil, apperrors.Internal("failed to create training plan", err)
	}
	return plan, nil
}
func (r *TrainingRepository) GetPlan(ctx context.Context, userID, planID string) (*entity.TrainingPlan, error) {
	plan := &entity.TrainingPlan{}
	var planDataJSON []byte
	query := shared.QueryGetPlan
	var err error
	if stmt := r.stmts["getPlan"]; stmt != nil {
		err = stmt.QueryRowContext(ctx, planID, userID).Scan(
			&plan.ID, &plan.UserID, &plan.Classification, &plan.DurationWeeks,
			&plan.AvailableDays, &planDataJSON, &plan.CreatedAt, &plan.UpdatedAt,
		)
	} else {
		err = r.db.QueryRowContext(ctx, query, planID, userID).Scan(
			&plan.ID, &plan.UserID, &plan.Classification, &plan.DurationWeeks,
			&plan.AvailableDays, &planDataJSON, &plan.CreatedAt, &plan.UpdatedAt,
		)
	}
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperrors.NotFound("training plan not found")
		}
		return nil, apperrors.Internal("failed to get training plan", err)
	}
	if len(planDataJSON) > 0 {
		if err := json.Unmarshal(planDataJSON, &plan.PlanData); err != nil {
			return nil, apperrors.Internal("failed to unmarshal plan data", err)
		}
	}
	return plan, nil
}
func (r *TrainingRepository) ListPlans(ctx context.Context, userID string, page, pageSize int) ([]*entity.TrainingPlan, int, error) {
	offset := (page - 1) * pageSize
	query := shared.QueryListPlans
	var rows *sql.Rows
	var err error
	if stmt := r.stmts["listPlans"]; stmt != nil {
		rows, err = stmt.QueryContext(ctx, userID, pageSize, offset) //nolint:rowserrcheck // ScanTrainingPlans checks rows.Err internally
	} else {
		rows, err = r.db.QueryContext(ctx, query, userID, pageSize, offset) //nolint:rowserrcheck // ScanTrainingPlans checks rows.Err internally
	}
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list training plans", err)
	}
	defer shared.CloseRows(rows)
	return shared.ScanTrainingPlans(rows)
}
func (r *TrainingRepository) CompleteWorkout(ctx context.Context, userID, planID string) error {
	query := `
		UPDATE training_plans SET updated_at = $1 WHERE id = $2 AND user_id = $3
	`
	_, err := r.db.ExecContext(ctx, query, time.Now(), planID, userID)
	if err != nil {
		return apperrors.Internal("failed to complete workout", err)
	}
	return nil
}
func (r *TrainingRepository) DeletePlan(ctx context.Context, userID, planID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM training_plans WHERE id = NULLIF($1,'')::uuid AND user_id = NULLIF($2,'')::uuid`, planID, userID)
	if err != nil {
		return apperrors.Internal("failed to delete training plan", err)
	}
	return nil
}
func (r *TrainingRepository) GetProfile(ctx context.Context, userID string) (*port.TrainingProfile, error) {
	p := &port.TrainingProfile{}
	err := r.db.QueryRowContext(ctx, `
		SELECT age, gender, height_cm, weight_kg FROM user_profiles WHERE user_id = $1
	`, userID).Scan(&p.Age, &p.Gender, &p.HeightCm, &p.WeightKg)
	if err != nil {
		return nil, apperrors.NotFound("user profile not found")
	}
	if err := r.db.QueryRowContext(ctx, `
		SELECT goal FROM user_goals WHERE user_id = $1 ORDER BY id LIMIT 1
	`, userID).Scan(&p.Goal); err != nil {
		p.Goal = ""
	}
	return p, nil
}
func (r *TrainingRepository) AvgTemperature(ctx context.Context, userID string) (float64, error) {
	var avg float64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(AVG(value), 0) FROM biometric_data
		WHERE user_id = $1 AND metric_type = 'temperature'
		  AND created_at > NOW() - INTERVAL '14 days'
	`, userID).Scan(&avg)
	if err != nil {
		return 0, apperrors.Internal("failed to average temperature", err)
	}
	return avg, nil
}
func (r *TrainingRepository) WorkoutExists(ctx context.Context, userID, planID, workoutID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM workout_completions
			WHERE user_id = NULLIF($1,'')::uuid AND training_plan_id = NULLIF($2,'')::uuid AND workout_id = $3)
	`, userID, planID, workoutID).Scan(&exists)
	if err != nil {
		return false, apperrors.Internal("failed to check workout completion", err)
	}
	return exists, nil
}
func (r *TrainingRepository) AddWorkoutCompletion(ctx context.Context, userID, planID, workoutID, feedback string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO workout_completions (user_id, training_plan_id, workout_id, completed, completed_at, feedback)
		VALUES ($1, $2, $3, true, NOW(), $4)
	`, userID, planID, workoutID, feedback)
	if err != nil {
		return apperrors.Internal("failed to save workout completion", err)
	}
	return nil
}
func (r *TrainingRepository) CountCompletedWorkouts(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM workout_completions WHERE user_id = $1 AND completed = true
	`, userID).Scan(&count)
	if err != nil {
		return 0, apperrors.Internal("failed to count completed workouts", err)
	}
	return count, nil
}
func (r *TrainingRepository) AddAchievement(ctx context.Context, userID, achievementID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_achievements (user_id, achievement_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, achievement_id) DO NOTHING
	`, userID, achievementID)
	if err != nil {
		return apperrors.Internal("failed to add achievement", err)
	}
	return nil
}
func (r *TrainingRepository) GetAchievementIDByCode(ctx context.Context, code string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, `
		SELECT id FROM achievements WHERE code = $1
	`, code).Scan(&id)
	if err != nil {
		return "", apperrors.Internal("failed to get achievement id by code", err)
	}
	return id, nil
}
func (r *TrainingRepository) GetProgress(ctx context.Context, userID string) (map[string]interface{}, error) {
	query := shared.QueryGetProgress
	var totalPlans, completedWorkouts int
	var err error
	if stmt := r.stmts["getProgress"]; stmt != nil {
		err = stmt.QueryRowContext(ctx, userID).Scan(&totalPlans, &completedWorkouts)
	} else {
		err = r.db.QueryRowContext(ctx, query, userID).Scan(&totalPlans, &completedWorkouts)
	}
	if err != nil {
		return nil, apperrors.Internal("failed to get progress", err)
	}
	progress := shared.ScanTrainingProgress(totalPlans, completedWorkouts)
	return map[string]interface{}{
		"total_plans":        progress.TotalPlans,
		"completed_workouts": progress.CompletedWorkouts,
		"completion_rate":    progress.CompletionRate,
	}, nil
}
func (r *TrainingRepository) GetAchievements(ctx context.Context, userID string) ([]*entity.Achievement, error) {
	query := shared.QueryGetAchievements
	rows, err := r.db.QueryContext(ctx, query, userID) //nolint:rowserrcheck // ScanAchievements checks rows.Err internally
	if err != nil {
		return nil, apperrors.Internal("failed to get achievements", err)
	}
	defer shared.CloseRows(rows)
	achievements, err := shared.ScanAchievements(rows)
	if err != nil {
		return nil, err
	}
	return achievements, nil
}

func (r *TrainingRepository) ListMealSlots(ctx context.Context, userID string) ([]*entity.MealSlot, error) {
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
	defer shared.CloseRows(rows)
	var slots []*entity.MealSlot
	for rows.Next() {
		s := &entity.MealSlot{}
		var slotTime []byte
		if err := rows.Scan(&s.ID, &s.SlotName, &slotTime, &s.IsActive, &s.SortOrder, &s.CreatedAt); err != nil {
			return nil, apperrors.Internal("failed to scan meal slot", err)
		}
		if len(slotTime) > 0 {
			t, parseErr := time.Parse("15:04:05", string(slotTime))
			if parseErr != nil {
				t, parseErr = time.Parse("15:04", string(slotTime))
			}
			if parseErr == nil {
				s.SlotTime = &t
			}
		}
		s.UserID = userID
		slots = append(slots, s)
	}
	return slots, rows.Err()
}

func (r *TrainingRepository) CreateMealSlot(ctx context.Context, slot *entity.MealSlot) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO meal_slots (id, user_id, slot_name, slot_time, is_active, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, slot.ID, slot.UserID, slot.SlotName, slot.SlotTime, slot.IsActive, slot.SortOrder)
	if err != nil {
		return apperrors.Internal("failed to create meal slot", err)
	}
	return nil
}

func (r *TrainingRepository) UpdateMealSlot(ctx context.Context, slot *entity.MealSlot) error {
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

func (r *TrainingRepository) DeleteMealSlot(ctx context.Context, slotID string) error {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM meal_entries WHERE meal_slot_id = $1`, slotID).Scan(&count)
	if err != nil {
		return apperrors.Internal("failed to check meal slot usage", err)
	}
	if count > 0 {
		return apperrors.Conflict("meal slot is not empty")
	}
	_, err = r.db.ExecContext(ctx, `DELETE FROM meal_slots WHERE id = $1`, slotID)
	if err != nil {
		return apperrors.Internal("failed to delete meal slot", err)
	}
	return nil
}

func (r *TrainingRepository) AddDishToSlot(ctx context.Context, slotID, dishID string, portionGrams int, date, eatenAt string) error {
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

func (r *TrainingRepository) RemoveDishFromSlot(ctx context.Context, slotID, dishID string) error {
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

func (r *TrainingRepository) GetWaterIntake(ctx context.Context, userID, date string) (int, error) {
	var glasses int
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(glasses, 0) FROM water_intake
		WHERE user_id = $1 AND date = $2
	`, userID, date).Scan(&glasses)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, apperrors.Internal("failed to get water intake", err)
	}
	return glasses, nil
}

func (r *TrainingRepository) SetWaterIntake(ctx context.Context, userID, date string, glasses int) error {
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

func (r *TrainingRepository) GetDailyWaterGoal(ctx context.Context, userID string) (int, error) {
	var glasses int
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(glasses_per_day, 8) FROM daily_water_goal
		WHERE user_id = $1
	`, userID).Scan(&glasses)
	if err != nil {
		if err == sql.ErrNoRows {
			return 8, nil
		}
		return 0, apperrors.Internal("failed to get daily water goal", err)
	}
	return glasses, nil
}

func (r *TrainingRepository) SetDailyWaterGoal(ctx context.Context, userID string, glasses int) error {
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
