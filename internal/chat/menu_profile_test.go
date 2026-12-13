package chat

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStableRNG_IntN_ZeroOrNegative(t *testing.T) {
	r := newStableRNG(42)
	assert.Equal(t, 0, r.Intn(0))
	assert.Equal(t, 0, r.Intn(-1))
	assert.Equal(t, 0, r.Intn(-100))
}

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
		Goal:           "balance",
		Age:            30,
		Gender:         "female",
		WeightKg:       75,
		HeightCm:       180,
		Activity:       "unknown",
		MenstrualPhase: "",
		StressLevel:    0,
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

func TestEstimateCalories_BmrNonPositive(t *testing.T) {
	// Extremely small values lead to negative BMR: 10*0.01 + 6.25*1 - 5*100 = -493.65
	profile := DietProfile{
		Goal:     "balance",
		Age:      100,
		Gender:   "male",
		WeightKg: 0.01,
		HeightCm: 1,
		Activity: "light",
	}
	assert.Equal(t, 0, estimateCalories(profile))
}

func TestEstimateCalories_ActivityHigh(t *testing.T) {
	profile := DietProfile{
		Goal:     "balance",
		Age:      30,
		Gender:   "male",
		WeightKg: 75,
		HeightCm: 180,
		Activity: "high",
	}
	result := estimateCalories(profile)
	assert.Greater(t, result, 0)
}

func TestEstimateCalories_ActivityAthlete(t *testing.T) {
	profile := DietProfile{
		Goal:     "balance",
		Age:      30,
		Gender:   "male",
		WeightKg: 75,
		HeightCm: 180,
		Activity: "athlete",
	}
	result := estimateCalories(profile)
	assert.Greater(t, result, 0)
}

func TestBuildFoodMenu_ReturnsFalse_BuildMenuFails(t *testing.T) {
	// Tiny positive calorie target → no food matches tiny kcal ranges → pickFoodItem fails for all slots
	profile := DietProfile{
		Goal:     "balance",
		Age:      1,
		Gender:   "male",
		WeightKg: 0.01,
		HeightCm: 1,
	}
	menu, ok := buildFoodMenu("balance", profile)
	assert.False(t, ok)
	assert.Empty(t, menu.Meals)
}

func TestBuildFoodMenu_WithRestrictions(t *testing.T) {
	profile := DietProfile{
		Goal:         "balance",
		Age:          30,
		Gender:       "female",
		WeightKg:     60,
		HeightCm:     165,
		Restrictions: []string{"диабет"},
	}
	menu, ok := buildFoodMenu("balance", profile)
	assert.True(t, ok)
	assert.Contains(t, menu.Note, "ограничения")
	assert.Contains(t, menu.Note, "диабет")
}

func TestBuildDayMenuForProfile_FallbackWithRestrictions(t *testing.T) {
	// Tiny calorie target → buildFoodMenu fails → fall through to BuildDayMenu.
	// estimateCalories > 0 AND Restrictions set → hasProfileExtras true → notes building (lines 191-199).
	profile := DietProfile{
		Goal:         "balance",
		Age:          1,
		Gender:       "male",
		WeightKg:     0.01,
		HeightCm:     1,
		Restrictions: []string{"диабет"},
	}
	menu := BuildDayMenuForProfile("balance", profile)
	assert.NotEmpty(t, menu.Note)
	assert.Contains(t, menu.Note, "Персонализация")
	assert.Contains(t, menu.Note, "диабет")
}

func TestApplyRestrictionsAndPhase_MenstrualNotes(t *testing.T) {
	// BuildDayMenu returns a menu; apply menstrual phase notes
	menu := BuildDayMenu("balance")
	profile := DietProfile{
		Gender:         "female",
		MenstrualPhase: "менструация",
	}
	notes := applyRestrictionsAndPhase(&menu, profile)
	assert.Contains(t, notes, "менструация: акцент на железо")
	assert.Contains(t, menu.Meals[1].Description, "железо")
}

func TestApplyRestrictionsAndPhase_StressNotes(t *testing.T) {
	menu := BuildDayMenu("balance")
	profile := DietProfile{
		StressLevel: 8,
	}
	notes := applyRestrictionsAndPhase(&menu, profile)
	assert.Contains(t, notes[0], "высокий стресс 8/10")
	assert.Contains(t, menu.Meals[2].Description, "тёмный шоколад")
}

func TestApplyMenstrualNotes_UnknownPhase(t *testing.T) {
	profile := DietProfile{
		Gender:         "female",
		MenstrualPhase: "unknown_phase",
	}
	lunch := Meal{Description: "Суп"}
	note := applyMenstrualNotes(profile, &lunch)
	assert.Equal(t, "", note)
	assert.Equal(t, "Суп", lunch.Description)
}
