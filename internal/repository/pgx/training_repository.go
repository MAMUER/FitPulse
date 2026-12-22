package pgx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/domain/port"
	"github.com/MAMUER/project/internal/repository/shared"
	"github.com/jackc/pgx/v5"
)

type TrainingRepositoryPGX struct {
	db DB
}

func NewTrainingRepositoryPGX(db DB) *TrainingRepositoryPGX {
	return &TrainingRepositoryPGX{db: db}
}
func (r *TrainingRepositoryPGX) CreatePlan(ctx context.Context, plan *entity.TrainingPlan) (*entity.TrainingPlan, error) {
	planDataJSON, err := json.Marshal(plan.PlanData)
	if err != nil {
		return nil, apperrors.Internal("failed to marshal plan data", err)
	}
	query := `
		INSERT INTO training_plans (id, user_id, classification, duration_weeks, available_days, plan_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`
	err = r.db.QueryRow(ctx, query,
		plan.ID, plan.UserID, plan.Classification, plan.DurationWeeks, plan.AvailableDays,
		planDataJSON, plan.CreatedAt, plan.UpdatedAt,
	).Scan(&plan.ID)
	if err != nil {
		return nil, apperrors.Internal("failed to create training plan", err)
	}
	return plan, nil
}
func (r *TrainingRepositoryPGX) GetPlan(ctx context.Context, userID, planID string) (*entity.TrainingPlan, error) {
	plan := &entity.TrainingPlan{}
	var planDataJSON []byte
	err := r.db.QueryRow(ctx, shared.QueryGetPlan, planID, userID).Scan(
		&plan.ID, &plan.UserID, &plan.Classification, &plan.DurationWeeks,
		&plan.AvailableDays, &planDataJSON, &plan.CreatedAt, &plan.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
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
func (r *TrainingRepositoryPGX) ListPlans(ctx context.Context, userID string, page, pageSize int) ([]*entity.TrainingPlan, int, error) {
	offset := (page - 1) * pageSize
	query := shared.QueryListPlans
	rows, err := r.db.Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list training plans", err)
	}
	defer rows.Close()
	plans, totalCount, err := shared.ScanTrainingPlansPGX(rows)
	if err != nil {
		return nil, 0, err
	}
	return plans, totalCount, nil
}
func (r *TrainingRepositoryPGX) CompleteWorkout(ctx context.Context, userID, planID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE training_plans SET updated_at = $1 WHERE id = $2 AND user_id = $3
	`, time.Now(), planID, userID)
	if err != nil {
		return apperrors.Internal("failed to complete workout", err)
	}
	return nil
}
func (r *TrainingRepositoryPGX) GetProfile(ctx context.Context, userID string) (*port.TrainingProfile, error) {
	p := &port.TrainingProfile{}
	err := r.db.QueryRow(ctx, `
		SELECT age, gender, height_cm, weight_kg FROM user_profiles WHERE user_id = $1
	`, userID).Scan(&p.Age, &p.Gender, &p.HeightCm, &p.WeightKg)
	if err != nil {
		return nil, apperrors.NotFound("user profile not found")
	}
	if err := r.db.QueryRow(ctx, `
		SELECT goal FROM user_goals WHERE user_id = $1 ORDER BY id LIMIT 1
	`, userID).Scan(&p.Goal); err != nil {
		p.Goal = ""
	}
	return p, nil
}
func (r *TrainingRepositoryPGX) AvgTemperature(ctx context.Context, userID string) (float64, error) {
	var avg float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(AVG(value), 0) FROM biometric_data
		WHERE user_id = $1 AND metric_type = 'temperature'
		  AND created_at > NOW() - INTERVAL '14 days'
	`, userID).Scan(&avg)
	if err != nil {
		return 0, apperrors.Internal("failed to average temperature", err)
	}
	return avg, nil
}
func (r *TrainingRepositoryPGX) WorkoutExists(ctx context.Context, userID, planID, workoutID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM workout_completions
			WHERE user_id = $1 AND training_plan_id = $2 AND workout_id = $3)
	`, userID, planID, workoutID).Scan(&exists)
	if err != nil {
		return false, apperrors.Internal("failed to check workout completion", err)
	}
	return exists, nil
}
func (r *TrainingRepositoryPGX) AddWorkoutCompletion(ctx context.Context, userID, planID, workoutID, feedback string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO workout_completions (user_id, training_plan_id, workout_id, completed, completed_at, feedback)
		VALUES ($1, $2, $3, true, NOW(), $4)
	`, userID, planID, workoutID, feedback)
	if err != nil {
		return apperrors.Internal("failed to save workout completion", err)
	}
	return nil
}
func (r *TrainingRepositoryPGX) CountCompletedWorkouts(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM workout_completions WHERE user_id = $1 AND completed = true
	`, userID).Scan(&count)
	if err != nil {
		return 0, apperrors.Internal("failed to count completed workouts", err)
	}
	return count, nil
}
func (r *TrainingRepositoryPGX) AddAchievement(ctx context.Context, userID, achievementID string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_achievements (user_id, achievement_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, achievement_id) DO NOTHING
	`, userID, achievementID)
	if err != nil {
		return apperrors.Internal("failed to add achievement", err)
	}
	return nil
}
func (r *TrainingRepositoryPGX) GetAchievementIDByCode(ctx context.Context, code string) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		SELECT id FROM achievements WHERE code = $1
	`, code).Scan(&id)
	if err != nil {
		return "", apperrors.Internal("failed to get achievement id by code", err)
	}
	return id, nil
}
func (r *TrainingRepositoryPGX) GetProgress(ctx context.Context, userID string) (map[string]interface{}, error) {
	var totalPlans, completedWorkouts int
	err := r.db.QueryRow(ctx, shared.QueryGetProgress, userID).Scan(&totalPlans, &completedWorkouts)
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
func (r *TrainingRepositoryPGX) GetAchievements(ctx context.Context, userID string) ([]*entity.Achievement, error) {
	rows, err := r.db.Query(ctx, shared.QueryGetAchievements, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to get achievements", err)
	}
	defer rows.Close()
	return shared.ScanAchievementsPGX(rows)
}
func (r *TrainingRepositoryPGX) CreateAchievement(ctx context.Context, achievement *entity.Achievement) (*entity.Achievement, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO achievements (id, user_id, type, title, description, earned_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, achievement.ID, achievement.UserID, achievement.Type, achievement.Title, achievement.Description, achievement.EarnedAt).Scan(&achievement.ID)
	if err != nil {
		return nil, apperrors.Internal("failed to create achievement", err)
	}
	return achievement, nil
}
func (r *TrainingRepositoryPGX) DeletePlan(ctx context.Context, userID, planID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM training_plans WHERE id = $1 AND user_id = $2`, planID, userID)
	if err != nil {
		return apperrors.Internal("failed to delete plan", err)
	}
	return nil
}
func (r *TrainingRepositoryPGX) UpdatePlan(ctx context.Context, plan *entity.TrainingPlan) (*entity.TrainingPlan, error) {
	err := r.db.QueryRow(ctx, `
		UPDATE training_plans SET classification = $1, duration_weeks = $2, available_days = $3, updated_at = $4
		WHERE id = $5 AND user_id = $6
		RETURNING id, user_id, classification, duration_weeks, available_days, created_at, updated_at
	`, plan.Classification, plan.DurationWeeks, plan.AvailableDays, time.Now(),
		plan.ID, plan.UserID,
	).Scan(&plan.ID, &plan.UserID, &plan.Classification, &plan.DurationWeeks, &plan.AvailableDays, &plan.CreatedAt, &plan.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("training plan not found")
		}
		return nil, apperrors.Internal("failed to update training plan", err)
	}
	return plan, nil
}

func (r *TrainingRepositoryPGX) ListMealSlots(ctx context.Context, userID string) ([]*entity.MealSlot, error) {
	query := `
		SELECT id, slot_name, slot_time, is_active, sort_order, created_at
		FROM meal_slots
		WHERE user_id = $1
		ORDER BY sort_order, created_at
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list meal slots", err)
	}
	defer rows.Close()
	var slots []*entity.MealSlot
	for rows.Next() {
		s := &entity.MealSlot{UserID: userID}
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
		slots = append(slots, s)
	}
	return slots, rows.Err()
}

func (r *TrainingRepositoryPGX) CreateMealSlot(ctx context.Context, slot *entity.MealSlot) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO meal_slots (id, user_id, slot_name, slot_time, is_active, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, slot.ID, slot.UserID, slot.SlotName, slot.SlotTime, slot.IsActive, slot.SortOrder)
	if err != nil {
		return apperrors.Internal("failed to create meal slot", err)
	}
	return nil
}

func (r *TrainingRepositoryPGX) UpdateMealSlot(ctx context.Context, slot *entity.MealSlot) error {
	_, err := r.db.Exec(ctx, `
		UPDATE meal_slots
		SET slot_time = $1, is_active = $2, sort_order = $3
		WHERE id = $4 AND user_id = $5
	`, slot.SlotTime, slot.IsActive, slot.SortOrder, slot.ID, slot.UserID)
	if err != nil {
		return apperrors.Internal("failed to update meal slot", err)
	}
	return nil
}

func (r *TrainingRepositoryPGX) DeleteMealSlot(ctx context.Context, slotID string) error {
	var count int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM meal_entries WHERE meal_slot_id = $1`, slotID).Scan(&count)
	if err != nil {
		return apperrors.Internal("failed to check meal slot usage", err)
	}
	if count > 0 {
		return apperrors.Conflict("meal slot is not empty")
	}
	_, err = r.db.Exec(ctx, `DELETE FROM meal_slots WHERE id = $1`, slotID)
	if err != nil {
		return apperrors.Internal("failed to delete meal slot", err)
	}
	return nil
}

func (r *TrainingRepositoryPGX) AddDishToSlot(ctx context.Context, slotID, dishID string, portionGrams int, date, eatenAt string) error {
	var dishInt int
	if _, err := fmt.Sscanf(dishID, "%d", &dishInt); err != nil {
		return apperrors.Validation("invalid dish id")
	}
	_, err := r.db.Exec(ctx, `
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

func (r *TrainingRepositoryPGX) RemoveDishFromSlot(ctx context.Context, slotID, dishID string) error {
	var dishInt int
	if _, err := fmt.Sscanf(dishID, "%d", &dishInt); err != nil {
		return apperrors.Validation("invalid dish id")
	}
	_, err := r.db.Exec(ctx, `
		DELETE FROM meal_entries
		WHERE meal_slot_id = $1 AND dish_id = $2
	`, slotID, dishInt)
	if err != nil {
		return apperrors.Internal("failed to remove dish from slot", err)
	}
	return nil
}

func (r *TrainingRepositoryPGX) GetWaterIntake(ctx context.Context, userID, date string) (int, error) {
	var glasses int
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(glasses, 0) FROM water_intake
		WHERE user_id = $1 AND date = $2
	`, userID, date).Scan(&glasses)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, apperrors.Internal("failed to get water intake", err)
	}
	return glasses, nil
}

func (r *TrainingRepositoryPGX) SetWaterIntake(ctx context.Context, userID, date string, glasses int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO water_intake (user_id, glasses, date)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, date) DO UPDATE SET glasses = $2
	`, userID, glasses, date)
	if err != nil {
		return apperrors.Internal("failed to set water intake", err)
	}
	return nil
}

func (r *TrainingRepositoryPGX) GetDailyWaterGoal(ctx context.Context, userID string) (int, error) {
	var glasses int
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(glasses_per_day, 8) FROM daily_water_goal
		WHERE user_id = $1
	`, userID).Scan(&glasses)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 8, nil
		}
		return 0, apperrors.Internal("failed to get daily water goal", err)
	}
	return glasses, nil
}

func (r *TrainingRepositoryPGX) SetDailyWaterGoal(ctx context.Context, userID string, glasses int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO daily_water_goal (user_id, glasses_per_day, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET glasses_per_day = $2, updated_at = NOW()
	`, userID, glasses)
	if err != nil {
		return apperrors.Internal("failed to set daily water goal", err)
	}
	return nil
}
