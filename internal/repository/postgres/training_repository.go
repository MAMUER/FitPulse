// Package postgres provides PostgreSQL repository implementations.

// Package postgres provides PostgreSQL repository implementations.

package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/domain/port"
	"github.com/MAMUER/project/internal/repository/shared"
)

type TrainingRepository struct {
	db *sql.DB

	stmts map[string]*sql.Stmt
}

func NewTrainingRepository(db *sql.DB) port.TrainingRepository {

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

// DeletePlan удаляет план пользователя.
func (r *TrainingRepository) DeletePlan(ctx context.Context, userID, planID string) error {

	_, err := r.db.ExecContext(ctx, `DELETE FROM training_plans WHERE id = $1 AND user_id = $2`, planID, userID)

	if err != nil {

		return apperrors.Internal("failed to delete training plan", err)

	}

	return nil

}

// GetProfile возвращает профиль пользователя для построения плана.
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

// AvgTemperature возвращает среднюю температуру за 14 дней (0, если данных нет).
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

// WorkoutExists проверяет, была ли тренировка уже выполнена.
func (r *TrainingRepository) WorkoutExists(ctx context.Context, userID, planID, workoutID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM workout_completions
			WHERE user_id = $1 AND training_plan_id = $2 AND workout_id = $3)
	`, userID, planID, workoutID).Scan(&exists)
	if err != nil {
		return false, apperrors.Internal("failed to check workout completion", err)
	}
	return exists, nil
}

// AddWorkoutCompletion сохраняет факт выполнения тренировки.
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

// CountCompletedWorkouts возвращает число выполненных тренировок.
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

// AddAchievement идемпотентно добавляет достижение пользователю.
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

		"total_plans": progress.TotalPlans,

		"completed_workouts": progress.CompletedWorkouts,

		"completion_rate": progress.CompletionRate,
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
