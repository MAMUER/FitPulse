package shared

const (
	TrainingPlanColumns      = "id, user_id, classification, duration_weeks, available_days, plan_data, created_at, updated_at"
	TrainingPlanColumnsTotal = "id, user_id, classification, duration_weeks, available_days, plan_data, created_at, updated_at, COUNT(*) OVER() AS total_count"
	QueryGetPlan             = "SELECT id, user_id, classification, duration_weeks, COALESCE(available_days, '{}'), plan_data, created_at, updated_at FROM training_plans WHERE id = NULLIF($1,'')::uuid AND ($2 = '' OR user_id = NULLIF($2,'')::uuid)"
	QueryListPlans           = "SELECT " + TrainingPlanColumnsTotal + " FROM training_plans WHERE user_id = NULLIF($1,'')::uuid ORDER BY created_at DESC LIMIT $2 OFFSET $3"
	QueryGetProgress         = "SELECT COUNT(*) as total_plans, COUNT(CASE WHEN updated_at > created_at THEN 1 END) as completed_workouts FROM training_plans WHERE user_id = NULLIF($1,'')::uuid"
	QueryGetAchievements     = "SELECT id, user_id, type, title, description, earned_at FROM achievements WHERE user_id = NULLIF($1,'')::uuid ORDER BY earned_at DESC"
)
