package planner

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPersonalize_AgeBranches(t *testing.T) {
	young := Personalize(PersonalizationInput{Age: 16, WeightKg: 60, HeightCm: 170})
	assert.Less(t, young.IntensityFactor, 1.0)
	old := Personalize(PersonalizationInput{Age: 80, WeightKg: 60, HeightCm: 170})
	assert.Less(t, old.IntensityFactor, 0.7)
	assert.Negative(t, old.SessionsDelta)
}
func TestPersonalize_BMIBranches(t *testing.T) {
	under := Personalize(PersonalizationInput{Age: 30, WeightKg: 45, HeightCm: 180})
	assert.InDelta(t, 0.9, under.IntensityFactor, 1e-9)
	over := Personalize(PersonalizationInput{Age: 30, WeightKg: 120, HeightCm: 180})
	assert.InDelta(t, 0.7, over.IntensityFactor, 1e-9)
}
func TestPersonalize_Restrictions(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  float64
	}{
		{"heart", "Сердечная недостаточность", 0.6},
		{"hypertension", "Гипертония", 0.75},
		{"diabetes", "Сахарный диабет", 0.85},
		{"kidney", "Заболевание почек", 0.8},
		{"liver", "Заболевание печени", 0.8},
		{"orthopedic", "Ортопедическое ограничение", 0.8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			adj := Personalize(PersonalizationInput{
				Age: 40, WeightKg: 75, HeightCm: 180, Restrictions: []string{tc.value},
			})
			assert.InDelta(t, tc.want, adj.IntensityFactor, 1e-9)
		})
	}
}
func TestPersonalize_Goals(t *testing.T) {
	loss := Personalize(PersonalizationInput{Age: 30, WeightKg: 80, HeightCm: 180, Goal: "weight_loss"})
	assert.InDelta(t, 0.95, loss.IntensityFactor, 1e-9)
	gain := Personalize(PersonalizationInput{Age: 30, WeightKg: 80, HeightCm: 180, Goal: "muscle_gain"})
	assert.InDelta(t, 1.0, gain.IntensityFactor, 1e-9)
}
func TestPersonalize_SleepAndBiometrics(t *testing.T) {
	lowSleep := Personalize(PersonalizationInput{Age: 30, WeightKg: 75, HeightCm: 180, SleepHours: 6})
	assert.InDelta(t, 0.85, lowSleep.IntensityFactor, 1e-9)
	lowSpo2 := Personalize(PersonalizationInput{
		Age: 30, WeightKg: 75, HeightCm: 180,
		Biometrics: &Biometrics{HRV: 50, HeartRate: 80, Spo2: 92},
	})
	assert.InDelta(t, 0.7, lowSpo2.IntensityFactor, 1e-9)
	stress := Personalize(PersonalizationInput{Age: 30, WeightKg: 75, HeightCm: 180, StressLevel: 6})
	assert.InDelta(t, 0.9, stress.IntensityFactor, 1e-9)
}
func TestPersonalizeVector_Empty(t *testing.T) {
	out, notes := PersonalizeVector(nil, PersonalizationInput{Age: 30, WeightKg: 75, HeightCm: 180})
	assert.Nil(t, out)
	assert.Empty(t, notes)
}
func TestMenstrualPhaseFromCycle_Extra(t *testing.T) {
	now, _ := time.Parse("2006-01-02", "2026-11-22")
	cases := map[string]string{
		"2026-11-22": "menstruation",
		"2026-11-14": "follicular",
		"2026-11-08": "ovulation",
		"2026-11-01": "luteal",
	}
	for start, want := range cases {
		phase, _ := MenstrualPhaseFromCycle(start, now)
		assert.Equalf(t, want, phase, "start=%s", start)
	}
	phase, _ := MenstrualPhaseFromCycle("", now)
	assert.Empty(t, phase)
}
func TestClampUnit(t *testing.T) {
	assert.Equal(t, 0.0, clampUnit(-0.5))
	assert.Equal(t, 1.0, clampUnit(1.5))
	assert.Equal(t, 0.5, clampUnit(0.5))
}
func TestApplyBMI_ExtraBranches(t *testing.T) {
	t.Run("bmi 30-35", func(t *testing.T) {
		adj := Personalize(PersonalizationInput{Age: 30, WeightKg: 95, HeightCm: 180})
		assert.Less(t, adj.IntensityFactor, 1.0)
	})
	t.Run("bmi 25-30", func(t *testing.T) {
		adj := Personalize(PersonalizationInput{Age: 30, WeightKg: 85, HeightCm: 180})
		assert.Less(t, adj.IntensityFactor, 1.0)
	})
}
func TestApplyMenstrualPhase_ExtraBranches(t *testing.T) {
	base := PersonalizationInput{Age: 28, Gender: "female", WeightKg: 60, HeightCm: 168}
	t.Run("follicular", func(t *testing.T) {
		p := base
		p.MenstrualPhase = "follicular"
		adj := Personalize(p)
		assert.Equal(t, 1.0, adj.IntensityFactor)
	})
	t.Run("heavy flow", func(t *testing.T) {
		p := base
		p.MenstrualPhase = "menstruation"
		p.FlowIntensity = "heavy"
		adj := Personalize(p)
		assert.Less(t, adj.IntensityFactor, 0.8)
	})
}
func TestStringSliceFromAny(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		assert.Nil(t, stringSliceFromAny(nil))
	})
	t.Run("string slice", func(t *testing.T) {
		assert.Equal(t, []string{"a", "b"}, stringSliceFromAny([]string{"a", "b"}))
	})
	t.Run("interface slice", func(t *testing.T) {
		out := stringSliceFromAny([]interface{}{"a", "b", ""})
		assert.Equal(t, []string{"a", "b"}, out)
	})
	t.Run("comma string", func(t *testing.T) {
		assert.Equal(t, []string{"a", "b"}, stringSliceFromAny("a,b"))
	})
	t.Run("semicolon string", func(t *testing.T) {
		assert.Equal(t, []string{"a", "b"}, stringSliceFromAny("a;b"))
	})
	t.Run("pipe string", func(t *testing.T) {
		assert.Equal(t, []string{"a", "b"}, stringSliceFromAny("a|b"))
	})
	t.Run("unsupported type", func(t *testing.T) {
		assert.Nil(t, stringSliceFromAny(123))
	})
}
func TestFirstNumberFromSurvey(t *testing.T) {
	t.Run("string number", func(t *testing.T) {
		assert.Equal(t, 42.0, firstNumberFromSurvey("42"))
	})
	t.Run("string with text", func(t *testing.T) {
		assert.Equal(t, 42.0, firstNumberFromSurvey("age 42 years"))
	})
	t.Run("float64", func(t *testing.T) {
		assert.Equal(t, 3.14, firstNumberFromSurvey(3.14))
	})
	t.Run("comma decimal", func(t *testing.T) {
		assert.Equal(t, 7.0, firstNumberFromSurvey("7,5"))
	})
	t.Run("no number", func(t *testing.T) {
		assert.Equal(t, 0.0, firstNumberFromSurvey("no numbers"))
	})
	t.Run("unsupported type", func(t *testing.T) {
		assert.Equal(t, 0.0, firstNumberFromSurvey(true))
	})
}
func TestSurveyString(t *testing.T) {
	survey := map[string]interface{}{
		"goal": "weight_loss",
	}
	t.Run("found", func(t *testing.T) {
		assert.Equal(t, "weight_loss", surveyString(survey, "goal"))
	})
	t.Run("not found", func(t *testing.T) {
		assert.Equal(t, "", surveyString(survey, "missing"))
	})
	t.Run("empty string", func(t *testing.T) {
		s := map[string]interface{}{"key": "  "}
		assert.Equal(t, "", surveyString(s, "key"))
	})
	t.Run("non string", func(t *testing.T) {
		s := map[string]interface{}{"key": 123}
		assert.Equal(t, "", surveyString(s, "key"))
	})
}
func TestMenstrualPhaseFromCycle_EdgeCases(t *testing.T) {
	now, _ := time.Parse("2006-01-02", "2026-11-22")
	t.Run("invalid format", func(t *testing.T) {
		phase, _ := MenstrualPhaseFromCycle("invalid", now)
		assert.Empty(t, phase)
	})
	t.Run("short string", func(t *testing.T) {
		phase, _ := MenstrualPhaseFromCycle("2026-1", now)
		assert.Empty(t, phase)
	})
	t.Run("future date", func(t *testing.T) {
		phase, _ := MenstrualPhaseFromCycle("2026-12-01", now)
		assert.Empty(t, phase)
	})
	t.Run("invalid date value", func(t *testing.T) {
		phase, flow := MenstrualPhaseFromCycle("2026-99-99", now)
		assert.Empty(t, phase)
		assert.Empty(t, flow)
	})
}

func TestFinalizeAdjustment_ClampsSetsFactor(t *testing.T) {
	adj := finalizeAdjustment(Adjustment{
		IntensityFactor: 1.0,
		DurationFactor:  1.0,
		SetsFactor:      0.2,
	})
	assert.Equal(t, 0.5, adj.SetsFactor)
}

func TestPersonalizeVector_IntensityCapAndSessionsDelta(t *testing.T) {
	t.Run("intensity cap from low HRV", func(t *testing.T) {
		out, notes := PersonalizeVector([]float64{0.9, 0.8, 0.8, 0.5, 0.8}, PersonalizationInput{
			Age:        30,
			WeightKg:   75,
			HeightCm:   180,
			Biometrics: &Biometrics{HRV: 10},
		})
		assert.InDelta(t, 0.4, out[0], 1e-9)
		assert.NotEmpty(t, notes)
	})
	t.Run("sessions delta from age 75+", func(t *testing.T) {
		out, _ := PersonalizeVector([]float64{0.8, 0.8, 0.8, 0.5, 0.8}, PersonalizationInput{
			Age:      80,
			WeightKg: 75,
			HeightCm: 180,
		})
		assert.InDelta(t, 0.65, out[2], 1e-9)
	})
}

func TestFirstNumberFromSurvey_ParseErrorResetsStart(t *testing.T) {
	got := firstNumberFromSurvey(strings.Repeat("9", 400) + " 42")
	assert.Equal(t, 42.0, got)
}
