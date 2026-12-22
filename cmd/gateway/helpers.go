package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/MAMUER/project/internal/middleware"
	"github.com/MAMUER/project/internal/num"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	msgLoginRequired                  = "Необходима авторизация"
	msgNotFound                      = "Не найдено"
	logFailedToEncodeResponse        = "Failed to encode response"
	errBadRequest                    = "Некорректный запрос"
	msgMethodNotAllowed              = "method not allowed"
	serviceTrainingUnavailable       = "Сервис тренировок временно недоступен"
	encodeResponseError              = "Ошибка формирования ответа"
	mlServiceUnavailable             = "ML-сервис временно недоступен"
	errDatabaseUnavailable           = "База данных недоступна"
	errDatabaseError                 = "Ошибка базы данных"
	msgServiceTemporarilyUnavailable = "Сервис временно недоступен"
	msgEmailNotRegistered            = "Email не зарегистрирован"
	msgInvalidResetCode              = "Неверный или истёкший код"
	msgInvalidResetCodeFormat        = "Код должен состоять из 6 цифр"
)

func ptrInt32(v int32) *int32       { return &v }
func ptrString(v string) *string    { return &v }
func ptrFloat64(v float64) *float64 { return &v }
func ptrFloat32(v float32) *float32 { return &v }
func safeIntToInt32(v int) int32    { return num.ClampInt32(v) }
func (g *gateway) writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set(headerContentType, contentTypeJSON)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		g.log.Error(logFailedToEncodeResponse, zap.Error(err))
	}
}

// requireUserID extracts the authenticated user ID from the request context.
// Protected handlers mask a missing identity as 404 so unauthenticated callers
// cannot probe which resources exist; AuthMiddleware still returns 401 at the
// authentication boundary so the client can refresh its session.
func writeErrorPage(w http.ResponseWriter, status int) {
	middleware.WriteErrorPage(w, status)
}

func requireUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userID == "" {
		writeErrorPage(w, http.StatusNotFound)
		return "", false
	}
	return userID, true
}
func parsePagination(r *http.Request) (page, pageSize int) {
	page = 1
	pageSize = 20
	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 {
			pageSize = v
		}
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
func isValidServiceURL(url string, allowedPrefixes ...string) bool {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return false
	}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(url, prefix) {
			return true
		}
	}
	return false
}
func grpcToHTTPStatus(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	st, ok := status.FromError(err)
	if !ok {
		return http.StatusInternalServerError, "Внутренняя ошибка сервера"
	}
	return mapGRPCToHTTP(st)
}

type grpcHTTPMapping struct {
	status    int
	msg       string
	translate bool
}

var grpcCodeToHTTP = map[codes.Code]grpcHTTPMapping{
	codes.OK:                 {http.StatusOK, "", false},
	codes.Canceled:           {http.StatusRequestTimeout, "Запрос отменён", false},
	codes.InvalidArgument:    {http.StatusBadRequest, "", true},
	codes.NotFound:           {http.StatusNotFound, msgNotFound, false},
	codes.AlreadyExists:      {http.StatusConflict, "", true},
	codes.PermissionDenied:   {http.StatusNotFound, msgNotFound, false},
	codes.Unauthenticated:    {http.StatusUnauthorized, "Неверные учётные данные", false},
	codes.ResourceExhausted:  {http.StatusTooManyRequests, "Превышен лимит запросов", false},
	codes.FailedPrecondition: {http.StatusBadRequest, "", true},
	codes.Aborted:            {http.StatusConflict, "Операция прервана", false},
	codes.OutOfRange:         {http.StatusBadRequest, "", true},
	codes.Unimplemented:      {http.StatusNotImplemented, "Функция не реализована", false},
	codes.Internal:           {http.StatusInternalServerError, "Внутренняя ошибка сервера", false},
	codes.Unavailable:        {http.StatusServiceUnavailable, "Сервис временно недоступен", false},
	codes.DataLoss:           {http.StatusInternalServerError, "Потеря данных", false},
	codes.DeadlineExceeded:   {http.StatusGatewayTimeout, "Превышено время ожидания", false},
	codes.Unknown:            {http.StatusInternalServerError, "", true},
}

func mapGRPCToHTTP(st *status.Status) (int, string) {
	msg := st.Message()
	if m, ok := grpcCodeToHTTP[st.Code()]; ok {
		if m.translate {
			return m.status, translateError(msg)
		}
		return m.status, m.msg
	}
	return http.StatusInternalServerError, translateError(msg)
}
func translateError(msg string) string {
	translations := map[string]string{ //nolint:gosec // G101: map of error-message translations, not credentials
		"email is required":                    "Укажите email",
		"password is required":                 "Укажите пароль",
		"full name is required":                "Укажите имя",
		"invalid role":                         "Недопустимая роль",
		"invalid email format":                 "Некорректный формат email",
		"password must be at least":            "Пароль должен содержать минимум 8 символов",
		"password must contain a letter":       "Пароль должен содержать буквы",
		"password must contain an uppercase":   "Пароль должен содержать заглавные буквы",
		"password must contain a lowercase":    "Пароль должен содержать строчные буквы",
		"password must contain a digit":        "Пароль должен содержать цифры",
		"password must contain a special":      "Пароль должен содержать спецсимволы",
		"password must not contain sequential": "Пароль не должен содержать последовательности символов (например, 1234 или abcd)",
		"password must not contain common":     "Пароль не должен содержать распространённые слова",
		"password must not contain dates":      "Пароль не должен содержать даты и годы рождения",
		"password must not contain repeated":   "Пароль не должен содержать повторяющиеся символы",
		"user_id is required":                  "Необходима авторизация",
		"age must be between":                  "Возраст должен быть от 0 до 150",
		"height_cm must be between":            "Рост должен быть от 50 до 300 см",
		"weight_kg must be between":            "Вес должен быть от 1 до 500 кг",
		"fitness_level must be":                "Выберите уровень подготовки",
		"user not found":                       "Пользователь не найден",
		"email already exists":                 "Этот email уже зарегистрирован",
		"invalid credentials":                  "Неверный email или пароль",
		"user already exists":                  "Этот email уже зарегистрирован",
		"value cannot be negative":             "Значение не может быть отрицательным",
		"metric_type is required":              "Укажите тип метрики",
		"invalid metric data":                  "Некорректные данные метрики",
		"heart_rate out of valid range":        "Пульс вне допустимого диапазона (30–220)",
		"spo2 out of valid range":              "SpO₂ вне допустимого диапазона (70–100)",
		"metric_type not found":                "Тип метрики не найден",
		"user already has an active plan":      "У вас уже есть активная программа тренировок",
		"user already has a connected device":  "У вас уже есть подключённое устройство",
	}
	for pattern, translated := range translations {
		if containsIgnoreCase(msg, pattern) {
			return translated
		}
	}
	return msg
}
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			len(s) > len(substr) &&
				containsSubstringIgnoreCase(s, substr))
}
func containsSubstringIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
