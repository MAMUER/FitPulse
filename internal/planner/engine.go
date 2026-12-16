// Пакет planner — движок построения планов.
package planner

import (
	"fmt"
	"math"
	"sort"

	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/templates"
)

type PlanConstraints struct {
	DurationWeeks int
	AvailableDays []int
}
type Biometrics struct {
	HRV         float64
	HeartRate   float64
	Spo2        float64
	SleepHours  float64
	Temperature float64
	SystolicBP  float64
	DiastolicBP float64
}

type HardeningPlan struct {
	Level        string
	StartTemp    string
	DailySteps   []string
	CalendarDays []HardeningDay
}
type HardeningDay struct {
	DayOffset int
	StepIndex int
	StepText  string
}
type MorningExercisePlan struct {
	DurationMinutes float64
	Focus           string
	DailySteps      []string
}

func toInt32(v int) int32 {
	if v < math.MinInt32 || v > math.MaxInt32 {
		panic(fmt.Sprintf("planner: value %d overflows int32", v))
	}
	return int32(v)
}

func buildPlanExercises(tpl templates.TrainingTemplate, sessionMinutes, intensity float64, adj Adjustment, personalization PersonalizationInput) []*entity.PlanExercise {
	exerciseCount := len(tpl.Exercises)
	if exerciseCount == 0 {
		exerciseCount = 1
	}
	exercises := make([]*entity.PlanExercise, 0, exerciseCount)
	for exIdx, exName := range tpl.Exercises {
		exercises = append(exercises, &entity.PlanExercise{
			ExerciseName:     exName,
			DurationMinutes:  toInt32(int(sessionMinutes / float64(exerciseCount))),
			Intensity:        intensity,
			Sets:             int32(math.Round(3.0 * adj.SetsFactor)),
			Reps:             12,
			RestSeconds:      toInt32(int(float64(sessionMinutes/float64(exerciseCount)) * tpl.RestRatio)),
			SortOrder:        toInt32(exIdx),
			WeightRecommendation: WeightRecommendation(
				personalization.Goal,
				personalization.EquipmentInventory,
				personalization.Restrictions,
			),
		})
	}
	return exercises
}

func buildPlanDays(availableDays []int, sessionMinutes float64) []*entity.PlanDay {
	days := make([]*entity.PlanDay, 0, len(availableDays))
	for _, dayOfWeek := range availableDays {
		days = append(days, &entity.PlanDay{
			DayOfWeek:            toInt32(dayOfWeek),
			IsRestDay:            false,
			TotalDurationMinutes: toInt32(int(sessionMinutes)),
			Notes:                "",
			Exercises:            nil,
		})
	}
	return days
}

func buildPlanWeeks(availableDays []int, sessionMinutes float64, durationWeeks int) []*entity.PlanWeek {
	weeks := make([]*entity.PlanWeek, 0, durationWeeks)
	for week := 1; week <= durationWeeks; week++ {
		weeks = append(weeks, &entity.PlanWeek{
			WeekNumber:           toInt32(week),
			TotalTrainingDays:    toInt32(len(availableDays)),
			TotalDurationMinutes: toInt32(int(sessionMinutes * float64(len(availableDays)))),
			Days:                 buildPlanDays(availableDays, sessionMinutes),
		})
	}
	return weeks
}

func GeneratePlanFromTemplate(
	classification string,
	user *entity.User,
	survey map[string]interface{},
	biometrics *Biometrics,
	constraints PlanConstraints,
	extras ...PersonalizationInput,
) (*entity.TrainingPlan, []*entity.PlanWeek, error) {
	tpl, ok := templates.GetTemplate(classification)
	if !ok {
		classification = "endurance_basic"
		tpl, _ = templates.GetTemplate(classification)
	}
	personalization := PersonalizationFromUser(user, survey, biometrics)
	if len(extras) > 0 {
		personalization = extras[0]
	}
	adj := Personalize(personalization)
	intensity := applyModifiers(tpl.IntensityRange[0], adj)
	duration := tpl.DurationRange[1]
	if constraints.DurationWeeks > 0 {
		duration = constraints.DurationWeeks * 7
	}
	availableDays := constraints.AvailableDays
	if len(availableDays) == 0 {
		availableDays = []int{1, 3, 5}
	}
	sessionMinutes := float64(duration) / float64(len(availableDays))
	if personalization.TrainingHoursPerDay > 0 {
		targetMinutes := personalization.TrainingHoursPerDay * 60.0
		if targetMinutes > 0 {
			sessionMinutes = targetMinutes
		}
	}
	sort.Ints(availableDays)
	weeks := buildPlanWeeks(availableDays, sessionMinutes, constraints.DurationWeeks)

	// Attach exercises to each day's plan
	for _, week := range weeks {
		for _, day := range week.Days {
			day.Exercises = buildPlanExercises(tpl, sessionMinutes, intensity, adj, personalization)
		}
	}

	plan := &entity.TrainingPlan{
		Classification: classification,
		DurationWeeks:  constraints.DurationWeeks,
		AvailableDays:  availableDays,
		PlanData: map[string]interface{}{
			"name":            tpl.NameRu,
			"class":           classification,
			"weeks":           len(weeks),
			"intensity":       intensity,
			"personalization": adj.Notes,
		},
	}
	return plan, weeks, nil
}

func GenerateHardeningPlan(level, startTemp string, durationDays int) *HardeningPlan {
	steps := HardeningProtocol(level, startTemp)
	days := make([]HardeningDay, 0, durationDays)
	stepsCount := len(steps)
	if stepsCount == 0 {
		return &HardeningPlan{Level: level, StartTemp: startTemp, DailySteps: steps, CalendarDays: days}
	}
	for d := 0; d < durationDays; d++ {
		stepIndex := d / 3
		if stepIndex >= stepsCount {
			stepIndex = stepsCount - 1
		}
		days = append(days, HardeningDay{
			DayOffset: d,
			StepIndex: stepIndex,
			StepText:  steps[stepIndex],
		})
	}
	return &HardeningPlan{
		Level:        level,
		StartTemp:    startTemp,
		DailySteps:   steps,
		CalendarDays: days,
	}
}
func GenerateMorningExercisePlan(durationMinutes float64, focus string, durationDays int) *MorningExercisePlan {
	steps := MorningExerciseProtocol(durationMinutes, focus)
	return &MorningExercisePlan{
		DurationMinutes: durationMinutes,
		Focus:           focus,
		DailySteps:      steps,
	}
}
func applyModifiers(baseIntensity float64, adj Adjustment) float64 {
	intensity := baseIntensity * adj.IntensityFactor
	if adj.IntensityCap > 0 && intensity > adj.IntensityCap {
		intensity = adj.IntensityCap
	}
	return math.Max(0.1, math.Min(1.0, intensity))
}
