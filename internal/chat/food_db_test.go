package chat

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixedRNG struct{ v int }

func (f fixedRNG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return f.v % n
}

func TestLoadFoodDB_ParseError(t *testing.T) {
	orig := foodData
	foodData = []byte("{bad json")
	t.Cleanup(func() { foodData = orig })

	assert.Nil(t, loadFoodDB())
}

func TestFoodDBSize(t *testing.T) {
	assert.Greater(t, FoodDBSize(), 0)
}

func TestPickFoodItem_EmptyDB(t *testing.T) {
	orig := foodDB
	foodDB = nil
	t.Cleanup(func() { foodDB = orig })

	_, ok := pickFoodItem(fixedRNG{v: 0}, nil, 0, 1000)
	assert.False(t, ok)
}

func TestPickFoodItem_SkipsAllergenAndCalorieMismatch(t *testing.T) {
	orig := foodDB
	foodDB = []FoodItem{
		{Name: "Milkshake", Kcal: 300, Allergens: "en:milk"},
		{Name: "Too small", Kcal: 50, Allergens: ""},
		{Name: "Salad", Kcal: 200, Allergens: ""},
	}
	t.Cleanup(func() { foodDB = orig })

	item, ok := pickFoodItem(fixedRNG{v: 0}, []string{"milk"}, 100, 250)
	require.True(t, ok)
	assert.Equal(t, "Salad", item.Name)
}

func TestPickFoodItem_SkipsAllergenConflictThenReturns(t *testing.T) {
	orig := foodDB
	foodDB = []FoodItem{
		{Name: "Milkshake", Kcal: 200, Allergens: "молоко"}, 
		{Name: "Water", Kcal: 200, Allergens: ""},        
	}
	t.Cleanup(func() { foodDB = orig })

	item, ok := pickFoodItem(fixedRNG{v: 0}, []string{"milk"}, 150, 250)
	require.True(t, ok)
	assert.Equal(t, "Water", item.Name)
}

func TestPickFoodItem_NoMatch(t *testing.T) {
	orig := foodDB
	foodDB = []FoodItem{{Name: "Milkshake", Kcal: 300, Allergens: "en:milk"}}
	t.Cleanup(func() { foodDB = orig })

	_, ok := pickFoodItem(fixedRNG{v: 0}, []string{"milk"}, 100, 250)
	assert.False(t, ok)
}

func TestBuildMenuFromFoodDB_EmptyDB(t *testing.T) {
	orig := foodDB
	foodDB = nil
	t.Cleanup(func() { foodDB = orig })

	_, ok := buildMenuFromFoodDB("loss", DietProfile{}, fixedRNG{v: 0})
	assert.False(t, ok)
}

func TestBuildMenuFromFoodDB_DefaultTargetAndSlotFailure(t *testing.T) {
	orig := foodDB
	foodDB = []FoodItem{{Name: "Only", Kcal: 100, Protein: 10, Carbs: 10, Fat: 2}}
	t.Cleanup(func() { foodDB = orig })

	// target<=0 => default 2000; first slot minKcal becomes 400, so pick fails.
	_, ok := buildMenuFromFoodDB("loss", DietProfile{}, fixedRNG{v: 0})
	assert.False(t, ok)
}

func TestBuildMenuFromFoodDB_Success(t *testing.T) {
	orig := foodDB
	foodDB = []FoodItem{
		{Name: "A", Kcal: 500, Protein: 20, Carbs: 50, Fat: 10},
		{Name: "B", Kcal: 700, Protein: 30, Carbs: 60, Fat: 20},
		{Name: "C", Kcal: 250, Protein: 10, Carbs: 30, Fat: 5},
		{Name: "D", Kcal: 500, Protein: 20, Carbs: 40, Fat: 15},
	}
	t.Cleanup(func() { foodDB = orig })

	p := DietProfile{WeightKg: 70, HeightCm: 175, Age: 30, Gender: "male", Activity: "moderate", Goal: "weight_loss"}
	menu, ok := buildMenuFromFoodDB("weight_loss", p, fixedRNG{v: 0})
	require.True(t, ok)
	require.Len(t, menu.Meals, 4)
	assert.Equal(t, "weight_loss", menu.Goal)
	assert.Greater(t, menu.TotalKcal, 0)
}

func TestHasProfileExtrasForFood(t *testing.T) {
	assert.False(t, hasProfileExtrasForFood(DietProfile{}))
	assert.True(t, hasProfileExtrasForFood(DietProfile{Allergies: []string{"milk"}}))
	assert.True(t, hasProfileExtrasForFood(DietProfile{MenstrualPhase: "luteal"}))
	assert.True(t, hasProfileExtrasForFood(DietProfile{StressLevel: 2}))
}
