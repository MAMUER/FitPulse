package planner

import (
	"testing"

	"github.com/MAMUER/project/internal/templates"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeGANVector_EmptyUsesDefaults(t *testing.T) {
	p := DecodeGANVector(nil)
	assert.Equal(t, 0.5, p.Intensity)
	assert.Equal(t, 45, p.DurationMinutes)
	assert.Equal(t, 3, p.SessionsPerWeek)
	assert.Equal(t, 3, p.Sets)
	assert.Equal(t, 12, p.Reps)
	assert.Equal(t, 60, p.RestSeconds)
}
func TestDecodeGANVector_FullVector(t *testing.T) {
	vec := make([]float64, 19)
	vec[0] = 0.8
	vec[1] = 0.5
	vec[2] = 0.5
	vec[4] = 0.5
	vec[5] = 0.5
	vec[6] = 0.5
	vec[7] = 0.5
	p := DecodeGANVector(vec)
	assert.InDelta(t, 0.8, p.Intensity, 1e-9)
	assert.Equal(t, 60, p.DurationMinutes)
	assert.Equal(t, 4, p.SessionsPerWeek)
	assert.Equal(t, 4, p.Sets)
	assert.Equal(t, 13, p.Reps)
	assert.Equal(t, 75, p.RestSeconds)
	assert.Equal(t, 3, p.ExerciseCount)
	assert.NotEmpty(t, p.SelectionWeights)
}
func TestDecodeGANVector_Clamps(t *testing.T) {
	vec := []float64{-1, 2, -1, 0, 5, -3, 9, 10}
	p := DecodeGANVector(vec)
	assert.Equal(t, 0.0, p.Intensity)
	assert.Equal(t, 90, p.DurationMinutes)
	assert.Equal(t, 1, p.SessionsPerWeek)
	assert.Equal(t, 6, p.Sets)
	assert.Equal(t, 6, p.Reps)
	assert.Equal(t, 120, p.RestSeconds)
	assert.Equal(t, 6, p.ExerciseCount)
}
func TestSelectExercises_ByWeights(t *testing.T) {
	pool := []string{"a", "b", "c", "d"}
	params := GANPlanParams{SelectionWeights: []float64{0.1, 0.9, 0.5, 0.2}, ExerciseCount: 2}
	selected := selectExercises(pool, params)
	assert.Equal(t, []string{"b", "c"}, selected)
}
func TestSelectExercises_NoWeightsReturnsPool(t *testing.T) {
	pool := []string{"a", "b"}
	assert.Equal(t, pool, selectExercises(pool, GANPlanParams{}))
}
func TestGeneratePlanFromGAN_ProducesPlan(t *testing.T) {
	vec := make([]float64, 19)
	vec[0] = 0.7
	vec[1] = 0.4
	vec[2] = 0.3
	plan, weeks, err := GeneratePlanFromGAN("endurance_basic", vec, PlanConstraints{
		DurationWeeks: 2,
		AvailableDays: []int{1, 3, 5},
	})
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.NotEmpty(t, weeks)
	assert.Equal(t, "gan", plan.PlanData["generation_method"])
	assert.Equal(t, 2, len(weeks))
	for _, w := range weeks {
		assert.NotEmpty(t, w.Days)
		for _, d := range w.Days {
			assert.NotEmpty(t, d.Exercises)
			for _, ex := range d.Exercises {
				assert.Greater(t, ex.DurationMinutes, int32(0))
				assert.Greater(t, ex.Sets, int32(0))
				assert.Greater(t, ex.Reps, int32(0))
			}
		}
	}
}
func TestGeneratePlanFromGAN_EmptyVectorStillBuilds(t *testing.T) {
	plan, weeks, err := GeneratePlanFromGAN("recovery", nil, PlanConstraints{
		DurationWeeks: 1,
		AvailableDays: []int{1},
	})
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.NotEmpty(t, weeks)
}
func TestGeneratePlanFromGAN_UnknownClassFallsBack(t *testing.T) {
	plan, _, err := GeneratePlanFromGAN("unknown", []float64{0.5}, PlanConstraints{
		DurationWeeks: 1,
		AvailableDays: []int{1},
	})
	assert.NoError(t, err)
	assert.Equal(t, "endurance_basic", plan.Classification)
}

func TestClampIntValue_Bounds(t *testing.T) {
	assert.Equal(t, 2, clampIntValue(1, 2, 5))
	assert.Equal(t, 5, clampIntValue(9, 2, 5))
	assert.Equal(t, 3, clampIntValue(3, 2, 5))
}

func TestDecodeGANVector_DurationUpperClamp(t *testing.T) {
	vec := make([]float64, 19)
	vec[1] = 1.0
	p := DecodeGANVector(vec)
	assert.Equal(t, 90, p.DurationMinutes)
}

func TestGeneratePlanFromGAN_DefaultsAndFallbacks(t *testing.T) {
	orig, ok := templates.TrainingTemplates["illness"]
	if !ok {
		t.Fatalf("illness template missing")
	}
	empty := orig
	// 31 exercises + 30-minute duration => perExercise = 30/31 == 0 -> fallback to 1.
	many := make([]string, 31)
	for i := range many {
		many[i] = "Ex"
	}
	empty.Exercises = many
	templates.TrainingTemplates["illness"] = empty
	t.Cleanup(func() { templates.TrainingTemplates["illness"] = orig })

	vec := make([]float64, 19)
	vec[1] = 0.0 // duration = 30 minutes

	plan, weeks, err := GeneratePlanFromGAN("illness", vec, PlanConstraints{
		DurationWeeks: 0,   // -> default 1
		AvailableDays: nil, // -> default [1,3,5]
	})
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	require.Len(t, weeks, 1)
	require.Len(t, weeks[0].Days, 3)
	require.Len(t, weeks[0].Days[0].Exercises, 31)
	assert.Equal(t, int32(1), weeks[0].Days[0].Exercises[0].DurationMinutes)
	assert.Equal(t, []int32{1, 3, 5}, []int32{weeks[0].Days[0].DayOfWeek, weeks[0].Days[1].DayOfWeek, weeks[0].Days[2].DayOfWeek})
}

func TestGeneratePlanFromGAN_EmptySelectedFallback(t *testing.T) {
	orig := templates.TrainingTemplates["illness"]
	empty := orig
	empty.Exercises = nil
	templates.TrainingTemplates["illness"] = empty
	t.Cleanup(func() { templates.TrainingTemplates["illness"] = orig })

	_, weeks, err := GeneratePlanFromGAN("illness", nil, PlanConstraints{
		DurationWeeks: 1,
		AvailableDays: []int{2},
	})
	assert.NoError(t, err)
	require.Len(t, weeks, 1)
	require.Len(t, weeks[0].Days, 1)
	require.Len(t, weeks[0].Days[0].Exercises, 1)
	assert.Equal(t, "Разминка", weeks[0].Days[0].Exercises[0].ExerciseName)
}
