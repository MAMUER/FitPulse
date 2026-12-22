package service

import (
	"context"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/domain/port"
)

const errUserIDRequired = "user_id is required"

type trainingService struct {
	training  port.TrainingRepository
	nutrition port.NutritionRepository
}

func NewTrainingService(training port.TrainingRepository, nutrition port.NutritionRepository) TrainingService {
	return &trainingService{training: training, nutrition: nutrition}
}
func (s *trainingService) GeneratePlan(ctx context.Context, userID, classification string, durationWeeks int, availableDays []int) (*entity.TrainingPlan, error) {
	if userID == "" {
		return nil, apperrors.Validation(errUserIDRequired)
	}
	if classification == "" {
		return nil, apperrors.Validation("classification is required")
	}
	if durationWeeks <= 0 {
		durationWeeks = 4
	}
	if len(availableDays) == 0 {
		availableDays = []int{1, 3, 5}
	}
	plan := &entity.TrainingPlan{
		ID:             generateID(),
		UserID:         userID,
		Classification: classification,
		DurationWeeks:  durationWeeks,
		AvailableDays:  availableDays,
		PlanData:       map[string]interface{}{},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	return s.training.CreatePlan(ctx, plan)
}
func (s *trainingService) GetPlan(ctx context.Context, userID, planID string) (*entity.TrainingPlan, error) {
	if userID == "" || planID == "" {
		return nil, apperrors.Validation("user_id and plan_id are required")
	}
	return s.training.GetPlan(ctx, userID, planID)
}
func (s *trainingService) ListPlans(ctx context.Context, userID string, page, pageSize int) ([]*entity.TrainingPlan, int, error) {
	if userID == "" {
		return nil, 0, apperrors.Validation(errUserIDRequired)
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return s.training.ListPlans(ctx, userID, page, pageSize)
}
func (s *trainingService) CompleteWorkout(ctx context.Context, userID, planID string, rating int, feedback string) error {
	if userID == "" || planID == "" {
		return apperrors.Validation("user_id and plan_id are required")
	}
	return s.training.CompleteWorkout(ctx, userID, planID)
}
func (s *trainingService) GetProgress(ctx context.Context, userID string) (map[string]interface{}, error) {
	if userID == "" {
		return nil, apperrors.Validation(errUserIDRequired)
	}
	return s.training.GetProgress(ctx, userID)
}
func (s *trainingService) GetAchievements(ctx context.Context, userID string) ([]*entity.Achievement, error) {
	if userID == "" {
		return nil, apperrors.Validation(errUserIDRequired)
	}
	return s.training.GetAchievements(ctx, userID)
}
func (s *trainingService) GetDailyWaterGoal(ctx context.Context, userID string) (int, error) {
	if userID == "" {
		return 0, apperrors.Validation(errUserIDRequired)
	}
	return s.nutrition.GetDailyWaterGoal(ctx, userID)
}
func (s *trainingService) SetDailyWaterGoal(ctx context.Context, userID string, glasses int) error {
	if userID == "" {
		return apperrors.Validation(errUserIDRequired)
	}
	return s.nutrition.SetDailyWaterGoal(ctx, userID, glasses)
}
func (s *trainingService) GetWaterIntake(ctx context.Context, userID, date string) (int, error) {
	if userID == "" {
		return 0, apperrors.Validation(errUserIDRequired)
	}
	return s.nutrition.GetWaterIntake(ctx, userID, date)
}
func (s *trainingService) SetWaterIntake(ctx context.Context, userID, date string, glasses int) error {
	if userID == "" {
		return apperrors.Validation(errUserIDRequired)
	}
	return s.nutrition.SetWaterIntake(ctx, userID, date, glasses)
}
func (s *trainingService) ListMealSlots(ctx context.Context, userID string) ([]*entity.MealSlot, error) {
	if userID == "" {
		return nil, apperrors.Validation(errUserIDRequired)
	}
	return s.nutrition.ListMealSlots(ctx, userID)
}
func (s *trainingService) UpdateMealSlot(ctx context.Context, slot *entity.MealSlot) error {
	if slot == nil || slot.UserID == "" {
		return apperrors.Validation("user_id and slot are required")
	}
	return s.nutrition.UpdateMealSlot(ctx, slot)
}
func (s *trainingService) DeleteMealSlot(ctx context.Context, slotID string) error {
	if slotID == "" {
		return apperrors.Validation("slot_id is required")
	}
	return s.nutrition.DeleteMealSlot(ctx, slotID)
}
func (s *trainingService) AddDishToSlot(ctx context.Context, slotID, dishID string, portionGrams int, date, eatenAt string) error {
	if slotID == "" || dishID == "" {
		return apperrors.Validation("slot_id and dish_id are required")
	}
	return s.nutrition.AddDishToSlot(ctx, slotID, dishID, portionGrams, date, eatenAt)
}
func (s *trainingService) RemoveDishFromSlot(ctx context.Context, slotID, dishID string) error {
	if slotID == "" || dishID == "" {
		return apperrors.Validation("slot_id and dish_id are required")
	}
	return s.nutrition.RemoveDishFromSlot(ctx, slotID, dishID)
}
