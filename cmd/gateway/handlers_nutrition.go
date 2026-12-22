package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type updateMealSlotRequest struct {
	SlotTime  string `json:"slot_time"`
	IsActive  *bool  `json:"is_active"`
	SortOrder *int   `json:"sort_order"`
}

type createMealSlotRequest struct {
	SlotName  string `json:"slot_name"`
	SlotTime  string `json:"slot_time"`
	IsActive  bool   `json:"is_active"`
	SortOrder int    `json:"sort_order"`
}

type addDishToSlotRequest struct {
	DishID       string `json:"dish_id"`
	PortionGrams int    `json:"portion_grams"`
	Date         string `json:"date"`
	EatenAt      string `json:"eaten_at"`
}

type setWaterIntakeRequest struct {
	Glasses int `json:"glasses"`
}

type waterResponse struct {
	Status  string `json:"status"`
	Glasses int    `json:"glasses"`
	Goal    int    `json:"goal"`
	Date    string `json:"date"`
}

func (g *gateway) getMealSlotsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	slots, err := g.repo.ListMealSlots(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to list meal slots", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	if slots == nil {
		slots = []*entity.MealSlot{}
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"slots":  slots,
	})
}

func (g *gateway) createMealSlotHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req createMealSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	if req.SlotName == "" {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	slot := &entity.MealSlot{
		ID:        uuid.New().String(),
		UserID:    userID,
		SlotName:  req.SlotName,
		IsActive:  req.IsActive,
		SortOrder: req.SortOrder,
	}
	if req.SlotTime != "" {
		t, err := time.Parse("15:04", req.SlotTime)
		if err != nil {
			writeErrorPage(w, http.StatusBadRequest)
			return
		}
		slot.SlotTime = &t
	}
	if err := g.repo.CreateMealSlot(r.Context(), slot); err != nil {
		g.log.Error("Failed to create meal slot", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	g.writeJSON(w, http.StatusCreated, map[string]interface{}{"status": "ok", "slot_id": slot.ID})
}

func (g *gateway) updateMealSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	if slotID == "" {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req updateMealSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	slot := &entity.MealSlot{ID: slotID, UserID: userID}
	if req.IsActive != nil {
		slot.IsActive = *req.IsActive
	}
	if req.SortOrder != nil {
		slot.SortOrder = *req.SortOrder
	}
	if req.SlotTime != "" {
		t, err := time.Parse("15:04", req.SlotTime)
		if err != nil {
			writeErrorPage(w, http.StatusBadRequest)
			return
		}
		slot.SlotTime = &t
	}
	if err := g.repo.UpdateMealSlot(r.Context(), slot); err != nil {
		g.log.Error("Failed to update meal slot", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

func (g *gateway) deleteMealSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	if slotID == "" {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	if err := g.repo.DeleteMealSlot(r.Context(), slotID); err != nil {
		if apperrors.IsConflict(err) {
			writeErrorPage(w, http.StatusConflict)
			return
		}
		g.log.Error("Failed to delete meal slot", zap.Error(err), zap.String("user_id", userID))
		writeErrorPage(w, http.StatusInternalServerError)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

func (g *gateway) addDishToSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	if slotID == "" {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req addDishToSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	if req.DishID == "" || req.Date == "" {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	if err := g.repo.AddDishToSlot(r.Context(), slotID, req.DishID, req.PortionGrams, req.Date, req.EatenAt); err != nil {
		g.log.Error("Failed to add dish to slot", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

func (g *gateway) removeDishFromSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	dishID := chi.URLParam(r, "dishId")
	if slotID == "" || dishID == "" {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	if err := g.repo.RemoveDishFromSlot(r.Context(), slotID, dishID); err != nil {
		g.log.Error("Failed to remove dish from slot", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

func (g *gateway) getWaterHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	glasses, err := g.repo.GetWaterIntake(r.Context(), userID, date)
	if err != nil {
		g.log.Error("Failed to get water intake", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	goal, err := g.repo.GetDailyWaterGoal(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to get daily water goal", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	g.writeJSON(w, http.StatusOK, waterResponse{
		Status:  "ok",
		Glasses: glasses,
		Goal:    goal,
		Date:    date,
	})
}

func (g *gateway) setWaterHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	var req setWaterIntakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	if err := g.repo.SetWaterIntake(r.Context(), userID, date, req.Glasses); err != nil {
		g.log.Error("Failed to set water intake", zap.Error(err), zap.String("user_id", userID))
		httpCode := apperrorsToHTTP(err)
		writeErrorPage(w, httpCode)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok", "glasses": req.Glasses, "date": date})
}

func (g *gateway) getMicronutrientsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	_ = userID
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":   "ok",
		"vitamins": []interface{}{},
		"minerals": []interface{}{},
	})
}

func apperrorsToHTTP(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return apperrors.HTTPStatus(err)
}
