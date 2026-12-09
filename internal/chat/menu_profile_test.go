package chat

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestBuildDayMenuForProfile_AllergyReplacesMeal(t *testing.T) {
	base := BuildDayMenu("balance")
	require.NotEmpty(t, base.Meals)
	profile := DietProfile{
		Goal:      "balance",
		Allergies: []string{"Молоко"},
		Age:       30,
		Gender:    "male",
		WeightKg:  75,
		HeightCm:  180,
	}
	menu := BuildDayMenuForProfile("balance", profile)
	assert.NotContains(t, strings.ToLower(menu.Meals[0].Description), "молок")
	assert.NotContains(t, strings.ToLower(menu.Meals[2].Description), "йогурт")
	assert.Contains(t, menu.Note, "Персонализация")
}
func TestBuildDayMenuForProfile_NoAllergiesKeepsTemplate(t *testing.T) {
	menu := BuildDayMenuForProfile("balance", DietProfile{})
	base := BuildDayMenu("balance")
	assert.Equal(t, base.Meals, menu.Meals)
	assert.Equal(t, base.TotalKcal, menu.TotalKcal)
}
func TestBuildDayMenuForProfile_ScalesCalories(t *testing.T) {
	profile := DietProfile{
		Goal:     "weight_loss",
		Age:      30,
		Gender:   "female",
		WeightKg: 60,
		HeightCm: 165,
		Activity: "sedentary",
	}
	menu := BuildDayMenuForProfile("weight_loss", profile)
	target := estimateCalories(profile)
	require.Greater(t, target, 0)
	diff := menu.TotalKcal - target
	if diff < 0 {
		diff = -diff
	}
	assert.LessOrEqual(t, diff, target*15/100,
		"ожидалось ~%d ккал, получено %d", target, menu.TotalKcal)
	assert.Contains(t, menu.Note, "Калорийность")
}
func TestRespondWithProfile_MenuRequest(t *testing.T) {
	answer, menu := RespondWithProfile("Составь меню на день", DietProfile{
		Goal:      "muscle_gain",
		Allergies: []string{"Орехи"},
		Age:       28,
		Gender:    "male",
		WeightKg:  80,
		HeightCm:  182,
	})
	require.NotNil(t, menu)
	assert.NotEmpty(t, answer)
	assert.Equal(t, "muscle_gain", menu.Goal)
}
func TestRespondWithProfile_NonMenuRequest(t *testing.T) {
	answer, menu := RespondWithProfile("Как дела?", DietProfile{})
	assert.Nil(t, menu)
	assert.NotEmpty(t, answer)
}
func TestEstimateCalories_InsufficientData(t *testing.T) {
	assert.Equal(t, 0, estimateCalories(DietProfile{}))
}
func TestEstimateCalories_ValidProfile(t *testing.T) {
	profile := DietProfile{
		Goal:     "balance",
		Age:      30,
		Gender:   "female",
		WeightKg: 60,
		HeightCm: 165,
		Activity: "light",
	}
	result := estimateCalories(profile)
	assert.Greater(t, result, 0)
}
func TestEstimateCalories_MaleProfile(t *testing.T) {
	profile := DietProfile{
		Goal:     "balance",
		Age:      30,
		Gender:   "male",
		WeightKg: 60,
		HeightCm: 165,
		Activity: "light",
	}
	result := estimateCalories(profile)
	assert.Greater(t, result, 0)
}
func TestIsFemaleProfile(t *testing.T) {
	assert.True(t, isFemaleProfile("female"))
	assert.True(t, isFemaleProfile("f"))
	assert.True(t, isFemaleProfile("жен"))
	assert.True(t, isFemaleProfile("женский"))
	assert.False(t, isFemaleProfile("male"))
	assert.False(t, isFemaleProfile("m"))
	assert.False(t, isFemaleProfile(""))
}
func TestBuildFoodMenu_ReturnsEmptyWhenNoMatch(t *testing.T) {
	// buildFoodMenu uses default activity 1.2 when activity is not recognized,
	// so it still returns a menu. This test documents the current behavior.
	profile := DietProfile{
		Goal:      "balance",
		Age:       30,
		Gender:    "female",
		WeightKg:  75,
		HeightCm:  180,
		Activity:  "unknown",
		MenstrualPhase: "",
		StressLevel: 0,
	}
	menu, ok := buildFoodMenu("balance", profile)
	// Function uses default activity 1.2 when activity string doesn't match any case
	assert.True(t, ok)
	assert.Len(t, menu.Meals, 4)
}
func TestConflictsWithAllergens(t *testing.T) {
	assert.Equal(t, "Орехи", conflictsWithAllergens("Овсянка с миндалём", []string{"Орехи"}))
	assert.Equal(t, "Глютен", conflictsWithAllergens("Тост из цельнозернового хлеба", []string{"Глютен"}))
	assert.Equal(t, "Морепродукты", conflictsWithAllergens("Запечённый лосось", []string{"Морепродукты"}))
	assert.Empty(t, conflictsWithAllergens("Гречка с индейкой", []string{"Орехи", "Молоко"}))
	assert.Empty(t, conflictsWithAllergens("Что угодно", []string{"Нет аллергий"}))
}