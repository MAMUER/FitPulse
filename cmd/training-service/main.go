package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	pb "github.com/MAMUER/project/api/gen/training"
	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/config"
	"github.com/MAMUER/project/internal/db"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/domain/port"
	"github.com/MAMUER/project/internal/domain/service"
	grpctls "github.com/MAMUER/project/internal/grpc"
	"github.com/MAMUER/project/internal/logger"
	"github.com/MAMUER/project/internal/metrics"
	"github.com/MAMUER/project/internal/middleware"
	"github.com/MAMUER/project/internal/planner"
	"github.com/MAMUER/project/internal/queue"
	"github.com/MAMUER/project/internal/repository/pgx"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/MAMUER/project/internal/sanitize"
	"github.com/MAMUER/project/internal/server"
	"github.com/MAMUER/project/internal/telemetry"
	"github.com/MAMUER/project/internal/validator"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	personalizedPlanName = "Персонализированная программа"
	serviceName          = "training-service"
)

func toInt32(v int64) int32 {
	if v < math.MinInt32 || v > math.MaxInt32 {
		return 0
	}
	return int32(v)
}

var trainingGoalByClass = map[string]string{
	"recovery":            "recovery",
	"endurance_basic":     "endurance_e1e2",
	"endurance_threshold": "threshold_e3",
	"power_hiit":          "strength_hiit",
	"overtraining":        "recovery",
	"illness":             "recovery",
	"unknown":             "general_fitness",
}

func mapClassToTrainingGoal(classificationClass string) string {
	if goal, ok := trainingGoalByClass[classificationClass]; ok {
		return goal
	}
	return "general_fitness"
}

type trainingServer struct {
	pb.UnimplementedTrainingServiceServer
	db            *sql.DB
	trainingSvc   service.TrainingService
	trainingRepo  port.TrainingRepository
	log           *logger.Logger
	rabbitQueue   queue.Publisher
	surveyRepo    *pgx.SurveyRepositoryPGX
	bioRepo       *pgx.BiometricRepositoryPGX
	healthRepo    port.UserHealthConditionRepository
	menstrualRepo port.UserMenstrualRepository
	ganURL        string
	classifierURL string
}

func (s *trainingServer) GeneratePlan(ctx context.Context, req *pb.GeneratePlanRequest) (*pb.GeneratePlanResponse, error) {
	if req.DurationWeeks == 0 {
		req.DurationWeeks = 4
	}
	if err := validator.ValidateGeneratePlanRequest(req); err != nil {
		s.log.Warn("Некорректный запрос на создание плана", zap.Error(err))
		return nil, fmt.Errorf("ошибка валидации запроса на создание плана: %w", err)
	}
	s.log.Info("Получен запрос GeneratePlan",
		zap.String("user_id", sanitize.LogString(req.UserId)),
		zap.String("class", sanitize.LogString(req.Classification)),
		zap.Int32("duration_weeks", req.DurationWeeks),
		zap.Int("available_days", len(req.AvailableDays)),
	)
	if err := ctx.Err(); err != nil {
		s.log.Warn("Запрос отменён", zap.Error(err))
		return nil, status.Error(codes.Canceled, "запрос отменён")
	}
	if _, ok := s.loadUserProfile(ctx, req.UserId); !ok {
		return nil, status.Error(codes.FailedPrecondition,
			"Заполните профиль: возраст, пол, вес и рост")
	}
	s.deleteExistingActivePlan(ctx, req.UserId)
	survey, _, _, _ := s.loadSurveyForUser(ctx, req.UserId)
	biometrics := s.loadBiometricsForUser(ctx, req.UserId)
	availableDays := prepareAvailableDays(req.AvailableDays)
	classificationClass := sanitize.String(req.Classification)
	if classificationClass == "" {
		classificationClass = s.resolveClassification(ctx, req.UserId, biometrics)
	}
	trainingGoal := mapClassToTrainingGoal(classificationClass)
	planID := uuid.New().String()
	startDate, endDate := s.calculatePlanDates(req.DurationWeeks)
	plan, weeks, ganParams, err := s.generatePlanData(ctx, req, classificationClass, survey, biometrics, availableDays)
	if err != nil {
		return nil, err
	}
	if s.trainingRepo == nil {
		return nil, status.Error(codes.Unavailable, errDatabaseError)
	}
	plan.ID = planID
	plan.UserID = req.UserId
	plan.Classification = classificationClass
	plan.DurationWeeks = int(req.DurationWeeks)
	plan.AvailableDays = availableDays
	plan.CreatedAt = startDate
	plan.UpdatedAt = endDate
	if plan.PlanData == nil {
		plan.PlanData = map[string]interface{}{}
	}
	plan.PlanData["weeks"] = planWeeksToMaps(weeks)

	if s.shouldPublishCalendar(survey) {
		events := s.generateCalendarEvents(plan, weeks, survey)
		plan.PlanData["calendar_events"] = events
	}

	if _, err := s.trainingRepo.CreatePlan(ctx, plan); err != nil {
		s.log.Error("Не удалось сохранить план", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to create plan")
	}
	s.publishPlanEvent(ctx, req.UserId, planID, classificationClass)
	planData := buildPlanData(plan, req, trainingGoal, weeks, ganParams)
	return &pb.GeneratePlanResponse{PlanId: planID, PlanData: planData}, nil
}
func (s *trainingServer) generatePlanData(
	ctx context.Context,
	req *pb.GeneratePlanRequest,
	classificationClass string,
	survey map[string]interface{},
	biometrics *planner.Biometrics,
	availableDays []int,
) (*entity.TrainingPlan, []*entity.PlanWeek, ganPlanParams, error) {
	ganParams := s.resolveGANParams(ctx, req.UserId, classificationClass)
	personalization := s.buildPersonalization(ctx, req.UserId, survey, biometrics)
	constraints := planner.PlanConstraints{
		DurationWeeks: int(req.DurationWeeks),
		AvailableDays: availableDays,
	}
	if ganParams.GenerationMethod == "gan" && len(ganParams.RawVector) > 0 {
		plan, weeks, err := planner.GeneratePlanFromGAN(
			classificationClass,
			ganParams.RawVector,
			constraints,
			personalization,
		)
		if err != nil {
			s.log.Error("Не удалось сгенерировать план через GAN", zap.Error(err))
			return nil, nil, ganParams, status.Error(codes.Internal, "failed to generate plan")
		}
		return plan, weeks, ganParams, nil
	}
	plan, weeks, err := planner.GeneratePlanFromTemplate(
		classificationClass,
		&entity.User{},
		survey,
		biometrics,
		constraints,
		personalization,
	)
	if err != nil {
		s.log.Error("Не удалось сгенерировать план через planner", zap.Error(err))
		return nil, nil, ganParams, status.Error(codes.Internal, "failed to generate plan")
	}
	return plan, weeks, ganParams, nil
}
func prepareAvailableDays(days []int32) []int {
	availableDays := make([]int, len(days))
	for i, d := range days {
		availableDays[i] = int(d)
	}
	if len(availableDays) == 0 {
		availableDays = []int{1, 3, 5}
	}
	return availableDays
}
func buildPlanData(plan *entity.TrainingPlan, req *pb.GeneratePlanRequest, trainingGoal string, weeks []*entity.PlanWeek, ganParams ganPlanParams) *pb.PlanData {
	data := &pb.PlanData{
		Class:              plan.Classification,
		DurationWeeks:      int32(req.DurationWeeks),
		TrainingGoal:       trainingGoal,
		GenerationMethod:   ganParams.GenerationMethod,
		GanIntensity:       ganParams.Intensity,
		GanDurationMinutes: clampInt32(int64(ganParams.DurationMinutes)),
		GanSessions:        clampInt32(int64(ganParams.SessionsPerWeek)),
		GanVector:          ganParams.RawVector,
		Weeks:              make([]*pb.PlanWeekData, 0, len(weeks)),
	}
	if name, ok := plan.PlanData["name"].(string); ok {
		data.Name = name
	}
	for _, week := range weeks {
		if week == nil {
			continue
		}
		data.Weeks = append(data.Weeks, buildPlanWeek(week))
	}
	return data
}
func buildPlanWeek(week *entity.PlanWeek) *pb.PlanWeekData {
	data := &pb.PlanWeekData{
		Week:                 week.WeekNumber,
		TotalTrainingDays:    week.TotalTrainingDays,
		TotalDurationMinutes: week.TotalDurationMinutes,
		Days:                 make([]*pb.PlanDayData, 0, len(week.Days)),
	}
	for _, day := range week.Days {
		if day == nil {
			continue
		}
		data.Days = append(data.Days, buildPlanDay(day))
	}
	return data
}
func buildPlanDay(day *entity.PlanDay) *pb.PlanDayData {
	data := &pb.PlanDayData{
		DayOfWeek:            day.DayOfWeek,
		TrainingDate:         day.TrainingDate.Format(time.RFC3339),
		TrainingType:         day.TrainingType,
		IsRestDay:            day.IsRestDay,
		TotalDurationMinutes: day.TotalDurationMinutes,
		Notes:                day.Notes,
		Exercises:            make([]*pb.PlanExerciseData, 0, len(day.Exercises)),
	}
	for _, exercise := range day.Exercises {
		if exercise == nil {
			continue
		}
		data.Exercises = append(data.Exercises, &pb.PlanExerciseData{
			Name:            exercise.ExerciseName,
			DurationMinutes: exercise.DurationMinutes,
			Intensity:       exercise.Intensity,
			Sets:            exercise.Sets,
			Reps:            exercise.Reps,
			RestSeconds:     exercise.RestSeconds,
			Description:     exercise.Description,
		})
	}
	return data
}
func buildPlanSummaries(plans []*entity.TrainingPlan) []*pb.TrainingPlan {
	pbPlans := make([]*pb.TrainingPlan, 0, len(plans))
	for _, plan := range plans {
		planData := &pb.PlanData{
			Name:          personalizedPlanName,
			TrainingGoal:  "recovery",
			DurationWeeks: toInt32(int64(plan.DurationWeeks)),
		}
		pbPlans = append(pbPlans, &pb.TrainingPlan{
			Id:          plan.ID,
			UserId:      plan.UserID,
			PlanData:    planData,
			GeneratedAt: timestamppb.New(plan.CreatedAt),
			StartDate:   timestamppb.New(plan.CreatedAt),
			EndDate:     timestamppb.New(plan.UpdatedAt),
			Status:      "active",
		})
	}
	return pbPlans
}
func (s *trainingServer) deleteExistingActivePlan(ctx context.Context, userID string) {
	if s.trainingRepo == nil {
		return
	}
	plans, _, err := s.trainingRepo.ListPlans(ctx, userID, 1, 50)
	if err != nil {
		s.log.Error("Не удалось получить существующие планы", zap.Error(err), zap.String("user_id", sanitize.LogString(userID)))
		return
	}
	for _, plan := range plans {
		s.log.Info("Удаление существующего плана для замены",
			zap.String("user_id", sanitize.LogString(userID)),
			zap.String("old_plan_id", sanitize.LogString(plan.ID)))
		if delErr := s.trainingRepo.DeletePlan(ctx, userID, plan.ID); delErr != nil {
			s.log.Error("Не удалось удалить старый план", zap.Error(delErr))
		}
	}
}
func (s *trainingServer) loadSurveyForUser(ctx context.Context, userID string) (map[string]interface{}, bool, *time.Time, error) {
	if s.surveyRepo == nil {
		return map[string]interface{}{}, false, nil, nil
	}
	return s.surveyRepo.LoadSurvey(ctx, userID)
}
func (s *trainingServer) buildPersonalization(
	ctx context.Context,
	userID string,
	survey map[string]interface{},
	biometrics *planner.Biometrics,
) planner.PersonalizationInput {
	prof, _ := s.loadUserProfile(ctx, userID)
	in := planner.PersonalizationFromUser(userEntityFromProfile(prof), survey, biometrics)
	in = s.applyMenstrualPhase(ctx, userID, in)
	in = s.applyHealthRestrictions(ctx, userID, in)
	return in
}
func userEntityFromProfile(prof userProfile) *entity.User {
	return &entity.User{
		Age:      int32(prof.Age),
		Gender:   genderFromCode(prof.Gender),
		HeightCm: int32(prof.Height),
		WeightKg: prof.Weight,
		Goals:    []string{goalFromCode(prof.Goal)},
	}
}
func (s *trainingServer) applyMenstrualPhase(
	ctx context.Context,
	userID string,
	in planner.PersonalizationInput,
) planner.PersonalizationInput {
	if s.menstrualRepo == nil || !isFemaleGender(in.Gender) {
		return in
	}
	cycles, err := s.menstrualRepo.ListCycles(ctx, userID)
	if err != nil || len(cycles) == 0 {
		s.log.Info("Персонализация: менструальный цикл учтён",
			zap.String("user_id", sanitize.LogString(userID)),
			zap.String("phase", in.MenstrualPhase),
		)
		return in
	}
	latest := latestCycle(cycles)
	if phase, flow := planner.MenstrualPhaseFromCycle(latest.CycleStartDate, time.Now()); phase != "" {
		in.MenstrualPhase = phase
		in.FlowIntensity = flow
	}
	s.log.Info("Персонализация: менструальный цикл учтён",
		zap.String("user_id", sanitize.LogString(userID)),
		zap.String("phase", in.MenstrualPhase),
	)
	return in
}
func latestCycle(cycles []*port.UserMenstrualCycle) *port.UserMenstrualCycle {
	latest := cycles[0]
	for _, cycle := range cycles[1:] {
		if cycle.CycleStartDate > latest.CycleStartDate {
			latest = cycle
		}
	}
	return latest
}
func (s *trainingServer) applyHealthRestrictions(
	ctx context.Context,
	userID string,
	in planner.PersonalizationInput,
) planner.PersonalizationInput {
	if s.healthRepo == nil {
		return in
	}
	conditions, err := s.healthRepo.List(ctx, userID)
	if err != nil {
		return in
	}
	for _, condition := range conditions {
		if condition == nil || !condition.IsActive {
			continue
		}
		if name := strings.TrimSpace(condition.ConditionName); name != "" {
			in.Restrictions = append(in.Restrictions, name)
		}
		if kind := strings.TrimSpace(condition.ConditionType); kind != "" {
			in.Restrictions = append(in.Restrictions, kind)
		}
	}
	return in
}
func genderFromCode(code float64) string {
	if code == 0 {
		return "female"
	}
	return "male"
}
func goalFromCode(code float64) string {
	switch int(code) {
	case 0:
		return "weight_loss"
	case 1:
		return "endurance"
	case 2:
		return "strength"
	case 3:
		return "general_health"
	default:
		return "general_health"
	}
}
func isFemaleGender(gender string) bool {
	switch strings.ToLower(strings.TrimSpace(gender)) {
	case "female", "f", "жен", "женский":
		return true
	default:
		return false
	}
}
func (s *trainingServer) temperatureBaseline(ctx context.Context, userID string) float64 {
	if s.trainingRepo == nil || userID == "" {
		return 0
	}
	avg, err := s.trainingRepo.AvgTemperature(ctx, userID)
	if err != nil {
		s.log.Warn("Не удалось рассчитать базлайн температуры", zap.Error(err), zap.String("user_id", sanitize.LogString(userID)))
		return 0
	}
	return math.Round(avg*10) / 10
}
func (s *trainingServer) resolveClassification(ctx context.Context, userID string, b *planner.Biometrics) string {
	const fallback = "endurance_basic"
	if s.classifierURL == "" || b == nil {
		return fallback
	}
	payload := map[string]interface{}{
		"user_id": userID,
		"physiological_data": map[string]interface{}{
			"heart_rate":               b.HeartRate,
			"heart_rate_variability":   b.HRV,
			"spo2":                     b.Spo2,
			"temperature":              b.Temperature,
			"temperature_baseline":     s.temperatureBaseline(ctx, userID),
			"sleep_hours":              b.SleepHours,
			"blood_pressure_systolic":  b.SystolicBP,
			"blood_pressure_diastolic": b.DiastolicBP,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fallback
	}
	endpoint := strings.TrimRight(s.classifierURL, "/") + "/classify"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fallback
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		s.log.Warn("Классификатор недоступен, используется endurance_basic", zap.Error(err))
		return fallback
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		s.log.Warn("Классификатор вернул ошибку", zap.Int("status", resp.StatusCode))
		return fallback
	}
	var out struct {
		PredictedClass string  `json:"predicted_class"`
		Confidence     float64 `json:"confidence"`
		DataQuality    string  `json:"data_quality"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return fallback
	}
	class := sanitize.String(out.PredictedClass)
	switch class {
	case "recovery", "endurance_basic", "endurance_threshold", "power_hiit", "overtraining", "illness":
	default:
		return fallback
	}
	s.log.Info("Класс состояния определён классификатором",
		zap.String("user_id", sanitize.LogString(userID)),
		zap.String("class", sanitize.LogString(class)),
		zap.Float64("confidence", out.Confidence),
		zap.String("data_quality", sanitize.LogString(out.DataQuality)),
	)
	return class
}
func (s *trainingServer) loadBiometricsForUser(ctx context.Context, userID string) *planner.Biometrics {
	if s.bioRepo == nil {
		return nil
	}
	metrics := map[string]float64{}
	metricTypes := []string{"heart_rate", "hrv", "spo2", "temperature", "systolic_pressure", "diastolic_pressure", "sleep_hours"}
	for _, metricType := range metricTypes {
		record, err := s.bioRepo.GetLatest(ctx, userID, metricType)
		if err == nil && record != nil {
			metrics[metricType] = record.Value
		}
	}
	return &planner.Biometrics{
		HRV:         metrics["hrv"],
		HeartRate:   metrics["heart_rate"],
		Spo2:        metrics["spo2"],
		SleepHours:  metrics["sleep_hours"],
		Temperature: metrics["temperature"],
		SystolicBP:  metrics["systolic_pressure"],
		DiastolicBP: metrics["diastolic_pressure"],
	}
}

type userProfile struct {
	Age    float64
	Gender float64
	Weight float64
	Height float64
	Goal   float64
}

func genderCode(g string) (float64, bool) {
	if strings.TrimSpace(g) == "" {
		return 0, false
	}
	switch strings.ToLower(g) {
	case "male":
		return 1, true
	case "female":
		return 0, true
	default:
		return 0, false
	}
}
func goalCode(g string) float64 {
	switch strings.ToLower(g) {
	case "weight_loss":
		return 0
	case "endurance":
		return 1
	case "strength":
		return 2
	case "general_health":
		return 3
	default:
		return 1
	}
}
func (s *trainingServer) loadUserProfile(ctx context.Context, userID string) (userProfile, bool) {
	prof := userProfile{}
	if s.trainingRepo == nil || userID == "" {
		return prof, false
	}
	p, err := s.trainingRepo.GetProfile(ctx, userID)
	if err != nil {
		s.log.Debug("Не удалось загрузить профиль пользователя",
			zap.String("user_id", sanitize.LogString(userID)), zap.Error(err))
		return prof, false
	}
	prof.Age = float64(p.Age)
	prof.Height = float64(p.HeightCm)
	prof.Weight = p.WeightKg
	genderSet := p.Gender != ""
	prof.Gender, _ = genderCode(p.Gender)
	prof.Goal = goalCode(p.Goal)
	complete := prof.Age > 0 && prof.Weight > 0 && prof.Height > 0 && genderSet
	return prof, complete
}
func classToGANIndex(classification string) int {
	switch classification {
	case "recovery":
		return 0
	case "endurance_basic":
		return 1
	case "endurance_threshold":
		return 2
	case "power_hiit":
		return 3
	case "overtraining":
		return 4
	case "illness":
		return 5
	default:
		return 1
	}
}

type ganPlanResponse struct {
	Status     string          `json:"status"`
	ClassIndex int             `json:"class_index"`
	Plans      []generatedPlan `json:"plans"`
	Model      string          `json:"model"`
}
type generatedPlan struct {
	Sample int       `json:"sample"`
	Plan   []float64 `json:"plan"`
}
type ganPlanParams struct {
	Intensity        float64
	DurationMinutes  int
	SessionsPerWeek  int
	RawVector        []float64
	GenerationMethod string
}

func (s *trainingServer) callGANService(classIndex int, prof userProfile) (*ganPlanResponse, error) {
	if s.ganURL == "" {
		return nil, errors.New("gan service url not configured")
	}
	reqBody := map[string]interface{}{
		"class_index": classIndex,
		"age":         prof.Age,
		"gender":      prof.Gender,
		"weight":      prof.Weight,
		"height":      prof.Height,
		"goal":        prof.Goal,
		"num_samples": 1,
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal gan request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, s.ganURL+"/gan/generate", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create gan request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 200 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gan request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gan service returned status %d", resp.StatusCode)
	}
	var gr ganPlanResponse
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil {
		return nil, fmt.Errorf("decode gan response: %w", err)
	}
	return &gr, nil
}
func vectorToGANParams(vec []float64) ganPlanParams {
	params := ganPlanParams{
		Intensity:        0.5,
		DurationMinutes:  45,
		SessionsPerWeek:  3,
		RawVector:        vec,
		GenerationMethod: "template",
	}
	if len(vec) == 0 {
		return params
	}
	intensity := vec[0] //nolint:gosec // G602 false positive: len(vec) is checked above
	if intensity < 0 {
		intensity = 0
	}
	if intensity > 1 {
		intensity = 1
	}
	params.Intensity = intensity
	if len(vec) > 1 {
		params.DurationMinutes = 30 + int(vec[1]*60)
	}
	if len(vec) > 2 {
		params.SessionsPerWeek = 1 + int(vec[2]*6)
		if params.SessionsPerWeek > 7 {
			params.SessionsPerWeek = 7
		}
		if params.SessionsPerWeek < 1 {
			params.SessionsPerWeek = 1
		}
	}
	params.GenerationMethod = "gan"
	return params
}
func (s *trainingServer) resolveGANParams(ctx context.Context, userID, classificationClass string) ganPlanParams {
	params := ganPlanParams{
		Intensity:        0.5,
		DurationMinutes:  45,
		SessionsPerWeek:  3,
		RawVector:        nil,
		GenerationMethod: "template",
	}
	prof, _ := s.loadUserProfile(ctx, userID)
	ganIdx := classToGANIndex(classificationClass)
	ganResp, ganErr := s.callGANService(ganIdx, prof)
	if ganErr != nil {
		s.log.Warn("GAN-сервис недоступен, используются шаблоны",
			zap.String("user_id", sanitize.LogString(userID)), zap.Error(ganErr))
		return params
	}
	if len(ganResp.Plans) > 0 && len(ganResp.Plans[0].Plan) > 0 {
		params = vectorToGANParams(ganResp.Plans[0].Plan)
		s.log.Info("План сгенерирован через GAN",
			zap.String("user_id", sanitize.LogString(userID)),
			zap.Float64("intensity", params.Intensity),
			zap.Int("duration_min", params.DurationMinutes),
			zap.Int("sessions_per_week", params.SessionsPerWeek),
			zap.String("model", ganResp.Model),
		)
	}
	return params
}
func (s *trainingServer) calculatePlanDates(durationWeeks int32) (time.Time, time.Time) {
	startDate := time.Now()
	endDate := startDate.AddDate(0, 0, int(durationWeeks)*7)
	return startDate, endDate
}
func (s *trainingServer) shouldPublishCalendar(survey map[string]interface{}) bool {
	if survey == nil {
		return false
	}
	programType := surveyStringLocal(survey, "program_type", "programType")
	return programType == "week" || programType == "month"
}

const dateLayout = "2006-01-02"

func (s *trainingServer) generateCalendarEvents(plan *entity.TrainingPlan, weeks []*entity.PlanWeek, survey map[string]interface{}) []map[string]interface{} {
	var events []map[string]interface{}
	startDate := plan.CreatedAt
	durationDays := plan.DurationWeeks * 7

	events = append(events, s.trainingCalendarEvents(plan, weeks, startDate)...)

	if hardeningEnabled(survey) {
		events = append(events, s.hardeningCalendarEvents(startDate, durationDays)...)
	}
	if morningEnabled(survey) {
		events = append(events, s.morningExerciseCalendarEvents(startDate, durationDays)...)
	}
	return events
}

func (s *trainingServer) trainingCalendarEvents(plan *entity.TrainingPlan, weeks []*entity.PlanWeek, startDate time.Time) []map[string]interface{} {
	var events []map[string]interface{}
	dayOffset := 0
	for _, week := range weeks {
		for _, day := range week.Days {
			if day.IsRestDay {
				continue
			}
			eventDate := startDate.AddDate(0, 0, dayOffset)
			title := fmt.Sprintf("День %d: %s", dayOffset+1, day.TrainingType)
			if day.TrainingType == "" {
				title = fmt.Sprintf("День %d: тренировка", dayOffset+1)
			}
			events = append(events, map[string]interface{}{
				"key":         eventDate.Format(dateLayout),
				"title":       title,
				"type":        "training",
				"time":        "19:00",
				"info":        fmt.Sprintf("%d мин", day.TotalDurationMinutes),
				"color":       "#19d8da",
				"plan_day_id": day.ID,
				"plan_id":     plan.ID,
			})
			dayOffset++
		}
	}
	return events
}

func (s *trainingServer) hardeningCalendarEvents(startDate time.Time, durationDays int) []map[string]interface{} {
	var events []map[string]interface{}
	for d := 0; d < durationDays; d++ {
		eventDate := startDate.AddDate(0, 0, d)
		events = append(events, map[string]interface{}{
			"key":   eventDate.Format(dateLayout),
			"title": fmt.Sprintf("Закаливание день %d", d+1),
			"type":  "recovery",
			"time":  "08:00",
			"info":  "Прохладный душ / обтирание",
			"color": "#a78bfa",
		})
	}
	return events
}

func (s *trainingServer) morningExerciseCalendarEvents(startDate time.Time, durationDays int) []map[string]interface{} {
	var events []map[string]interface{}
	for d := 0; d < durationDays; d++ {
		eventDate := startDate.AddDate(0, 0, d)
		events = append(events, map[string]interface{}{
			"key":   eventDate.Format(dateLayout),
			"title": "Утренняя зарядка",
			"type":  "recovery",
			"time":  "07:30",
			"info":  "5–15 мин",
			"color": "#ff9947",
		})
	}
	return events
}

func hardeningEnabled(survey map[string]interface{}) bool {
	return surveyBoolLocal(survey, "hardening_enabled", "hardeningEnabled")
}

func morningEnabled(survey map[string]interface{}) bool {
	return surveyBoolLocal(survey, "morning_exercise_enabled", "morningExerciseEnabled")
}
func surveyStringLocal(survey map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if v, ok := survey[key]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}
func surveyBoolLocal(survey map[string]interface{}, keys ...string) bool {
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

const errDatabaseError = "database error"

func (s *trainingServer) publishPlanEvent(ctx context.Context, userID, planID, classificationClass string) {
	event := map[string]interface{}{
		"event": "plan_generated", "user_id": userID, "plan_id": planID,
		"class": classificationClass, "timestamp": time.Now(),
	}
	if s.rabbitQueue != nil {
		if pubErr := s.rabbitQueue.Publish(ctx, event); pubErr != nil {
			s.log.Warn("Не удалось опубликовать событие", zap.Error(pubErr))
		}
	}
}
func (s *trainingServer) GetPlan(ctx context.Context, req *pb.GetPlanRequest) (*pb.TrainingPlan, error) {
	s.log.Debug("GetPlan", zap.String("plan_id", sanitize.LogString(req.PlanId)))
	if s.trainingRepo == nil {
		return nil, status.Error(codes.Unavailable, errDatabaseError)
	}
	userID, _ := ctx.Value(middleware.UserIDKey).(string)
	plan, err := s.trainingRepo.GetPlan(ctx, userID, req.PlanId)
	if err != nil {
		if apperrors.IsNotFound(err) {
			return nil, status.Error(codes.NotFound, "plan not found")
		}
		s.log.Error("Не удалось выполнить запрос плана", zap.Error(err), zap.String("plan_id", sanitize.LogString(req.PlanId)))
		return nil, status.Error(codes.Internal, errDatabaseError)
	}
	planDataOut := &pb.PlanData{
		Name:          mapString(plan.PlanData["name"]),
		Class:         plan.Classification,
		TrainingGoal:  mapString(plan.PlanData["training_goal"]),
		DurationWeeks: clampInt32(int64(plan.DurationWeeks)),
		Weeks:         planWeeksFromAny(plan.PlanData["weeks"]),
	}
	if planDataOut.Name == "" {
		planDataOut.Name = personalizedPlanName
	}
	return &pb.TrainingPlan{
		Id:          plan.ID,
		UserId:      plan.UserID,
		PlanData:    planDataOut,
		GeneratedAt: timestamppb.New(plan.CreatedAt),
		StartDate:   timestamppb.New(plan.CreatedAt),
		EndDate:     timestamppb.New(plan.UpdatedAt),
		Status:      "active",
	}, nil
}
func (s *trainingServer) ListPlans(ctx context.Context, req *pb.ListPlansRequest) (*pb.ListPlansResponse, error) {
	if err := validator.ValidateListPlansRequest(req); err != nil {
		s.log.Warn("Некорректный запрос списка планов", zap.Error(err))
		return nil, fmt.Errorf("validate list plans request: %w", err)
	}
	s.log.Debug("ListPlans", zap.String("user_id", sanitize.LogString(req.UserId)))
	if s.trainingRepo == nil {
		return nil, status.Error(codes.Unavailable, errDatabaseError)
	}
	plans, total, err := s.trainingRepo.ListPlans(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		s.log.Error("Не удалось получить список планов", zap.Error(err))
		return nil, status.Error(codes.Internal, errDatabaseError)
	}
	return &pb.ListPlansResponse{Plans: buildPlanSummaries(plans), Total: clampInt32(int64(total))}, nil
}
func (s *trainingServer) CompleteWorkout(ctx context.Context, req *pb.CompleteWorkoutRequest) (*pb.CompleteWorkoutResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "запрос не может быть nil")
	}
	if err := validator.ValidateCompleteWorkoutRequest(req); err != nil {
		s.log.Warn("Некорректный запрос завершения тренировки", zap.Error(err))
		return nil, fmt.Errorf("validate complete workout request: %w", err)
	}
	s.log.Info("Завершение тренировки",
		zap.String("user_id", sanitize.LogString(req.UserId)),
		zap.String("plan_id", sanitize.LogString(req.PlanId)),
		zap.String("workout_id", sanitize.LogString(req.WorkoutId)),
	)
	feedback := sanitize.String(req.Feedback)
	if s.trainingRepo == nil {
		return nil, status.Error(codes.Unavailable, errDatabaseError)
	}
	exists, err := s.trainingRepo.WorkoutExists(ctx, req.UserId, req.PlanId, req.WorkoutId)
	if err != nil {
		s.log.Error("Не удалось проверить существующее выполнение", zap.Error(err))
		return nil, status.Error(codes.Internal, errDatabaseError)
	}
	if exists {
		return &pb.CompleteWorkoutResponse{Success: false}, nil
	}
	if err := s.trainingRepo.AddWorkoutCompletion(ctx, req.UserId, req.PlanId, req.WorkoutId, feedback); err != nil {
		s.log.Error("Не удалось сохранить выполнение", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to save completion")
	}
	completedCount, err := s.trainingRepo.CountCompletedWorkouts(ctx, req.UserId)
	if err != nil {
		s.log.Error("Не удалось подсчитать выполнения", zap.Error(err))
		completedCount = 0
	}
	achievementCode := achievementCodeFor(completedCount)
	if achievementCode != "" {
		achievementID, lookupErr := s.trainingRepo.GetAchievementIDByCode(ctx, achievementCode)
		if lookupErr != nil {
			s.log.Warn("Не удалось найти достижение по коду", zap.Error(lookupErr), zap.String("achievement_code", achievementCode))
		} else {
			if execErr := s.trainingRepo.AddAchievement(ctx, req.UserId, achievementID); execErr != nil {
				s.log.Warn("Не удалось записать достижение", zap.Error(execErr), zap.String("achievement_id", sanitize.LogString(achievementID)))
			}
		}
	}
	return &pb.CompleteWorkoutResponse{Success: true, AchievementId: achievementCode}, nil
}

func achievementCodeFor(completedCount int) string {
	switch completedCount {
	case 1:
		return "first_workout"
	case 7:
		return "streak_7"
	case 10:
		return "ten_workouts"
	case 30:
		return "streak_30"
	case 50:
		return "fifty_workouts"
	default:
		return ""
	}
}

func (s *trainingServer) GetProgress(ctx context.Context, req *pb.GetProgressRequest) (*pb.GetProgressResponse, error) {
	if err := validator.ValidateGetProgressRequest(req); err != nil {
		s.log.Warn("Некорректный запрос прогресса", zap.Error(err))
		return nil, fmt.Errorf("validate get progress request: %w", err)
	}
	s.log.Debug("GetProgress", zap.String("user_id", sanitize.LogString(req.UserId)))
	if s.trainingRepo == nil {
		return nil, status.Error(codes.Unavailable, errDatabaseError)
	}
	progress, err := s.trainingRepo.GetProgress(ctx, req.UserId)
	if err != nil {
		s.log.Error("Не удалось получить прогресс", zap.Error(err))
		return nil, status.Error(codes.Internal, errDatabaseError)
	}
	totalWorkouts := int32(0)
	completedWorkouts := int32(0)
	if total, ok := progress["total_plans"].(int64); ok {
		totalWorkouts = toInt32(total)
	}
	if completed, ok := progress["completed_workouts"].(int64); ok {
		completedWorkouts = toInt32(completed)
	}
	completionRate := 0.0
	if rate, ok := progress["completion_rate"].(float64); ok {
		completionRate = rate
	}
	return &pb.GetProgressResponse{
		TotalWorkouts:     totalWorkouts,
		CompletedWorkouts: completedWorkouts,
		CompletionRate:    completionRate,
		History:           []*pb.WorkoutCompletion{},
	}, nil
}
func planWeeksFromMaps(weeks []map[string]interface{}) []*pb.PlanWeekData {
	result := make([]*pb.PlanWeekData, 0, len(weeks))
	for _, week := range weeks {
		result = append(result, planWeekFromMap(week))
	}
	return result
}
func planWeeksFromAny(value interface{}) []*pb.PlanWeekData {
	switch typed := value.(type) {
	case []map[string]interface{}:
		return planWeeksFromMaps(typed)
	case []interface{}:
		result := make([]*pb.PlanWeekData, 0, len(typed))
		for _, item := range typed {
			if week, ok := item.(map[string]interface{}); ok {
				result = append(result, planWeekFromMap(week))
			}
		}
		return result
	default:
		return nil
	}
}
func planWeekFromMap(week map[string]interface{}) *pb.PlanWeekData {
	data := &pb.PlanWeekData{
		Week:                 mapInt32(week["week_number"]),
		TotalTrainingDays:    mapInt32(week["total_training_days"]),
		TotalDurationMinutes: mapInt32(week["total_duration_minutes"]),
		Days:                 make([]*pb.PlanDayData, 0),
	}
	if days, ok := week["days"].([]interface{}); ok {
		for _, item := range days {
			if day, ok := item.(map[string]interface{}); ok {
				data.Days = append(data.Days, planDayFromMap(day))
			}
		}
	}
	return data
}
func planDayFromMap(day map[string]interface{}) *pb.PlanDayData {
	data := &pb.PlanDayData{
		DayOfWeek:            mapInt32(day["day_of_week"]),
		TrainingDate:         mapString(day["training_date"]),
		TrainingType:         mapString(day["training_type"]),
		Notes:                mapString(day["notes"]),
		TotalDurationMinutes: mapInt32(day["duration"]),
		Exercises:            make([]*pb.PlanExerciseData, 0),
	}
	if val, ok := day["is_rest_day"].(bool); ok {
		data.IsRestDay = val
	}
	if exercises, ok := day["exercises"].([]interface{}); ok {
		for _, item := range exercises {
			if exercise, ok := item.(map[string]interface{}); ok {
				data.Exercises = append(data.Exercises, planExerciseFromMap(exercise))
			}
		}
	}
	return data
}
func planExerciseFromMap(ex map[string]interface{}) *pb.PlanExerciseData {
	data := &pb.PlanExerciseData{
		Name:            mapString(ex["exercise_name"]),
		DurationMinutes: mapInt32(ex["duration"]),
		Sets:            mapInt32(ex["sets"]),
		Reps:            mapInt32(ex["reps"]),
		RestSeconds:     mapInt32(ex["rest_seconds"]),
		Description:     mapString(ex["description"]),
	}
	if val, ok := ex["intensity"].(float64); ok {
		data.Intensity = val
	}
	return data
}
func clampInt32(v int64) int32 {
	if v > math.MaxInt32 {
		return math.MaxInt32
	}
	if v < math.MinInt32 {
		return math.MinInt32
	}
	return int32(v)
}
func mapInt32(value interface{}) int32 {
	switch typed := value.(type) {
	case int32:
		return typed
	case int:
		return clampInt32(int64(typed))
	case int64:
		return clampInt32(typed)
	case float64:
		return clampInt32(int64(typed))
	default:
		return 0
	}
}
func mapString(value interface{}) string {
	if str, ok := value.(string); ok {
		return str
	}
	return ""
}
func planWeeksToMaps(weeks []*entity.PlanWeek) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(weeks))
	for _, week := range weeks {
		if week == nil {
			continue
		}
		days := make([]map[string]interface{}, 0, len(week.Days))
		for _, day := range week.Days {
			if day == nil {
				continue
			}
			exercises := make([]map[string]interface{}, 0, len(day.Exercises))
			for _, exercise := range day.Exercises {
				if exercise == nil {
					continue
				}
				exercises = append(exercises, map[string]interface{}{
					"exercise_name": exercise.ExerciseName,
					"duration":      int(exercise.DurationMinutes),
					"intensity":     exercise.Intensity,
					"sets":          int(exercise.Sets),
					"reps":          int(exercise.Reps),
					"rest_seconds":  int(exercise.RestSeconds),
					"description":   exercise.Description,
				})
			}
			days = append(days, map[string]interface{}{
				"day_of_week":   int(day.DayOfWeek),
				"training_date": day.TrainingDate.Format(time.RFC3339),
				"training_type": day.TrainingType,
				"is_rest_day":   day.IsRestDay,
				"duration":      int(day.TotalDurationMinutes),
				"notes":         day.Notes,
				"exercises":     exercises,
			})
		}
		result = append(result, map[string]interface{}{
			"week_number":            int(week.WeekNumber),
			"total_training_days":    int(week.TotalTrainingDays),
			"total_duration_minutes": int(week.TotalDurationMinutes),
			"days":                   days,
		})
	}
	return result
}
func buildWeeklyWorkouts(planData map[string]interface{}, availableDays []int32) []map[string]interface{} {
	workouts := make([]map[string]interface{}, 0, len(availableDays))
	exercises := extractExercises(planData)
	scheduleMap := extractScheduleMap(planData)
	duration := extractDuration(planData)
	trainingType := extractTrainingType(planData)
	primaryEx := ""
	if p, ok := planData["primary_exercise"].(string); ok {
		primaryEx = p
	}
	for _, dayIdx := range availableDays {
		ex := ""
		if scheduled, ok := scheduleMap[int(dayIdx)]; ok && scheduled != "" {
			ex = scheduled
		} else if primaryEx != "" {
			ex = primaryEx
		} else if len(exercises) > 0 {
			ex = exercises[0]
		} else {
			ex = "active_recovery"
		}
		workouts = append(workouts, map[string]interface{}{
			"type":      trainingType,
			"duration":  duration,
			"exercises": []string{ex},
		})
	}
	return workouts
}
func extractExercises(planData map[string]interface{}) []string {
	exercisesRaw := planData["exercises"]
	var exercises []string
	switch v := exercisesRaw.(type) {
	case []interface{}:
		for _, e := range v {
			if s, ok := e.(string); ok {
				exercises = append(exercises, s)
			}
		}
	case []string:
		exercises = v
	}
	return exercises
}
func extractScheduleMap(planData map[string]interface{}) map[int]string {
	weeklySchedule := planData["weekly_schedule"]
	scheduleMap := make(map[int]string)
	if m, ok := weeklySchedule.(map[string]interface{}); ok {
		for dayName, exVal := range m {
			if exStr, ok := exVal.(string); ok {
				dayIdx := dayNameToIndex(dayName)
				if dayIdx >= 0 {
					scheduleMap[dayIdx] = exStr
				}
			}
		}
	}
	return scheduleMap
}
func extractDuration(planData map[string]interface{}) int {
	duration := 30
	if d, ok := planData["duration_minutes"].(int); ok {
		duration = d
	} else if d, ok := planData["duration_minutes"].(float64); ok {
		duration = int(d)
	}
	return duration
}
func extractTrainingType(planData map[string]interface{}) string {
	trainingType := "general"
	if t, ok := planData["training_type"].(string); ok {
		trainingType = t
	}
	return trainingType
}
func dayNameToIndex(name string) int {
	switch strings.ToLower(name) {
	case "monday":
		return 0
	case "tuesday":
		return 1
	case "wednesday":
		return 2
	case "thursday":
		return 3
	case "friday":
		return 4
	case "saturday":
		return 5
	case "sunday":
		return 6
	default:
		return -1
	}
}
func generateBasicWeeklyWorkouts(class string, availableDays []int32) []map[string]interface{} {
	workouts := make([]map[string]interface{}, 0, len(availableDays))
	workoutTypes := map[string]map[string]interface{}{
		"recovery":    {"type": "recovery", "duration": 30, "exercises": []string{"лёгкая разминка", "растяжка", "дыхательные упражнения"}},
		"strength":    {"type": "strength", "duration": 45, "exercises": []string{"приседания", "отжимания", "станов тяга", "жим лёжа"}},
		"cardio":      {"type": "cardio", "duration": 40, "exercises": []string{"бег", "скакалка", "берпи", "махи ногами"}},
		"flexibility": {"type": "flexibility", "duration": 35, "exercises": []string{"йога", "пилатес", "растяжка"}},
		"hiit":        {"type": "hiit", "duration": 25, "exercises": []string{"спринт", "прыжки", "альпинист"}},
	}
	wt := workoutTypes[class]
	if wt == nil {
		wt = workoutTypes["recovery"]
	}
	for range availableDays {
		wcopy := make(map[string]interface{})
		for k, v := range wt {
			wcopy[k] = v
		}
		workouts = append(workouts, wcopy)
	}
	return workouts
}
func connectDatabase(dbCfg db.Config, log *logger.Logger) *sql.DB {
	database, err := db.NewConnection(dbCfg)
	if err != nil {
		log.Fatal("Не удалось подключиться к базе данных", zap.Error(err))
	}
	return database
}
func createRabbitQueue(rabbitURL, queueName string, log *logger.Logger) queue.Publisher {
	if rabbitURL == "" {
		return nil
	}
	rabbitQueue, err := queue.NewPublisher(rabbitURL, queueName, log)
	if err != nil {
		log.Warn("Не удалось подключиться к RabbitMQ", zap.Error(err))
		return nil
	}
	log.Info("RabbitMQ connected", zap.String("queue", sanitize.LogString(queueName)))
	return rabbitQueue
}

type trainingServerDeps struct {
	db              *sql.DB
	trainingSvc     service.TrainingService
	trainingRepo    port.TrainingRepository
	rabbitQueue     queue.Publisher
	jwtPublicKeyPEM string
	surveyRepo      *pgx.SurveyRepositoryPGX
	bioRepo         *pgx.BiometricRepositoryPGX
}

func setupGRPCServer(log *logger.Logger, deps trainingServerDeps) (*grpc.Server, *trainingServer) {
	serverOpts := []grpc.ServerOption{grpc.ChainUnaryInterceptor(
		middleware.RecoveryGRPC(log.Logger),
		middleware.CorrelationIDGRPC(),
		middleware.GRPCAuthInterceptor(deps.jwtPublicKeyPEM, log.Logger),
		metrics.UnaryServerInterceptor(serviceName),
	), telemetry.ServerHandlerOption()}
	s, healthServer := grpctls.NewServerWithHealth(serverOpts...)
	ts := &trainingServer{
		db:            deps.db,
		trainingSvc:   deps.trainingSvc,
		trainingRepo:  deps.trainingRepo,
		log:           log,
		rabbitQueue:   deps.rabbitQueue,
		surveyRepo:    deps.surveyRepo,
		bioRepo:       deps.bioRepo,
		healthRepo:    pgrepo.NewUserHealthConditionRepository(deps.db),
		menstrualRepo: pgrepo.NewUserMenstrualRepository(deps.db),
		classifierURL: config.GetEnv("CLASSIFIER_URL", "http://classifier:8001"),
	}
	pb.RegisterTrainingServiceServer(s, ts)
	healthServer.SetServingStatus("training.v1.TrainingService", grpc_health_v1.HealthCheckResponse_SERVING)
	return s, ts
}
func main() {
	log := logger.New(serviceName)
	defer func() { _ = log.Sync() }()
	shutdownTraces := telemetry.InitTracer()
	defer func() {
		if err := shutdownTraces(context.Background()); err != nil {
			log.Warn("Не удалось завершить traces", zap.Error(err))
		}
	}()
	port, metricsPort, jwtPublicKeyPEM, dbCfg, ganServiceURL := loadTrainingConfig()
	metricsSrv := server.CreateMetricsServer(metricsPort)
	database, pgxPool, trainingSvc, trainingRepo, rabbitQueue, surveyRepo, bioRepo := initTrainingServices(dbCfg, log)
	defer func() {
		if closeErr := database.Close(); closeErr != nil {
			log.Error("Ошибка закрытия базы данных", zap.Error(closeErr))
		}
	}()
	defer func() {
		pgxPool.Close()
	}()
	s, ts := setupGRPCServer(log, trainingServerDeps{
		db:              database,
		trainingSvc:     trainingSvc,
		trainingRepo:    trainingRepo,
		rabbitQueue:     rabbitQueue,
		jwtPublicKeyPEM: jwtPublicKeyPEM,
		surveyRepo:      surveyRepo,
		bioRepo:         bioRepo,
	})
	ts.ganURL = ganServiceURL
	lis, err := net.Listen("tcp", ":"+port) // #nosec G102 -- под слушает 0.0.0.0, как требует Kubernetes
	if err != nil {
		log.Fatal("Не удалось запустить сервер", zap.Error(err))
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Info("Запуск сервера метрик", zap.String("port", sanitize.LogString(metricsPort)))
		if err := metricsSrv.ListenAndServe(); err != nil && !strings.Contains(err.Error(), "Server closed") {
			log.Fatal("Сервер метрик завершил работу с ошибкой", zap.Error(err))
		}
	}()
	go func() {
		log.Info("Запуск training-service", zap.String("port", sanitize.LogString(port)))
		if err := s.Serve(lis); err != nil && !strings.Contains(err.Error(), "Server closed") {
			log.Fatal("Не удалось запустить сервер", zap.Error(err))
		}
	}()
	<-ctx.Done()
	log.Info("Остановка training-service")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.GracefulStop()
	}()
	go func() {
		defer wg.Done()
		if shutdownErr := metricsSrv.Shutdown(shutdownCtx); shutdownErr != nil {
			log.Warn("Metrics server shutdown returned an error", zap.Error(shutdownErr))
		}
	}()
	wg.Wait()
	log.Info("Training service остановлен")
}
func stringValue(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
func int32Value(ni sql.NullInt32) int32 {
	if ni.Valid {
		return ni.Int32
	}
	return 0
}
func float64Value(nf sql.NullFloat64) float64 {
	if nf.Valid {
		return nf.Float64
	}
	return 0
}
func loadTrainingConfig() (port, metricsPort, jwtPublicKeyPEM string, dbCfg db.Config, ganServiceURL string) {
	config.InitViper(serviceName)
	port = config.GetEnv("TRAINING_SERVICE_PORT", "50053")
	metricsPort = config.GetEnv("TRAINING_SERVICE_METRICS_PORT", "9095")
	jwtPublicKeyPEM = config.GetEnv("JWT_PUBLIC_KEY_PEM")
	ganServiceURL = config.GetEnv("GAN_SERVICE_URL", "")
	dbCfg = db.Config{
		Host:     config.GetEnv("DB_HOST"),
		Port:     config.GetEnv("DB_PORT"),
		User:     config.GetEnv("POSTGRES_USER"),
		Password: config.GetEnv("POSTGRES_PASSWORD"),
		DBName:   config.GetEnv("POSTGRES_DB"),
		SSLMode:  config.GetEnv("DB_SSLMODE"),
	}
	return port, metricsPort, jwtPublicKeyPEM, dbCfg, ganServiceURL
}
func initTrainingServices(dbCfg db.Config, log *logger.Logger) (*sql.DB, *pgxpool.Pool, service.TrainingService, port.TrainingRepository, queue.Publisher, *pgx.SurveyRepositoryPGX, *pgx.BiometricRepositoryPGX) {
	database := connectDatabase(dbCfg, log)
	pgxPool, err := db.NewPgxPool(dbCfg)
	if err != nil {
		log.Fatal("Не удалось подключиться к пулу pgx", zap.Error(err))
	}
	trainingRepo := pgx.NewTrainingRepositoryPGX(pgxPool)
	trainingSvc := service.NewTrainingService(trainingRepo, trainingRepo)
	surveyRepo := pgx.NewSurveyRepositoryPGX(pgxPool)
	bioRepo := pgx.NewBiometricRepositoryPGX(pgxPool)
	rabbitURL := config.GetEnv("RABBITMQ_URL", "")
	queueName := config.GetEnv("TRAINING_QUEUE_NAME", "training_events")
	rabbitQueue := createRabbitQueue(rabbitURL, queueName, log)
	return database, pgxPool, trainingSvc, trainingRepo, rabbitQueue, surveyRepo, bioRepo
}
