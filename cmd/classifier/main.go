package main

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"github.com/MAMUER/project/internal/config"
	"github.com/MAMUER/project/internal/logger"
	"github.com/MAMUER/project/internal/metrics"
	"github.com/MAMUER/project/internal/middleware"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/MAMUER/project/internal/sanitize"
	"github.com/MAMUER/project/internal/server"
)

type classifierServer struct {
	log                *logger.Logger
	onnxClassifier     *ONNXClassifier
	treeModel          *TreeModel
	personalClassifier *PersonalDeltaClassifier
}

// activeModel возвращает приоритетную модель: деревья HistGradientBoosting
// точнее линейной аппроксимации (99.9% против ~71%).
func (s *classifierServer) activeModel() scoreModel {
	if s.treeModel != nil {
		return s.treeModel
	}
	if s.onnxClassifier != nil {
		return s.onnxClassifier
	}
	if s.personalClassifier != nil {
		return s.personalClassifier.classifier
	}
	return nil
}

const (
	trainingClassCount    = 7
	contentTypeJSON       = "application/json"
	headerContentType     = "Content-Type"
	mlSwitchThreshold     = 0.25
	unknownClass          = 6
	modelRuleBased        = "rule-based"
	modelML               = "ml"
	errMethodNotSupported = "Метод не поддерживается"
)

var trainingClasses = map[int]struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	HrRange         string   `json:"hr_range"`
	Hrv             string   `json:"hrv"`
	Spo2            string   `json:"spo2"`
	Recommendations []string `json:"recommendations"`
}{
	0: {
		Name:        "recovery",
		Description: "Низкая нагрузка + высокий HRV + хорошее восстановление",
		HrRange:     "50-65% HRmax",
		Hrv:         "Высокий",
		Spo2:        "96-99%",
		Recommendations: []string{
			"Лёгкая активность (ходьба, йога)",
			"Растяжка и мобилизация",
			"Плавание в лёгком темпе",
			"Велопрогулка без напряжения",
		},
	},
	1: {
		Name:        "endurance_basic",
		Description: "Работа ниже лактатного порога, устойчивая кардиореспираторная система",
		HrRange:     "65-80% HRmax",
		Hrv:         "Умеренный",
		Spo2:        "95-98%",
		Recommendations: []string{
			"Бег в аэробной зоне",
			"Велосипед (средняя интенсивность)",
			"Плавание (дистанция)",
			"Лыжи/беговые лыжи",
		},
	},
	2: {
		Name: "endurance_threshold",

		Description: "Нагрузка вблизи анаэробного порога, баланс лактата",
		HrRange:     "80-90% HRmax",
		Hrv:         "Сниженный",
		Spo2:        "93-96%",
		Recommendations: []string{
			"Темповый бег",
			"Интервалы на пороге",
			"Fartlek тренировки",
			"Критическая мощность (велосипед)",
		},
	},
	3: {
		Name: "power_hiit",

		Description: "Высокая вариабельность пульса + постнагрузочная гипертензия + стресс-реакция",
		HrRange:     "90-100% HRmax",
		Hrv:         "Резкое падение",
		Spo2:        "90-94%",
		Recommendations: []string{
			"HIIT интервалы",
			"Силовые тренировки",
			"Спринты",
			"CrossFit/WOD",
		},
	},
	4: {
		Name: "overtraining",

		Description: "Повышенный пульс в покое + низкий HRV + усталость + ухудшение сна",
		HrRange:     "Повышение в покое на 5-10% от нормы",
		Hrv:         "Значительно снижен",
		Spo2:        "95-98%",
		Recommendations: []string{
			"Полный отдых 1-3 дня",
			"Снижение объёма тренировок на 50%",
			"Консультация с тренером/спорт-медиком",
			"Акцент на сон и питание",
		},
	},
	5: {
		Name: "illness",

		Description: "Повышение температуры + общая слабость + отклонения в детоксикации",
		HrRange:     "Повышение на 10-20% от нормы",
		Hrv:         "Сниженный",
		Spo2:        "<95% при лихорадке",
		Recommendations: []string{
			"Прекратить все тренировки",
			"Обратиться к врачу при температуре >37.5°C",
			"Обильное питьё и постельный режим",
			"Возобновить тренировки только после выздоровления",
		},
	},
	6: {
		Name: "unknown",

		Description: "Данные противоречивы, требуется повторное измерение или консультация специалиста",
		HrRange:     "—",
		Hrv:         "—",
		Spo2:        "—",
		Recommendations: []string{
			"Повторите измерения через 30-60 минут",
			"Сравните показатели с базовыми значениями",
			"Присмотритесь к самочувствию: усталость, боль, головная боль",
			"При сомнениях откажитесь от тренировки",
		},
	},
}

type physiologicalData struct {
	HeartRate              float64 `json:"heart_rate"`
	HeartRateVariability   float64 `json:"heart_rate_variability"`
	SpO2                   float64 `json:"spo2"`
	Temperature            float64 `json:"temperature"`
	TemperatureSource      string  `json:"temperature_source"`             // "wrist" (браслет) | "core"
	TemperatureBaseline    float64 `json:"temperature_baseline,omitempty"` // скользящее среднее, °C
	BloodPressureSystolic  float64 `json:"blood_pressure_systolic"`
	BloodPressureDiastolic float64 `json:"blood_pressure_diastolic"`
	SleepHours             float64 `json:"sleep_hours"`
}

// temperatureThresholds возвращает пороги «лёгкой лихорадки» и «высокой».
// Для браслетов (кожа запястья) абсолютные core-пороги (37.5/38.0) не годятся:
// кожа на 2–3 °C холоднее ядра. Если есть персональный базлайн — считаем
// отклонение от него, иначе используем абсолютные wrist-пороги.
func (d physiologicalData) temperatureThresholds() (subfebrile, feverSign, high float64) {
	if strings.EqualFold(d.TemperatureSource, "core") {
		return 37.3, 37.5, 38.0
	}
	if d.TemperatureBaseline > 0 {
		return d.TemperatureBaseline + 0.4, d.TemperatureBaseline + 0.7, d.TemperatureBaseline + 1.2
	}
	return 35.8, 36.0, 36.5
}

// resolveTemperatureSource определяет источник температуры, если он не задан явно.
// Платформа измеряет только температуру кожи запястья, поэтому по умолчанию
// используется "wrist". Явно переданные "core"/"wrist" имеют приоритет.
func resolveTemperatureSource(data physiologicalData) string {
	source := strings.ToLower(strings.TrimSpace(data.TemperatureSource))
	if source == "core" || source == "wrist" {
		return source
	}
	return "wrist"
}

type userProfile struct {
	Gender           string   `json:"gender"`
	Age              int      `json:"age"`
	FitnessLevel     string   `json:"fitness_level"`
	Weight           *float64 `json:"weight,omitempty"`
	Height           *float64 `json:"height,omitempty"`
	HealthConditions []string `json:"health_conditions,omitempty"`
	Goals            []string `json:"goals,omitempty"`
}

type classifyRequest struct {
	PhysiologicalData physiologicalData `json:"physiological_data"`
	UserProfile       *userProfile      `json:"user_profile,omitempty"`
	UserID            string            `json:"user_id,omitempty"`
}

type classifyResponse struct {
	Status            string             `json:"status"`
	State             string             `json:"state"`
	Confidence        float64            `json:"confidence"`
	Recommendation    []string           `json:"recommendation"`
	FatigueLevel      *float64           `json:"fatigue_level,omitempty"`
	MotivationScore   *float64           `json:"motivation_score,omitempty"`
	RecoveryQuality   *float64           `json:"recovery_quality,omitempty"`
	PredictedClass    string             `json:"predicted_class,omitempty"`
	Probabilities     map[string]float64 `json:"probabilities,omitempty"`
	Description       string             `json:"description,omitempty"`
	HrRange           string             `json:"hr_range,omitempty"`
	PersonalizedNotes *string            `json:"personalized_notes,omitempty"`
	Model             string             `json:"model,omitempty"`
	MissingMetrics    []string           `json:"missing_metrics,omitempty"`
	DataQuality       string             `json:"data_quality"`
}

type healthResponse struct {
	Status       string `json:"status"`
	ModelLoaded  bool   `json:"model_loaded"`
	ScalerLoaded bool   `json:"scaler_loaded"`
	AsyncEnabled bool   `json:"async_enabled"`
}

// modelHasScaler сообщает, сохранена ли min-max нормализация.
func (s *classifierServer) modelHasScaler() bool {
	if s.treeModel != nil {
		return len(s.treeModel.featureMin) > 0
	}
	if s.onnxClassifier != nil {
		return len(s.onnxClassifier.featureMin) > 0
	}
	return false
}

func (s *classifierServer) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(headerContentType, contentTypeJSON)
	// Фактическое состояние: раньше здесь всегда стояло true, поэтому
	// scripts/ml-e2e.py не мог обнаружить отсутствие модели в образе.
	modelLoaded := s.activeModel() != nil
	scalerLoaded := modelLoaded && s.modelHasScaler()
	if err := json.NewEncoder(w).Encode(healthResponse{
		Status:       "healthy",
		ModelLoaded:  modelLoaded,
		ScalerLoaded: scalerLoaded,
		AsyncEnabled: false,
	}); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (s *classifierServer) classesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(trainingClasses); err != nil {
		s.log.Error("Failed to encode classes response", zap.Error(err))
	}
}

func (s *classifierServer) metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(headerContentType, "text/plain; version=0.0.4")
	if _, err := w.Write([]byte("# Classifier metrics\n")); err != nil {
		s.log.Warn("Failed to write metrics response", zap.Error(err))
	}
}

func (s *classifierServer) modelInfoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(headerContentType, contentTypeJSON)
	modelName := "rule-based-classifier"
	totalParams := 0
	featureKeys := []string{}
	scalerSaved := false
	if s.treeModel != nil {
		modelName = "histgradientboosting-trees"
		totalParams = len(s.treeModel.trees)
		featureKeys = s.treeModel.FeatureKeys()
		scalerSaved = len(s.treeModel.featureMin) > 0
	} else if s.onnxClassifier != nil {
		modelName = "onnx-linear-classifier"
		totalParams = len(s.onnxClassifier.Weights)
		featureKeys = s.onnxClassifier.FeatureKeys()
		scalerSaved = len(s.onnxClassifier.featureMin) > 0
	}
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"model_name":       modelName,
		"input_shape":      []int{1, len(featureKeys)},
		"output_shape":     []int{1, trainingClassCount},
		"total_params":     totalParams,
		"feature_keys":     featureKeys,
		"scaler_saved":     scalerSaved,
		"training_classes": trainingClasses,
		"loaded_at":        time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		s.log.Error("Failed to encode model info response", zap.Error(err))
	}
}

// autoDelta обновляет персональную дельту автоматически, без кнопки.
func (s *classifierServer) autoDelta(req classifyRequest, ruleClass, mlClass int, data physiologicalData) {
	if s.personalClassifier == nil || req.UserID == "" {
		return
	}
	features := map[string]float64{
		"heart_rate":         data.HeartRate,
		"hrv":                data.HeartRateVariability,
		"spo2":               data.SpO2,
		"temperature":        data.Temperature,
		"systolic_pressure":  data.BloodPressureSystolic,
		"diastolic_pressure": data.BloodPressureDiastolic,
		"sleep_hours":        data.SleepHours,
	}
	target := 0.0
	if ruleClass == mlClass {
		target = 1.0
	}
	if _, err := s.personalClassifier.UpdateDelta(req.UserID, mlClass, target, features, 0.005); err != nil {
		s.log.Warn("Авто-дельта не обновлена", zap.Error(err))
	}
}

// buildClassifyResponse собирает ответ /classify.
func buildClassifyResponse(
	predictedClass int,
	confidence float64,
	probs map[string]float64,
	modelUsed string,
	missing []string,
	quality string,
	personalized *string,
) classifyResponse {
	classInfo := trainingClasses[predictedClass]
	fatigueLevel, motivationScore, recoveryQuality := deriveScores(predictedClass)
	return classifyResponse{
		Status:            "success",
		State:             classInfo.Name,
		Confidence:        confidence,
		Recommendation:    classInfo.Recommendations,
		FatigueLevel:      &fatigueLevel,
		MotivationScore:   &motivationScore,
		RecoveryQuality:   &recoveryQuality,
		PredictedClass:    classInfo.Name,
		Probabilities:     probs,
		Description:       classInfo.Description,
		HrRange:           classInfo.HrRange,
		PersonalizedNotes: personalized,
		Model:             modelUsed,
		MissingMetrics:    missing,
		DataQuality:       quality,
	}
}

// applyPhysiologicalDefaults подставляет нейтральные значения для отсутствующих метрик.
func applyPhysiologicalDefaults(data physiologicalData) physiologicalData {
	data.HeartRateVariability = defaultIfZero(data.HeartRateVariability, 50.0)
	data.SpO2 = defaultIfZero(data.SpO2, 98.0)
	data.Temperature = defaultIfZero(data.Temperature, defaultTemperature(data.TemperatureSource))
	data.BloodPressureSystolic = defaultIfZero(data.BloodPressureSystolic, 120.0)
	data.BloodPressureDiastolic = defaultIfZero(data.BloodPressureDiastolic, 80.0)
	data.SleepHours = defaultIfZero(data.SleepHours, 7.0)
	return data
}

// defaultTemperature возвращает нейтральное значение температуры для источника:
// кожа запястья ~33.5 °C, ядро — 37.0 °C. Ранее для всех подставлялось 37.0,
// и при wrist-порогах (>36.5 — лихорадка) отсутствие измерения приводило к
// class=illness в 100% запросов.
func defaultTemperature(source string) float64 {
	if strings.EqualFold(source, "core") {
		return 37.0
	}
	return 33.5
}

// resolveAge возвращает возраст из профиля или 30 по умолчанию.
func resolveAge(profile *userProfile) int {
	if profile != nil && profile.Age > 0 {
		return profile.Age
	}
	return 30
}

// buildClassifierFeatures формирует карту признаков для ML-модели.
// Отсутствующие (нулевые) показатели НЕ подставляются: дерево HistGradientBoosting
// обучено на пропусках и использует missing_go_to_left. Если подставить 0,
// поведение разойдётся с обучением.
func (s *classifierServer) buildClassifierFeatures(data physiologicalData) map[string]float64 {
	features := make(map[string]float64, 7)
	if data.HeartRate > 0 {
		features["heart_rate"] = data.HeartRate
	}
	if data.HeartRateVariability > 0 {
		features["hrv"] = data.HeartRateVariability
	}
	if data.SpO2 > 0 {
		features["spo2"] = data.SpO2
	}
	if data.Temperature > 0 {
		features["temperature"] = data.Temperature
	}
	if data.BloodPressureSystolic > 0 {
		features["systolic_pressure"] = data.BloodPressureSystolic
	}
	if data.BloodPressureDiastolic > 0 {
		features["diastolic_pressure"] = data.BloodPressureDiastolic
	}
	if data.SleepHours > 0 {
		features["sleep_hours"] = data.SleepHours
	}
	return features
}

func (s *classifierServer) initPersonalClassifier(deltaSize int) {
	log := s.log
	if database := connectClassifierDB(); database != nil {
		s.personalClassifier = NewPersonalDeltaClassifier(s.activeModel(), pgrepo.NewDeltaStore(database))
		log.Info("Персональные дельты сохраняются в PostgreSQL", zap.Int("delta_size", deltaSize))
		return
	}
	deltaStore := NewInMemoryDeltaStore(deltaSize)
	s.personalClassifier = NewPersonalDeltaClassifier(s.activeModel(), deltaStore)
	log.Warn("POSTGRES не настроен: персональные дельты хранятся в RAM и теряются при рестарде",
		zap.Int("delta_size", deltaSize))
}

func (s *classifierServer) classifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.log.Error(errMethodNotSupported, zap.String("method", sanitize.LogString(r.Method)), zap.String("path", sanitize.LogString(r.URL.Path)))
		http.Error(w, errMethodNotSupported, http.StatusMethodNotAllowed)
		return
	}

	var req classifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.log.Warn("Некорректный запрос классификации", zap.Error(err))
		metrics.ErrorTotal.WithLabelValues("classifier", "invalid_json").Inc()
		http.Error(w, "Некорректный запрос", http.StatusBadRequest)
		return
	}

	if err := validateClassifyRequest(req); err != nil {
		s.log.Warn("Некорректные данные запроса", zap.Error(err))
		metrics.ErrorTotal.WithLabelValues("classifier", "validation_error").Inc()
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data := req.PhysiologicalData
	data.TemperatureSource = resolveTemperatureSource(data)
	missing := missingMetrics(req.PhysiologicalData)
	quality := dataQuality(missing)
	data = applyPhysiologicalDefaults(data)
	age := resolveAge(req.UserProfile)

	// Правила — первичный источник истины: они кодируют предметную семантику
	// (core temperature, SpO2, сон) и корректно работают во всём диапазоне.
	// ML-модель на реальных публичных датасетах откалибрована на кожную
	// температуру (~33 °C) и почти не имеет SpO2, поэтому применяется только
	// там, где правила не дают ответа (unknown).
	ruleClass, ruleConfidence, ruleProbs := classifyState(data, age)
	predictedClass, confidence, probs := ruleClass, ruleConfidence, ruleProbs
	modelUsed := modelRuleBased

	if predictedClass == unknownClass && s.activeModel() != nil {
		features := s.buildClassifierFeatures(req.PhysiologicalData)
		mlClass, mlConfidence, err := s.classifyWithDelta(features, req.UserID)
		if err == nil && mlConfidence >= mlSwitchThreshold {
			predictedClass = mlClass
			confidence = mlConfidence
			probs = buildZoneProbabilities(mlClass, mlConfidence)
			modelUsed = modelML
		}
	}
	if predictedClass < 0 || predictedClass >= len(trainingClasses) {
		predictedClass = unknownClass
	}
	confidence = applyQualityPenalty(confidence, quality)

	classInfo := trainingClasses[predictedClass]
	personalizedNotes := generatePersonalizedNotes(data, req.UserProfile, predictedClass)

	resp := buildClassifyResponse(
		predictedClass, confidence, probs, modelUsed, missing, quality, personalizedNotes,
	)

	metrics.ClassificationConfidence.WithLabelValues(modelUsed, classInfo.Name).Set(confidence)

	s.log.Info("Классификация завершена",
		zap.String("user_id", sanitize.LogString(req.UserID)),
		zap.String("predicted_class", sanitize.LogString(classInfo.Name)),
		zap.Float64("confidence", confidence),
		zap.String("state", sanitize.LogString(classInfo.Name)),
		zap.String("model", sanitize.LogString(modelUsed)),
	)

	// Авто-персонализация без участия пользователя: ML должен согласовываться с правилами.
	s.autoDelta(req, ruleClass, predictedClass, data)

	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		s.log.Error("Failed to encode classification response", zap.Error(err))
	}
}

func (s *classifierServer) updateDeltaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, errMethodNotSupported, http.StatusMethodNotAllowed)
		return
	}

	var req DeltaUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.log.Warn("Некорректный запрос обновления дельты", zap.Error(err))
		metrics.ErrorTotal.WithLabelValues("classifier", "invalid_json").Inc()
		http.Error(w, "Некорректный запрос", http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		http.Error(w, "user_id обязателен", http.StatusBadRequest)
		return
	}

	if s.personalClassifier == nil {
		http.Error(w, "Персональная классификация не доступна", http.StatusServiceUnavailable)
		return
	}

	delta, err := s.personalClassifier.UpdateDelta(
		req.UserID,
		req.ClassIndex,
		req.TargetValue,
		req.Features,
		req.LearningRate,
	)
	if err != nil {
		s.log.Warn("Ошибка обновления дельты", zap.Error(err), zap.String("user_id", sanitize.LogString(req.UserID)))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := DeltaUpdateResponse{
		Status:     "success",
		UserID:     req.UserID,
		ClassIndex: req.ClassIndex,
		DeltaNorm:  deltaNorm(delta),
		Applied:    true,
	}

	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		s.log.Error("Failed to encode delta update response", zap.Error(err))
	}
}

func (s *classifierServer) deltaInfoHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id параметр обязателен", http.StatusBadRequest)
		return
	}

	if s.personalClassifier == nil {
		http.Error(w, "Персональная классификация не доступна", http.StatusServiceUnavailable)
		return
	}

	norm := s.personalClassifier.DeltaNorm(userID)
	_, exists := s.personalClassifier.store.GetDelta(userID)

	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":    userID,
		"has_delta":  exists,
		"delta_norm": norm,
		"delta_size": s.personalClassifier.DeltaStoreSize(),
	}); err != nil {
		s.log.Error("Failed to encode response", zap.Error(err))
	}
}

func deltaNorm(delta []float64) float64 {
	var norm float64
	for _, v := range delta {
		norm += v * v
	}
	return math.Sqrt(norm)
}

func validateClassifyRequest(req classifyRequest) error {
	data := req.PhysiologicalData
	if err := validateNonZeroRange("heart_rate", data.HeartRate, 20, 250); err != nil {
		return err
	}
	if err := validateNonZeroRange("heart_rate_variability", data.HeartRateVariability, 0, 300); err != nil {
		return err
	}
	if err := validateNonZeroRange("spo2", data.SpO2, 70, 100); err != nil {
		return err
	}
	if err := validateNonZeroRange("temperature", data.Temperature, 30, 45); err != nil {
		return err
	}
	if err := validateNonZeroRange("blood_pressure_systolic", data.BloodPressureSystolic, 60, 250); err != nil {
		return err
	}
	if err := validateNonZeroRange("blood_pressure_diastolic", data.BloodPressureDiastolic, 40, 150); err != nil {
		return err
	}
	if err := validateNonZeroRange("sleep_hours", data.SleepHours, 0, 24); err != nil {
		return err
	}
	return nil
}

func validateNonZeroRange(name string, val, lowerBound, upperBound float64) error {
	if val == 0 {
		return nil
	}
	if val < lowerBound || val > upperBound {
		return errors.New(name + " out of valid range (" + strconv.FormatFloat(lowerBound, 'f', -1, 64) + "-" + strconv.FormatFloat(upperBound, 'f', -1, 64) + ")")
	}
	return nil
}

func deriveScores(predictedClass int) (fatigueLevel, motivationScore, recoveryQuality float64) {
	switch predictedClass {
	case 0:
		return 0.1, 0.8, 0.9
	case 1:
		return 0.3, 0.7, 0.7
	case 2:
		return 0.5, 0.6, 0.5
	case 3:
		return 0.7, 0.5, 0.3
	case 4:
		return 0.9, 0.2, 0.1
	case 5:
		return 1.0, 0.0, 0.0
	case 6:
		return 0.5, 0.5, 0.5
	default:
		return 0.5, 0.5, 0.5
	}
}

func defaultIfZero(val, def float64) float64 {
	if val == 0 {
		return def
	}
	return val
}

// missingMetrics возвращает показатели, которых не было в запросе.
// ЧСС обязательна (проверяется валидацией), поэтому в списке её нет.
func missingMetrics(d physiologicalData) []string {
	missing := make([]string, 0, 6)
	if d.HeartRateVariability <= 0 {
		missing = append(missing, "hrv")
	}
	if d.SpO2 <= 0 {
		missing = append(missing, "spo2")
	}
	if d.Temperature <= 0 {
		missing = append(missing, "temperature")
	}
	if d.SleepHours <= 0 {
		missing = append(missing, "sleep_hours")
	}
	if d.BloodPressureSystolic <= 0 {
		missing = append(missing, "systolic_pressure")
	}
	if d.BloodPressureDiastolic <= 0 {
		missing = append(missing, "diastolic_pressure")
	}
	return missing
}

// dataQuality оценивает полноту входных данных.
func dataQuality(missing []string) string {
	switch {
	case len(missing) == 0:
		return "high"
	case len(missing) <= 2:
		return "medium"
	default:
		return "low"
	}
}

// applyQualityPenalty снижает уверенность при неполных данных: подставленные
// дефолты не должны выглядеть как измерения.
func applyQualityPenalty(confidence float64, quality string) float64 {
	switch quality {
	case "low":
		confidence *= 0.8
	case "medium":
		confidence *= 0.9
	}
	return math.Round(confidence*10000) / 10000.0
}

func classifyState(data physiologicalData, age int) (int, float64, map[string]float64) {
	hrMax := computeMaxHR(age)
	hrPct := computeHRPercentage(data.HeartRate, hrMax)
	zone := computeZone(hrPct)
	overtrainingSigns := countOvertrainingSigns(data, hrPct)
	illnessSigns := countIllnessSigns(data)
	mildFever, feverSign, highFever := data.temperatureThresholds()
	hasMildFever := data.Temperature > mildFever && data.Temperature <= feverSign

	if illnessSigns >= 2 && data.Temperature > feverSign {
		return classifyByIllnessSigns(illnessSigns, hasMildFever, data)
	}
	if data.Temperature > highFever {
		return 5, 0.45, buildIllnessProbabilities(0.45)
	}
	if data.Temperature > mildFever {
		return 6, 0.50, buildLowSpO2Probabilities()
	}
	if hasMildFever || (data.SpO2 < 93.0 && data.SpO2 > 0) {
		return classifyByMildCondition(hasMildFever, data)
	}
	if overtrainingSigns >= 2 {
		return classifyByOvertraining(overtrainingSigns)
	}
	if data.SpO2 < 94.0 && data.SpO2 > 0 {
		return 6, 0.50, buildLowSpO2Probabilities()
	}
	return classifyByZone(zone, hrPct, data)
}

func computeMaxHR(age int) float64 {
	hrMax := 220.0 - float64(age)
	if hrMax <= 0 {
		return 200.0
	}
	return hrMax
}

func computeHRPercentage(hr, hrMax float64) float64 {
	return hr / hrMax
}

func computeZone(hrPct float64) int {
	switch {
	case hrPct < 0.65:
		return 0
	case hrPct < 0.80:
		return 1
	case hrPct < 0.90:
		return 2
	default:
		return 3
	}
}

func countOvertrainingSigns(data physiologicalData, hrPct float64) int {
	signs := 0
	if data.HeartRateVariability < 30 && data.HeartRateVariability > 0 {
		signs++
	}
	if hrPct < 0.6 && data.HeartRate > 0 {
		signs++
	}
	if data.SleepHours < 5.0 && data.SleepHours > 0 {
		signs++
	}
	return signs
}

func countIllnessSigns(data physiologicalData) int {
	signs := 0
	_, feverSign, _ := data.temperatureThresholds()
	if data.Temperature > feverSign {
		signs++
	}
	if data.SpO2 < 95.0 && data.SpO2 > 0 {
		signs++
	}
	if data.HeartRateVariability < 25 && data.HeartRateVariability > 0 {
		signs++
	}
	return signs
}

func classifyByIllnessSigns(illnessSigns int, hasMildFever bool, data physiologicalData) (int, float64, map[string]float64) {
	_, _, highFever := data.temperatureThresholds()
	if data.Temperature > highFever {
		return 5, 0.45, buildIllnessProbabilities(0.45)
	}
	if hasMildFever || (data.SpO2 < 93.0 && data.SpO2 > 0) {
		confidence := 0.45
		if hasMildFever {
			confidence = 0.45
		}
		if data.SpO2 < 93.0 && data.SpO2 > 0 {
			confidence += 0.10
		}
		confidence = math.Round(confidence*10000) / 10000.0
		return 6, confidence, buildLowSpO2Probabilities()
	}
	confidence := 0.55 + float64(illnessSigns-1)*0.15
	if confidence > 0.95 {
		confidence = 0.95
	}
	confidence = math.Round(confidence*10000) / 10000.0
	return 6, confidence, buildLowSpO2Probabilities()
}

func classifyByMildCondition(hasMildFever bool, data physiologicalData) (int, float64, map[string]float64) {
	confidence := 0.45
	if hasMildFever {
		confidence = 0.45
	}
	if data.SpO2 < 93.0 && data.SpO2 > 0 {
		confidence += 0.10
	}
	confidence = math.Round(confidence*10000) / 10000.0
	return 6, confidence, buildLowSpO2Probabilities()
}

func classifyByOvertraining(overtrainingSigns int) (int, float64, map[string]float64) {
	confidence := 0.55 + float64(overtrainingSigns-1)*0.10
	if confidence > 0.90 {
		confidence = 0.90
	}
	confidence = math.Round(confidence*10000) / 10000.0
	return 4, confidence, buildOvertrainingProbabilities(confidence)
}

func classifyByZone(zone int, hrPct float64, data physiologicalData) (int, float64, map[string]float64) {
	boundaries := []float64{0.0, 0.65, 0.80, 0.90, 1.0}
	center := (boundaries[zone] + boundaries[zone+1]) / 2.0
	halfWidth := (boundaries[zone+1] - boundaries[zone]) / 2.0
	dist := math.Abs(hrPct - center)
	rawConf := 1.0 - (dist / halfWidth)
	if rawConf < 0.35 {
		rawConf = 0.35
	}
	if data.SpO2 < 95.0 && data.SpO2 > 0 {
		rawConf *= 0.85
	}
	if data.HeartRateVariability < 30 && data.HeartRateVariability > 0 {
		rawConf *= 0.90
	}
	if rawConf < 0.35 {
		rawConf = 0.35
	}
	confidence := math.Round(rawConf*10000) / 10000.0
	probs := buildZoneProbabilities(zone, confidence)
	return zone, confidence, probs
}

func buildIllnessProbabilities(confidence float64) map[string]float64 {
	probs := map[string]float64{
		"recovery":            0.0,
		"endurance_basic":     0.0,
		"endurance_threshold": 0.0,
		"power_hiit":          0.0,
		"overtraining":        0.05,
		"illness":             confidence,
		"unknown":             1.0 - confidence - 0.05,
	}
	if probs["unknown"] < 0 {
		probs["unknown"] = 0
	}
	return probs
}

func buildOvertrainingProbabilities(confidence float64) map[string]float64 {
	probs := map[string]float64{
		"recovery":            0.05,
		"endurance_basic":     0.0,
		"endurance_threshold": 0.0,
		"power_hiit":          0.0,
		"overtraining":        confidence,
		"illness":             0.05,
		"unknown":             1.0 - confidence - 0.10,
	}
	if probs["unknown"] < 0 {
		probs["unknown"] = 0
	}
	return probs
}

func buildLowSpO2Probabilities() map[string]float64 {
	return map[string]float64{
		"recovery":            0.05,
		"endurance_basic":     0.0,
		"endurance_threshold": 0.0,
		"power_hiit":          0.05,
		"overtraining":        0.10,
		"illness":             0.10,
		"unknown":             0.70,
	}
}

func buildZoneProbabilities(zone int, confidence float64) map[string]float64 {
	classNames := []string{"recovery", "endurance_basic", "endurance_threshold", "power_hiit", "overtraining", "illness", "unknown"}
	remainder := (1.0 - confidence) / 6.0
	probs := make(map[string]float64)
	for i, name := range classNames {
		if i == zone {
			probs[name] = confidence
		} else {
			probs[name] = math.Round(remainder*10000) / 10000.0
		}
	}
	return probs
}

func generatePersonalizedNotes(_ physiologicalData, profile *userProfile, predictedClass int) *string {
	if profile == nil {
		return nil
	}

	var notes []string

	if profile.Age > 50 {
		notes = append(notes, "Рекомендуется снизить интенсивность и увеличить время разминки")
	}

	if profile.FitnessLevel == "beginner" {
		notes = append(notes, "Начните с базовых упражнений и постепенно увеличивайте нагрузку")
	}

	if len(profile.HealthConditions) > 0 {
		notes = append(notes, "Проконсультируйтесь с врачом при: "+joinStrings(profile.HealthConditions, ", "))
	}

	for _, goal := range profile.Goals {
		switch goal {
		case "похудение":
			notes = append(notes, "Учитывая цель похудения, делайте акцент на аэробные тренировки в аэробной зоне")
		case "силовые":
			if predictedClass != 3 {
				notes = append(notes, "При силовых целях рекомендуется включать тренировки в силовой зоне")
			}
		}
	}

	if len(notes) == 0 {
		return nil
	}

	result := joinStrings(notes, ". ") + "."
	return &result
}

func joinStrings(ss []string, sep string) string {
	if len(ss) == 0 {
		return ""
	}
	var builder strings.Builder
	builder.WriteString(ss[0])
	for i := 1; i < len(ss); i++ {
		builder.WriteString(sep)
		builder.WriteString(ss[i])
	}
	return builder.String()
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func classifierLoggingMiddleware(log *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(rw, r)
			duration := time.Since(start)
			statusStr := strconv.Itoa(rw.statusCode)

			metrics.RequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration.Seconds())
			metrics.RequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusStr).Inc()

			if rw.statusCode >= 400 {
				metrics.ErrorTotal.WithLabelValues("classifier", statusStr).Inc()
			}

			log.Info("HTTP_REQUEST",
				zap.String("method", sanitize.LogString(r.Method)),
				zap.String("path", sanitize.LogString(r.URL.Path)),
				zap.Int("status", rw.statusCode),
				zap.Int64("duration_ms", duration.Milliseconds()),
			)
		})
	}
}

func main() {
	log := logger.New("classifier")

	config.InitViper("classifier")

	// Сервисный режим: сформировать эталонный датасет для обучения линейной
	// аппроксимации (используется scripts/train_classifier_linear.py).
	if dumpPath := dumpDatasetFlag(os.Args[1:]); dumpPath != "" {
		if err := dumpDistilledDataset(dumpPath, 1500); err != nil {
			log.Error("Не удалось сформировать датасет", zap.Error(err))
			os.Exit(1)
		}
		return
	}

	s := &classifierServer{log: log}
	if tree, err := NewTreeModel(defaultTreeModelPath()); err == nil {
		s.treeModel = tree
		log.Info("Древовидная модель HistGradientBoosting загружена",
			zap.String("model", sanitize.LogString(defaultTreeModelPath())),
			zap.Int("trees", len(tree.trees)))
		s.initPersonalClassifier(tree.NumClasses() * tree.NumFeatures())
	} else if clf, err := NewONNXClassifier(DefaultONNXWeightsPath()); err == nil {
		s.onnxClassifier = clf
		log.Info("Линейный классификатор загружен", zap.String("weights", sanitize.LogString(DefaultONNXWeightsPath())))
		s.initPersonalClassifier(len(clf.Weights))
	} else {
		log.Warn("ML-модель не загружена, используется rule-based fallback", zap.Error(err))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.healthHandler)
	mux.HandleFunc("/classes", s.classesHandler)
	mux.HandleFunc("/classify", s.classifyHandler)
	mux.HandleFunc("/classify/delta", s.updateDeltaHandler)
	mux.HandleFunc("/classify/delta-info", s.deltaInfoHandler)
	mux.HandleFunc("/metrics", s.metricsHandler)
	mux.HandleFunc("/model-info", s.modelInfoHandler)

	handler := middleware.RecoveryMiddleware(log.Logger)(mux)
	handler = middleware.RequestID(handler)
	handler = corsMiddleware(handler)
	handler = classifierLoggingMiddleware(log.Logger)(handler)

	port := config.GetEnv("CLASSIFIER_PORT", "8001")
	metricsPort := config.GetEnv("CLASSIFIER_METRICS_PORT", "9091")

	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())

	cfg := server.DefaultConfig(port, metricsPort)
	server.Serve(log, cfg, metricsMux, mux, handler)
}
