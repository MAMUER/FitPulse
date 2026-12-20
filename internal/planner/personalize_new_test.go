package planner

import (
	"testing"

	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyEquipment_NoWeights(t *testing.T) {
	adj := &Adjustment{IntensityFactor: 1.0, SetsFactor: 1.0}
	note := func(format string, args ...interface{}) {}
	applyEquipment(adj, []string{"Гантели 2–5 кг", "Штанга с блинами"}, note)
	assert.InDelta(t, 1.0, adj.IntensityFactor, 1e-9)
	assert.InDelta(t, 1.0, adj.SetsFactor, 1e-9)
}

func TestApplyEquipment_NoInventory(t *testing.T) {
	adj := &Adjustment{IntensityFactor: 1.0, SetsFactor: 1.0}
	notes := []string{}
	note := func(format string, args ...interface{}) {
		notes = append(notes, format)
	}
	applyEquipment(adj, []string{"Нет инвентаря", "None"}, note)
	assert.InDelta(t, 0.9, adj.IntensityFactor, 1e-9)
	assert.InDelta(t, 0.9, adj.SetsFactor, 1e-9)
	assert.NotEmpty(t, notes)
}

func TestApplyEquipment_Empty(t *testing.T) {
	adj := &Adjustment{IntensityFactor: 1.0, SetsFactor: 1.0}
	applyEquipment(adj, nil, func(format string, args ...interface{}) {})
	assert.InDelta(t, 1.0, adj.IntensityFactor, 1e-9)
	assert.InDelta(t, 1.0, adj.SetsFactor, 1e-9)
}

func TestApplyTrainingHours_30min(t *testing.T) {
	adj := &Adjustment{DurationFactor: 1.0}
	notes := []string{}
	note := func(format string, args ...interface{}) {
		notes = append(notes, format)
	}
	applyTrainingHours(adj, 30, note)
	assert.InDelta(t, 0.75, adj.DurationFactor, 1e-9)
	assert.NotEmpty(t, notes)
}

func TestApplyTrainingHours_45min(t *testing.T) {
	adj := &Adjustment{DurationFactor: 1.0}
	applyTrainingHours(adj, 45, func(format string, args ...interface{}) {})
	assert.InDelta(t, 0.9, adj.DurationFactor, 1e-9)
}

func TestApplyTrainingHours_90min(t *testing.T) {
	adj := &Adjustment{DurationFactor: 1.0, SetsFactor: 1.0}
	applyTrainingHours(adj, 90, func(format string, args ...interface{}) {})
	assert.InDelta(t, 1.1, adj.DurationFactor, 1e-9)
	assert.InDelta(t, 1.1, adj.SetsFactor, 1e-9)
}

func TestApplyTrainingHours_Zero(t *testing.T) {
	adj := &Adjustment{DurationFactor: 1.0}
	applyTrainingHours(adj, 0, func(format string, args ...interface{}) {})
	assert.InDelta(t, 1.0, adj.DurationFactor, 1e-9)
}

func TestWeightRecommendation_MuscleGainWithWeights(t *testing.T) {
	w := WeightRecommendation("muscle_gain", []string{"Гантели", "Штанга"}, nil)
	assert.Contains(t, w, "70–85% 1ПМ")
}

func TestWeightRecommendation_WeightLossWithWeights(t *testing.T) {
	w := WeightRecommendation("weight_loss", []string{"Гантели"}, nil)
	assert.Contains(t, w, "2–5 кг")
}

func TestWeightRecommendation_OrthopedicRestriction(t *testing.T) {
	w := WeightRecommendation("general_health", []string{"Гантели"}, []string{"Ортопедическое ограничение"})
	assert.Contains(t, w, "собственный вес")
}

func TestWeightRecommendation_NoWeights(t *testing.T) {
	w := WeightRecommendation("general_health", []string{"Нет инвентаря"}, nil)
	assert.Contains(t, w, "собственный вес")
}

func TestHardeningProtocol_Beginner(t *testing.T) {
	steps := HardeningProtocol("beginner", "warm")
	require.Len(t, steps, 3)
	assert.Contains(t, steps[0], "тёплый душ")
}

func TestHardeningProtocol_Advanced(t *testing.T) {
	steps := HardeningProtocol("advanced", "cold")
	require.Len(t, steps, 3)
	assert.Contains(t, steps[2], "снегом/льдом")
}

func TestMorningExerciseProtocol_FullBody(t *testing.T) {
	steps := MorningExerciseProtocol(10, "full body")
	require.Len(t, steps, 4)
	assert.NotEmpty(t, steps[0])
}

func TestPersonalize_EquipmentAndHours(t *testing.T) {
	adj := Personalize(PersonalizationInput{
		Age: 30, WeightKg: 75, HeightCm: 180,
		EquipmentInventory:  []string{"Нет инвентаря"},
		TrainingHoursPerDay: 30,
	})
	assert.InDelta(t, 0.9, adj.IntensityFactor, 1e-9) // equipment no weights ×0.9
	assert.InDelta(t, 0.75, adj.DurationFactor, 1e-9) // 30 min ×0.75
	assert.NotEmpty(t, adj.Notes)
}

func TestPersonalizationFromUser_NewSurveyFields(t *testing.T) {
	user := &entity.User{Age: 32, Gender: "female", WeightKg: 62, HeightCm: 170}
	survey := map[string]interface{}{
		"training_location":         []interface{}{"Дома", "Home"},
		"equipment_inventory":       []interface{}{"Гантели", "Коврик"},
		"training_hours_per_day":    "45 мин",
		"food_budget":               "Эконом",
		"hardening_enabled":         true,
		"hardening_level":           "beginner",
		"morning_exercise_enabled":  true,
		"morning_exercise_duration": "10 мин",
		"program_type":              "week",
	}
	in := PersonalizationFromUser(user, survey, nil)
	assert.Equal(t, []string{"Дома", "Home"}, in.TrainingLocation)
	assert.Equal(t, []string{"Гантели", "Коврик"}, in.EquipmentInventory)
	assert.InDelta(t, 45.0, in.TrainingHoursPerDay, 1e-9)
	assert.Equal(t, "Эконом", in.FoodBudget)
	assert.True(t, in.HardeningEnabled)
	assert.Equal(t, "beginner", in.HardeningLevel)
	assert.True(t, in.MorningExerciseEnabled)
	assert.InDelta(t, 10.0, in.MorningExerciseDuration, 1e-9)
	assert.Equal(t, "week", in.ProgramType)
}

func TestGeneratePlanFromTemplate_EquipmentNote(t *testing.T) {
	user := &entity.User{Age: 30, Gender: "male", WeightKg: 75, HeightCm: 180}
	plan, weeks, err := GeneratePlanFromTemplate(
		"endurance_basic",
		user,
		map[string]interface{}{"equipment_inventory": []interface{}{"Нет инвентаря"}},
		nil,
		PlanConstraints{DurationWeeks: 1, AvailableDays: []int{1, 3}},
	)
	require.NoError(t, err)
	require.NotNil(t, plan)
	assert.NotEmpty(t, plan.PlanData["personalization"])
	for _, week := range weeks {
		for _, day := range week.Days {
			for _, ex := range day.Exercises {
				assert.NotEmpty(t, ex.WeightRecommendation)
			}
		}
	}
}

func TestGeneratePlanFromTemplate_TrainingHours(t *testing.T) {
	user := &entity.User{Age: 30, Gender: "male", WeightKg: 75, HeightCm: 180}
	plan, _, err := GeneratePlanFromTemplate(
		"endurance_basic",
		user,
		map[string]interface{}{"training_hours_per_day": "90 мин"},
		nil,
		PlanConstraints{DurationWeeks: 1, AvailableDays: []int{1, 3}},
	)
	require.NoError(t, err)
	require.NotNil(t, plan)
	assert.Greater(t, plan.DurationWeeks, 0)
}

func TestGenerateHardeningPlan(t *testing.T) {
	plan := GenerateHardeningPlan("beginner", "warm", 7)
	require.NotNil(t, plan)
	assert.Equal(t, "beginner", plan.Level)
	assert.Equal(t, "warm", plan.StartTemp)
	assert.Len(t, plan.CalendarDays, 7)
	assert.NotEmpty(t, plan.DailySteps)
	assert.NotEmpty(t, plan.CalendarDays[0].StepText)
}

func TestGenerateMorningExercisePlan(t *testing.T) {
	plan := GenerateMorningExercisePlan(10, "full body", 7)
	require.NotNil(t, plan)
	assert.InDelta(t, 10.0, plan.DurationMinutes, 1e-9)
	assert.Equal(t, "full body", plan.Focus)
	assert.Len(t, plan.DailySteps, 4)
}

func TestSurveyBool(t *testing.T) {
	assert.True(t, surveyBool(map[string]interface{}{"x": true}, "x"))
	assert.True(t, surveyBool(map[string]interface{}{"x": "true"}, "x"))
	assert.True(t, surveyBool(map[string]interface{}{"x": "yes"}, "x"))
	assert.True(t, surveyBool(map[string]interface{}{"x": "да"}, "x"))
	assert.True(t, surveyBool(map[string]interface{}{"x": float64(1)}, "x"))
	assert.False(t, surveyBool(map[string]interface{}{"x": false}, "x"))
	assert.False(t, surveyBool(map[string]interface{}{"x": "no"}, "x"))
	assert.False(t, surveyBool(map[string]interface{}{}, "x"))
}

func TestWeightRecommendation_NoWeightsForMuscleGainAndLoss(t *testing.T) {
	muscle := WeightRecommendation("muscle_gain", nil, nil)
	assert.Contains(t, muscle, "собственный вес")
	loss := WeightRecommendation("weight_loss", nil, nil)
	assert.Contains(t, loss, "циркулярная тренировка")
}

func TestWeightRecommendation_GeneralHealthWithWeights(t *testing.T) {
	rec := WeightRecommendation("general_health", []string{"Гантели 3 кг"}, nil)
	assert.Contains(t, rec, "3–8 кг")
}

func TestHardeningProtocol_IntermediateAndDefault(t *testing.T) {
	intermediate := HardeningProtocol("intermediate", "cool")
	require.Len(t, intermediate, 3)
	assert.Contains(t, intermediate[0], "20–22°C")

	fallback := HardeningProtocol("unknown", "warm")
	require.Len(t, fallback, 2)
	assert.Contains(t, fallback[0], "35–38°C")
}

func TestMorningExerciseProtocol_MobilityAndStretching(t *testing.T) {
	mobility := MorningExerciseProtocol(12, "mobility")
	require.Len(t, mobility, 4)
	assert.Contains(t, mobility[0], "Шейные вращения")

	stretching := MorningExerciseProtocol(12, "stretching")
	require.Len(t, stretching, 4)
	assert.Contains(t, stretching[0], "Наклоны вперёд")
}
