package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MAMUER/project/internal/middleware"
	"github.com/MAMUER/project/internal/profanity"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

const (
	msgMealNotFound = "Блюдо не найдено"
	msgProfaneName  = "Название содержит недопустимые слова"
)

func requireUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, "Не найдено", http.StatusNotFound)
		return "", false
	}
	return userID, true
}

type mealRequest struct {
	Name     string `json:"name"`
	Calories int    `json:"calories"`
	Time     string `json:"time"`
	Grams    int    `json:"grams"`
	MealSlot string `json:"meal_slot"`
	Eaten    bool   `json:"eaten"`
	DishID   *int64 `json:"dish_id"`
}

func normalizeMealSlot(slot string) string {
	normalized := strings.ToLower(strings.TrimSpace(slot))
	switch normalized {
	case "breakfast", "lunch", "snack", "dinner", "any":
		return normalized
	default:
		return ""
	}
}

func decodeMealRequest(w http.ResponseWriter, r *http.Request) (mealRequest, bool) {
	var req mealRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, errBadRequest, http.StatusBadRequest)
		return req, false
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		req.Name = "Блюдо"
	}
	if profanity.Contains(req.Name) {
		http.Error(w, msgProfaneName, http.StatusBadRequest)
		return req, false
	}
	if req.Calories < 0 {
		req.Calories = 0
	}
	if req.Grams < 0 {
		req.Grams = 0
	}
	req.MealSlot = normalizeMealSlot(req.MealSlot)
	if req.DishID != nil && *req.DishID <= 0 {
		req.DishID = nil
	}
	if req.Time == "" {
		req.Time = time.Now().Format("15:04")
	}
	return req, true
}

func mealFromRequest(req mealRequest) meal {
	var dishID *int64
	if req.DishID != nil && *req.DishID > 0 {
		id := *req.DishID
		dishID = &id
	}
	return meal{
		Name:     req.Name,
		Calories: req.Calories,
		Time:     req.Time,
		Grams:    req.Grams,
		MealSlot: req.MealSlot,
		Eaten:    req.Eaten,
		DishID:   dishID,
	}
}

func mealInputFromRequest(req mealRequest) pgrepo.MealInput {
	input := pgrepo.MealInput{
		Name:     req.Name,
		Calories: req.Calories,
		Time:     req.Time,
		Grams:    req.Grams,
		MealSlot: req.MealSlot,
		Eaten:    req.Eaten,
	}
	if req.DishID != nil && *req.DishID > 0 {
		input.DishID = sql.NullInt64{Int64: *req.DishID, Valid: true}
	}
	return input
}

func mealFromRow(row pgrepo.MealRow) meal {
	out := meal{
		ID:        strconv.FormatInt(row.ID, 10),
		Name:      row.Name,
		Calories:  row.Calories,
		Time:      row.Time,
		Grams:     row.Grams,
		MealSlot:  row.MealSlot,
		Eaten:     row.Eaten,
		CreatedAt: row.CreatedAt,
	}
	if row.DishID.Valid {
		id := row.DishID.Int64
		out.DishID = &id
	}
	return out
}

type meal struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Calories  int       `json:"calories"`
	Time      string    `json:"time"`
	Grams     int       `json:"grams"`
	MealSlot  string    `json:"meal_slot"`
	Eaten     bool      `json:"eaten"`
	DishID    *int64    `json:"dish_id"`
	CreatedAt time.Time `json:"created_at"`
}
type calendarEvent struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Date        string    `json:"date"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
type video struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Minutes  int    `json:"minutes"`
	Kcal     int    `json:"kcal"`
	Type     string `json:"type"`
	VideoURL string `json:"video_url"`
}
type simpleStore struct {
	meals     map[string][]meal
	events    map[string][]calendarEvent
	mu        sync.RWMutex
	nextMeal  int
	nextEvent int
}

func newSimpleStore() *simpleStore {
	return &simpleStore{
		meals:  make(map[string][]meal),
		events: make(map[string][]calendarEvent),
	}
}
func (s *simpleStore) addMeal(userID, name string, calories int) meal {
	return s.addMealWithFields(userID, meal{Name: name, Calories: calories})
}
func (s *simpleStore) addMealWithFields(userID string, input meal) meal {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextMeal++
	input.ID = "meal-" + strconv.FormatInt(int64(s.nextMeal), 10)
	if input.Time == "" {
		input.Time = time.Now().Format("15:04")
	}
	input.CreatedAt = time.Now()
	s.meals[userID] = append(s.meals[userID], input)
	return input
}
func (s *simpleStore) getMeals(userID string) []meal {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]meal{}, s.meals[userID]...)
}
func (s *simpleStore) updateMeal(userID, mealID, name string, calories int, mealTime string) (meal, bool) {
	return s.updateMealFields(userID, mealID, meal{
		Name: name, Calories: calories, Time: mealTime,
	})
}
func (s *simpleStore) updateMealFields(userID, mealID string, input meal) (meal, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	meals := s.meals[userID]
	for i := range meals {
		if meals[i].ID == mealID {
			input.ID = meals[i].ID
			input.CreatedAt = meals[i].CreatedAt
			meals[i] = input
			s.meals[userID] = meals
			return meals[i], true
		}
	}
	return meal{}, false
}
func (s *simpleStore) deleteMeal(userID, mealID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	meals, ok := s.meals[userID]
	if !ok {
		return false
	}
	for i, m := range meals {
		if m.ID == mealID {
			s.meals[userID] = append(meals[:i], meals[i+1:]...)
			return true
		}
	}
	return false
}
func (s *simpleStore) addEvent(userID, title, date, eventType, description string) calendarEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextEvent++
	e := calendarEvent{
		ID:          "event-" + strconv.FormatInt(int64(s.nextEvent), 10),
		Title:       title,
		Date:        date,
		Type:        eventType,
		Description: description,
		CreatedAt:   time.Now(),
	}
	s.events[userID] = append(s.events[userID], e)
	return e
}
func (s *simpleStore) getEvents(userID string) []calendarEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]calendarEvent{}, s.events[userID]...)
}
func (s *simpleStore) updateEvent(userID, eventID, title, date, eventType, description string) *calendarEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	events, ok := s.events[userID]
	if !ok {
		return nil
	}
	for i, e := range events {
		if e.ID == eventID {
			e.Title = title
			e.Date = date
			e.Type = eventType
			e.Description = description
			s.events[userID][i] = e
			return &e
		}
	}
	return nil
}
func (s *simpleStore) deleteEvent(userID, eventID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	events, ok := s.events[userID]
	if !ok {
		return false
	}
	for i, e := range events {
		if e.ID == eventID {
			s.events[userID] = append(events[:i], events[i+1:]...)
			return true
		}
	}
	return false
}

var globalStore = newSimpleStore()

// @Summary      Список блюд питания
// @Description  Возвращает блюда пользователя из nutrition_meals.
// @Tags         nutrition
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/nutrition/meals [get]
func (g *gateway) listMealsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if g.repo != nil {
		rows, err := g.repo.ListMeals(r.Context(), userID)
		if err != nil {
			g.log.Error("Failed to list meals", zap.Error(err))
			http.Error(w, "failed to list meals", http.StatusInternalServerError)
			return
		}
		meals := make([]meal, 0, len(rows))
		for _, m := range rows {
			meals = append(meals, mealFromRow(m))
		}
		g.writeJSON(w, http.StatusOK, map[string]interface{}{
			"status": "success",
			"meals":  meals,
		})
		return
	}
	meals := globalStore.getMeals(userID)
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "success",
		"meals":  meals,
	})
}

// @Summary      Добавить блюдо
// @Description  Создаёт запись в nutrition_meals.
// @Tags         nutrition
// @Accept       json
// @Produce      json
// @Success      201  {object}  map[string]interface{}
// @Router       /api/v1/nutrition/meals [post]
func (g *gateway) createMealHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	req, ok := decodeMealRequest(w, r)
	if !ok {
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if g.repo != nil {
		m, err := g.repo.CreateMeal(r.Context(), userID, mealInputFromRequest(req))
		if err != nil {
			g.log.Error("Failed to create meal", zap.Error(err))
			http.Error(w, "failed to create meal", http.StatusInternalServerError)
			return
		}
		g.writeJSON(w, http.StatusCreated, map[string]interface{}{
			"status": "success",
			"meal":   mealFromRow(m),
		})
		return
	}
	created := globalStore.addMealWithFields(userID, mealFromRequest(req))
	g.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"status": "success",
		"meal":   created,
	})
}

// @Summary      Обновить блюдо
// @Description  Изменяет название, калорийность и время приёма.
// @Tags         nutrition
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID блюда"
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/nutrition/meals/{id} [put]
func (g *gateway) updateMealHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	mealID := chi.URLParam(r, "meal_id")
	id, err := strconv.ParseInt(mealID, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "неверный meal_id", http.StatusBadRequest)
		return
	}
	req, ok := decodeMealRequest(w, r)
	if !ok {
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if g.repo != nil {
		affected, err := g.repo.UpdateMeal(r.Context(), id, userID, mealInputFromRequest(req))
		if err != nil {
			g.log.Error("Failed to update meal", zap.Error(err))
			http.Error(w, "failed to update meal", http.StatusInternalServerError)
			return
		}
		if affected == 0 {
			http.Error(w, msgMealNotFound, http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]interface{}{"status": "ok"})
		return
	}
	updated, ok := globalStore.updateMealFields(userID, mealID, mealFromRequest(req))
	if !ok {
		http.Error(w, msgMealNotFound, http.StatusNotFound)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "meal": updated})
}

// @Summary      Удалить блюдо
// @Description  Удаляет запись из nutrition_meals.
// @Tags         nutrition
// @Produce      json
// @Param        id   path      int  true  "ID блюда"
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/nutrition/meals/{id} [delete]
func (g *gateway) deleteMealHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	mealID := chi.URLParam(r, "meal_id")
	if mealID == "" {
		http.Error(w, "meal_id обязателен", http.StatusBadRequest)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if g.repo != nil {
		id, err := strconv.ParseInt(mealID, 10, 64)
		if err != nil {
			http.Error(w, "неверный meal_id", http.StatusBadRequest)
			return
		}
		affected, err := g.repo.DeleteMeal(r.Context(), id, userID)
		if err != nil {
			g.log.Error("Failed to delete meal", zap.Error(err))
			http.Error(w, "failed to delete meal", http.StatusInternalServerError)
			return
		}
		if affected == 0 {
			http.Error(w, msgMealNotFound, http.StatusNotFound)
			return
		}
		g.writeJSON(w, http.StatusOK, map[string]interface{}{
			"status": "success",
		})
		return
	}
	if !globalStore.deleteMeal(userID, mealID) {
		http.Error(w, msgMealNotFound, http.StatusNotFound)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "success",
	})
}
func (g *gateway) listCalendarEventsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	events := globalStore.getEvents(userID)
	w.Header().Set(headerContentType, contentTypeJSON)
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "success",
		"events": events,
	})
}
func (g *gateway) createCalendarEventHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req struct {
		Title       string `json:"title"`
		Date        string `json:"date"`
		Type        string `json:"type"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, errBadRequest, http.StatusBadRequest)
		return
	}
	if req.Title == "" {
		req.Title = "Событие"
	}
	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	}
	event := globalStore.addEvent(userID, req.Title, req.Date, req.Type, req.Description)
	g.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"status": "success",
		"event":  event,
	})
}
func (g *gateway) updateCalendarEventHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	eventID := chi.URLParam(r, "event_id")
	if eventID == "" {
		http.Error(w, "event_id обязателен", http.StatusBadRequest)
		return
	}
	var req struct {
		Title       string `json:"title"`
		Date        string `json:"date"`
		Type        string `json:"type"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, errBadRequest, http.StatusBadRequest)
		return
	}
	event := globalStore.updateEvent(userID, eventID, req.Title, req.Date, req.Type, req.Description)
	if event == nil {
		http.Error(w, "Событие не найдено", http.StatusNotFound)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "success",
		"event":  event,
	})
}
func (g *gateway) deleteCalendarEventHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	eventID := chi.URLParam(r, "event_id")
	if eventID == "" {
		http.Error(w, "event_id обязателен", http.StatusBadRequest)
		return
	}
	if !globalStore.deleteEvent(userID, eventID) {
		http.Error(w, "Событие не найдено", http.StatusNotFound)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "success",
	})
}
func (g *gateway) listVideosHandler(w http.ResponseWriter, r *http.Request) {
	videos := []video{
		{ID: "v1", Title: "Кардио", Minutes: 20, Kcal: 180, Type: "cardio", VideoURL: "https://example.com/cardio.mp4"},
		{ID: "v2", Title: "Силовая", Minutes: 30, Kcal: 240, Type: "strength", VideoURL: "https://example.com/strength.mp4"},
		{ID: "v3", Title: "Йога", Minutes: 25, Kcal: 120, Type: "yoga", VideoURL: "https://example.com/yoga.mp4"},
		{ID: "v4", Title: "Растяжка", Minutes: 15, Kcal: 90, Type: "stretching", VideoURL: "https://example.com/stretching.mp4"},
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "success",
		"videos": videos,
	})
}
