package planner

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/MAMUER/project/internal/domain/entity"
)

type PersonalizationInput struct {
	Age            int
	Gender         string
	WeightKg       float64
	HeightCm       float64
	Goal           string
	FitnessLevel   string
	MenstrualPhase string
	FlowIntensity  string
	StressLevel    float64
	SleepHours     float64
	Allergies      []string
	Restrictions   []string
	Biometrics     *Biometrics

	TrainingLocation        []string
	EquipmentInventory      []string
	TrainingHoursPerDay     float64
	FoodBudget              string
	FoodPreferences         []string
	HardeningEnabled        bool
	HardeningLevel          string
	HardeningStartTemp      string
	MorningExerciseEnabled  bool
	MorningExerciseDuration float64
	MorningExerciseFocus    string
	ProgramType             string
}
type Adjustment struct {
	IntensityFactor float64
	IntensityCap    float64
	DurationFactor  float64
	SessionsDelta   int
	SetsFactor      float64
	Notes           []string
}

func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
func (in PersonalizationInput) female() bool {
	g := strings.ToLower(strings.TrimSpace(in.Gender))
	return g == "female" || g == "f" || g == "жен" || g == "женский"
}
func (in PersonalizationInput) BMI() (float64, bool) {
	if in.WeightKg <= 0 || in.HeightCm <= 0 {
		return 0, false
	}
	h := in.HeightCm / 100.0
	return in.WeightKg / (h * h), true
}

type noteFunc func(format string, args ...interface{})

func Personalize(in PersonalizationInput) Adjustment {
	adj := Adjustment{
		IntensityFactor: 1.0,
		DurationFactor:  1.0,
		SetsFactor:      1.0,
	}
	note := func(format string, args ...interface{}) {
		adj.Notes = append(adj.Notes, fmt.Sprintf(format, args...))
	}
	applyAge(&adj, in.Age, note)
	applyBMI(&adj, in, note)
	applyMenstrualPhase(&adj, in, note)
	applyStress(&adj, in.StressLevel, note)
	applySleep(&adj, in.SleepHours, in.Biometrics, note)
	applyBiometrics(&adj, in.Biometrics, note)
	applyRestrictions(&adj, in.Restrictions, note)
	applyEquipment(&adj, in.EquipmentInventory, note)
	applyTrainingHours(&adj, in.TrainingHoursPerDay, note)
	applyGoal(&adj, in.Goal)
	return finalizeAdjustment(adj)
}
func applyAge(adj *Adjustment, age int, note noteFunc) {
	switch {
	case age > 0 && age < 18:
		adj.IntensityFactor *= 0.85
		note("возраст до 18 лет: интенсивность ×0.85")
	case age >= 75:
		adj.IntensityFactor *= 0.65
		adj.SetsFactor *= 0.8
		adj.SessionsDelta--
		note("возраст 75+: интенсивность ×0.65, меньше подходов")
	case age > 60:
		adj.IntensityFactor *= 0.8
		note("возраст 60+: интенсивность ×0.8")
	}
}
func applyBMI(adj *Adjustment, in PersonalizationInput, note noteFunc) {
	bmi, ok := in.BMI()
	if !ok {
		return
	}
	switch {
	case bmi < 18.5:
		adj.IntensityFactor *= 0.9
		note("ИМТ %.1f (недостаток массы): интенсивность ×0.9", bmi)
	case bmi >= 35:
		adj.IntensityFactor *= 0.7
		adj.SetsFactor *= 0.85
		note("ИМТ %.1f (ожирение): интенсивность ×0.7", bmi)
	case bmi >= 30:
		adj.IntensityFactor *= 0.85
		note("ИМТ %.1f: интенсивность ×0.85", bmi)
	case bmi >= 25:
		adj.IntensityFactor *= 0.95
		note("ИМТ %.1f (избыточная масса): интенсивность ×0.95", bmi)
	}
}
func applyMenstrualPhase(adj *Adjustment, in PersonalizationInput, note noteFunc) {
	if !in.female() {
		return
	}
	switch strings.ToLower(strings.TrimSpace(in.MenstrualPhase)) {
	case "menstruation", "menstrual", "менструация":
		adj.IntensityFactor *= 0.8
		note("менструация: интенсивность ×0.8")
	case "luteal", "лютеиновая":
		adj.IntensityFactor *= 0.9
		note("лютеиновая фаза: интенсивность ×0.9")
	case "follicular", "фолликулярная", "ovulation", "овуляция":
		note("благоприятная фаза цикла: без снижения нагрузки")
	}
	if strings.EqualFold(in.FlowIntensity, "heavy") || in.FlowIntensity == "Обильные" {
		adj.IntensityFactor *= 0.9
		note("обильные выделения: дополнительно ×0.9")
	}
}
func applyStress(adj *Adjustment, stress float64, note noteFunc) {
	if stress < 0 {
		return
	}
	switch {
	case stress >= 7:
		adj.IntensityFactor *= 0.75
		adj.DurationFactor *= 0.9
		note("высокий уровень стресса %.1f/10: интенсивность ×0.75", stress)
	case stress >= 5:
		adj.IntensityFactor *= 0.9
		note("умеренный стресс %.1f/10: интенсивность ×0.9", stress)
	}
}
func applySleep(adj *Adjustment, hours float64, biometrics *Biometrics, note noteFunc) {
	sleep := hours
	if sleep <= 0 && biometrics != nil {
		sleep = biometrics.SleepHours
	}
	switch {
	case sleep > 0 && sleep < 5:
		adj.IntensityFactor *= 0.7
		adj.DurationFactor *= 0.9
		note("сон %.1f ч: интенсивность ×0.7", sleep)
	case sleep > 0 && sleep < 6.5:
		adj.IntensityFactor *= 0.85
		note("сон %.1f ч: интенсивность ×0.85", sleep)
	}
}
func applyBiometrics(adj *Adjustment, b *Biometrics, note noteFunc) {
	if b == nil {
		return
	}
	if b.HRV > 0 && b.HRV < 20 {
		adj.IntensityCap = 0.4
		adj.IntensityFactor *= 0.5
		note("HRV %.0f мс (низкая): интенсивность ≤0.4", b.HRV)
	} else if b.HRV > 0 && b.HRV < 40 {
		adj.IntensityFactor *= 0.85
		note("HRV %.0f мс (снижена): ×0.85", b.HRV)
	}
	if b.HeartRate > 100 {
		adj.IntensityFactor *= 0.7
		note("ЧСС покоя %.0f: интенсивность ×0.7", b.HeartRate)
	} else if b.HeartRate > 85 {
		adj.IntensityFactor *= 0.9
		note("ЧСС покоя %.0f: интенсивность ×0.9", b.HeartRate)
	}
	if b.Spo2 > 0 && b.Spo2 < 94 {
		adj.IntensityFactor *= 0.7
		note("SpO2 %.0f%%: интенсивность ×0.7", b.Spo2)
	}
	if b.Temperature > 37.5 {
		adj.IntensityFactor *= 0.6
		adj.DurationFactor *= 0.8
		note("температура %.1f°C: нагрузка снижена", b.Temperature)
	}
}
func applyRestrictions(adj *Adjustment, restrictions []string, note noteFunc) {
	for _, raw := range restrictions {
		r := strings.ToLower(strings.TrimSpace(raw))
		switch {
		case strings.Contains(r, "сердеч"), strings.Contains(r, "heart"):
			adj.IntensityFactor *= 0.6
			note("сердечное заболевание: интенсивность ×0.6")
		case strings.Contains(r, "гипертония"), strings.Contains(r, "hypertension"):
			adj.IntensityFactor *= 0.75
			note("гипертония: интенсивность ×0.75")
		case strings.Contains(r, "диабет"), strings.Contains(r, "diabetes"):
			adj.IntensityFactor *= 0.85
			note("диабет: интенсивность ×0.85")
		case strings.Contains(r, "почеч"), strings.Contains(r, "почек"), strings.Contains(r, "kidney"):
			adj.IntensityFactor *= 0.8
			note("заболевание почек: интенсивность ×0.8")
		case strings.Contains(r, "печён"), strings.Contains(r, "печен"), strings.Contains(r, "liver"):
			adj.IntensityFactor *= 0.8
			note("заболевание печени: интенсивность ×0.8")
		case strings.Contains(r, "ортопед"), strings.Contains(r, "orthopedic"):
			adj.IntensityFactor *= 0.8
			note("ортопедическое ограничение: интенсивность ×0.8")
		}
	}
}
func applyGoal(adj *Adjustment, goal string) {
	switch strings.ToLower(strings.TrimSpace(goal)) {
	case "weight_loss", "loss", "похуд", "снижение веса":
		adj.IntensityFactor *= 0.95
	case "muscle_gain", "gain", "мышц", "набор":
	default:
	}
}
func applyEquipment(adj *Adjustment, equipment []string, note noteFunc) {
	if len(equipment) == 0 {
		return
	}
	hasWeights := false
	for _, e := range equipment {
		eq := strings.ToLower(strings.TrimSpace(e))
		switch {
		case strings.Contains(eq, "гантел"), strings.Contains(eq, "dumbbell"),
			strings.Contains(eq, "штанга"), strings.Contains(eq, "barbell"),
			strings.Contains(eq, "гир"), strings.Contains(eq, "kettlebell"):
			hasWeights = true
		}
	}
	if !hasWeights {
		adj.IntensityFactor *= 0.9
		adj.SetsFactor *= 0.9
		note("нет утяжеляющего инвентаря: интенсивность ×0.9, подходы ×0.9 (вес тела)")
	}
}
func applyTrainingHours(adj *Adjustment, hours float64, note noteFunc) {
	if hours <= 0 {
		return
	}
	switch {
	case hours <= 30:
		adj.DurationFactor *= 0.75
		note("до 30 мин на тренировку: длительность ×0.75")
	case hours <= 45:
		adj.DurationFactor *= 0.9
		note("до 45 мин на тренировку: длительность ×0.9")
	case hours >= 90:
		adj.DurationFactor *= 1.1
		adj.SetsFactor *= 1.1
		note("90+ мин на тренировку: длительность ×1.1, подходы ×1.1")
	}
}
func weightRecommendationByGoal(goal string, hasWeights bool) string {
	g := strings.ToLower(strings.TrimSpace(goal))
	switch {
	case strings.Contains(g, "мышц") || strings.Contains(g, "gain") || strings.Contains(g, "mass"):
		if hasWeights {
			return "гири/штанга 70–85% 1ПМ"
		}
		return "собственный вес, длительные подходы"
	case strings.Contains(g, "похуд") || strings.Contains(g, "loss") || strings.Contains(g, "weight"):
		if hasWeights {
			return "гантели 2–5 кг, высокие повторы (15–20)"
		}
		return "собственный вес, циркулярная тренировка"
	default:
		if hasWeights {
			return "гантели 3–8 кг, средние повторы (10–15)"
		}
		return "собственный вес"
	}
}

func hasOrthopedicRestriction(restrictions []string) bool {
	for _, r := range restrictions {
		lower := strings.ToLower(r)
		if strings.Contains(lower, "ортопед") || strings.Contains(lower, "orthopedic") {
			return true
		}
	}
	return false
}

func hasWeightEquipment(equipment []string) bool {
	for _, e := range equipment {
		eq := strings.ToLower(strings.TrimSpace(e))
		if strings.Contains(eq, "гантел") || strings.Contains(eq, "dumbbell") ||
			strings.Contains(eq, "штанга") || strings.Contains(eq, "barbell") ||
			strings.Contains(eq, "гир") || strings.Contains(eq, "kettlebell") {
			return true
		}
	}
	return false
}

func WeightRecommendation(goal string, equipment, restrictions []string) string {
	if hasOrthopedicRestriction(restrictions) {
		return "собственный вес (ортопедические ограничения)"
	}
	return weightRecommendationByGoal(goal, hasWeightEquipment(equipment))
}
func HardeningProtocol(level, startTemp string) []string {
	switch level {
	case "beginner", "начинающий":
		return []string{
			"День 1–3: тёплый душ 30–40°C, 60 сек",
			"День 4–7: прохладный душ 20–25°C, 45 сек",
			"День 8+: прохладное обтирание 18–20°C, 60 сек",
		}
	case "intermediate", "продолжающий":
		return []string{
			"День 1–3: прохладный душ 20–22°C, 60 сек",
			"День 4–7: холодный душ 15–18°C, 45 сек",
			"День 8+: холодное обтирание 12–15°C, 60 сек",
		}
	case "advanced", "продвинутый":
		return []string{
			"День 1–3: холодный душ 15–18°C, 60 сек",
			"День 4–7: ледяной душ 10–12°C, 45 сек",
			"День 8+: обтирание снегом/льдом, 30 сек",
		}
	default:
		return []string{
			"День 1–3: тёплый душ 35–38°C, 60 сек",
			"День 4–7: прохладный душ 22–25°C, 45 сек",
		}
	}
}
func MorningExerciseProtocol(duration float64, focus string) []string {
	dur := int(duration)
	sec := func(n int) string { return strconv.Itoa(n) }
	switch focus {
	case "mobility", "суставы и подвижность":
		return []string{
			"Шейные вращения — " + sec(dur/3) + " сек",
			"Вращения плечами — " + sec(dur/3) + " сек",
			"Вращения тазом — " + sec(dur/3) + " сек",
			"Наклоны туловища — " + sec(dur/3) + " сек",
		}
	case "stretching", "растяжка":
		return []string{
			"Наклоны вперёд (позвоночник) — " + sec(dur/4) + " сек",
			"Растяжка задней поверхности бедра — " + sec(dur/4) + " сек",
			"Открытие грудной клетки — " + sec(dur/4) + " сек",
			"Растяжка икр — " + sec(dur/4) + " сек",
		}
	default:
		return []string{
			"Прыжки на месте — " + sec(dur/4) + " сек",
			"Отжимания от стены — " + sec(dur/4) + " сек",
			"Приседания — " + sec(dur/4) + " сек",
			"Планка — " + sec(dur/4) + " сек",
		}
	}
}
func finalizeAdjustment(adj Adjustment) Adjustment {
	adj.IntensityFactor = clampUnit(adj.IntensityFactor)
	adj.DurationFactor = clampUnit(adj.DurationFactor)
	adj.SetsFactor = clampUnit(adj.SetsFactor)
	if adj.SetsFactor < 0.5 {
		adj.SetsFactor = 0.5
	}
	return adj
}
func PersonalizeVector(vec []float64, in PersonalizationInput) ([]float64, []string) {
	if len(vec) == 0 {
		adj := Personalize(in)
		return vec, adj.Notes
	}
	adj := Personalize(in)
	out := make([]float64, len(vec))
	copy(out, vec)
	out[0] = clampUnit(out[0] * adj.IntensityFactor)
	if adj.IntensityCap > 0 && out[0] > adj.IntensityCap {
		out[0] = adj.IntensityCap
	}
	if len(out) > 1 {
		out[1] = clampUnit(out[1] * adj.DurationFactor)
	}
	if len(out) > 2 && adj.SessionsDelta != 0 {
		out[2] = clampUnit(out[2] + float64(adj.SessionsDelta)*0.15)
	}
	if len(out) > 4 {
		out[4] = clampUnit(out[4] * adj.SetsFactor)
	}
	return out, adj.Notes
}
func stringSliceFromAny(v interface{}) []string {
	switch typed := v.(type) {
	case nil:
		return nil
	case []string:
		return typed
	case []interface{}:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		parts := strings.FieldsFunc(typed, func(r rune) bool {
			return r == ',' || r == ';' || r == '|'
		})
		return parts
	default:
		return nil
	}
}
func firstNumberFromSurvey(v interface{}) float64 {
	s, ok := v.(string)
	if !ok {
		if f, ok := v.(float64); ok {
			return f
		}
		return 0
	}
	s = strings.ReplaceAll(s, ",", ".")
	start := -1
	for i, r := range s {
		if r >= '0' && r <= '9' {
			if start < 0 {
				start = i
			}
		} else if start >= 0 {
			if val, err := strconv.ParseFloat(s[start:i], 64); err == nil {
				return val
			}
			start = -1
		}
	}
	if start >= 0 {
		if val, err := strconv.ParseFloat(s[start:], 64); err == nil {
			return val
		}
	}
	return 0
}
func PersonalizationFromUser(
	user *entity.User,
	survey map[string]interface{},
	biometrics *Biometrics,
) PersonalizationInput {
	in := PersonalizationInput{Biometrics: biometrics, StressLevel: -1}
	if user != nil {
		in.Age = int(user.Age)
		in.Gender = user.Gender
		in.WeightKg = user.WeightKg
		in.HeightCm = float64(user.HeightCm)
		in.FitnessLevel = user.FitnessLevel
		in.SleepHours = float64(user.SleepHours)
		if len(user.Goals) > 0 {
			in.Goal = strings.ToLower(user.Goals[0])
		}
	}
	if survey != nil {
		in.Allergies = stringSliceFromAny(survey["allergies"])
		in.Restrictions = stringSliceFromAny(survey["restrictions"])
		in.TrainingLocation = stringSliceFromAny(survey["training_location"])
		in.EquipmentInventory = stringSliceFromAny(survey["equipment_inventory"])
		in.FoodBudget = surveyString(survey, "food_budget", "foodBudget")
		in.FoodPreferences = stringSliceFromAny(survey["food_preferences"])
		in.HardeningEnabled = surveyBool(survey, "hardening_enabled", "hardeningEnabled")
		in.HardeningLevel = surveyString(survey, "hardening_level", "hardeningLevel")
		in.HardeningStartTemp = surveyString(survey, "hardening_start_temp", "hardeningStartTemp")
		in.MorningExerciseEnabled = surveyBool(survey, "morning_exercise_enabled", "morningExerciseEnabled")
		in.MorningExerciseDuration = firstNumberFromSurvey(survey["morning_exercise_duration"])
		in.MorningExerciseFocus = surveyString(survey, "morning_exercise_focus", "morningExerciseFocus")
		in.ProgramType = surveyString(survey, "program_type", "programType")
		if in.Goal == "" {
			in.Goal = surveyString(survey, "goal", "goals")
		}
		if sh := firstNumberFromSurvey(survey["sleepHours"]); sh > 0 {
			in.SleepHours = sh
		}
		if th := firstNumberFromSurvey(survey["training_hours_per_day"]); th > 0 {
			in.TrainingHoursPerDay = th
		}
		in.MenstrualPhase = surveyString(survey, "menstrualPhase", "menstrual_phase", "cyclePhase")
		in.FlowIntensity = surveyString(survey, "flowIntensity", "flow_intensity")
		in.StressLevel = firstNumberFromSurvey(survey["stress"])
		if in.StressLevel <= 0 {
			in.StressLevel = firstNumberFromSurvey(survey["stressLevel"])
		}
		if in.StressLevel <= 0 && surveyGoalMentionsStress(survey["goals"]) {
			in.StressLevel = 6
		}
	}
	return in
}

func surveyBool(survey map[string]interface{}, keys ...string) bool {
	for _, key := range keys {
		if v, ok := survey[key]; ok {
			switch typed := v.(type) {
			case bool:
				return typed
			case string:
				return strings.EqualFold(typed, "true") || strings.EqualFold(typed, "yes") || strings.EqualFold(typed, "да")
			case float64:
				return typed != 0
			}
		}
	}
	return false
}
func surveyString(survey map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if v, ok := survey[key]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}
func surveyGoalMentionsStress(v interface{}) bool {
	for _, item := range stringSliceFromAny(v) {
		if strings.Contains(strings.ToLower(item), "стресс") || strings.Contains(strings.ToLower(item), "stress") {
			return true
		}
	}
	return false
}
func MenstrualPhaseFromCycle(startDate string, now time.Time) (phase string, flow string) {
	if strings.TrimSpace(startDate) == "" {
		return "", ""
	}
	trimmed := strings.TrimSpace(startDate)
	if len(trimmed) < 10 {
		return "", ""
	}
	start, err := time.Parse("2006-01-02", trimmed[:10])
	if err != nil {
		return "", ""
	}
	day := int(now.Sub(start).Hours()/24) + 1
	if day < 1 {
		return "", ""
	}
	switch {
	case day <= 5:
		return "menstruation", "heavy"
	case day <= 12:
		return "follicular", "medium"
	case day <= 16:
		return "ovulation", "medium"
	default:
		return "luteal", "light"
	}
}
