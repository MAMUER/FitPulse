package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

const msgSlotIDRequired = "slot_id required"

type updateMealSlotRequest struct {
	SlotTime   string `json:"slot_time"`
	IsActive   *bool  `json:"is_active"`
	SortOrder  *int   `json:"sort_order"`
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
	Status    string `json:"status"`
	Glasses   int    `json:"glasses"`
	Goal      int    `json:"goal"`
	Date      string `json:"date"`
}

func (g *gateway) getMealSlotsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	slots, err := g.repo.ListMealSlots(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to list meal slots", zap.Error(err), zap.String("user_id", userID))
		httpCode, errMsg := apperrorsToHTTP(err)
		http.Error(w, errMsg, httpCode)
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

func (g *gateway) updateMealSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	if slotID == "" {
		http.Error(w, msgSlotIDRequired, http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req updateMealSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, errBadRequest, http.StatusBadRequest)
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
			http.Error(w, "invalid slot_time", http.StatusBadRequest)
			return
		}
		slot.SlotTime = &t
	}
	if err := g.repo.UpdateMealSlot(r.Context(), slot); err != nil {
		g.log.Error("Failed to update meal slot", zap.Error(err), zap.String("user_id", userID))
		httpCode, errMsg := apperrorsToHTTP(err)
		http.Error(w, errMsg, httpCode)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

func (g *gateway) deleteMealSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	if slotID == "" {
		http.Error(w, msgSlotIDRequired, http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	if err := g.repo.DeleteMealSlot(r.Context(), slotID); err != nil {
		if apperrors.IsConflict(err) {
			http.Error(w, apperrors.Message(err), http.StatusConflict)
			return
		}
		g.log.Error("Failed to delete meal slot", zap.Error(err), zap.String("user_id", userID))
		http.Error(w, errDatabaseError, http.StatusInternalServerError)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

func (g *gateway) addDishToSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	if slotID == "" {
		http.Error(w, msgSlotIDRequired, http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req addDishToSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, errBadRequest, http.StatusBadRequest)
		return
	}
	if req.DishID == "" || req.Date == "" {
		http.Error(w, "dish_id and date are required", http.StatusBadRequest)
		return
	}
	if err := g.repo.AddDishToSlot(r.Context(), slotID, req.DishID, req.PortionGrams, req.Date, req.EatenAt); err != nil {
		g.log.Error("Failed to add dish to slot", zap.Error(err), zap.String("user_id", userID))
		httpCode, errMsg := apperrorsToHTTP(err)
		http.Error(w, errMsg, httpCode)
		return
	}
	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

func (g *gateway) removeDishFromSlotHandler(w http.ResponseWriter, r *http.Request) {
	slotID := chi.URLParam(r, "slot_id")
	dishID := chi.URLParam(r, "dishId")
	if slotID == "" || dishID == "" {
		http.Error(w, "slot_id and dish_id required", http.StatusBadRequest)
		return
	}
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	if err := g.repo.RemoveDishFromSlot(r.Context(), slotID, dishID); err != nil {
		g.log.Error("Failed to remove dish from slot", zap.Error(err), zap.String("user_id", userID))
		httpCode, errMsg := apperrorsToHTTP(err)
		http.Error(w, errMsg, httpCode)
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
		httpCode, errMsg := apperrorsToHTTP(err)
		http.Error(w, errMsg, httpCode)
		return
	}
	goal, err := g.repo.GetDailyWaterGoal(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to get daily water goal", zap.Error(err), zap.String("user_id", userID))
		httpCode, errMsg := apperrorsToHTTP(err)
		http.Error(w, errMsg, httpCode)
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
		http.Error(w, errBadRequest, http.StatusBadRequest)
		return
	}
	if err := g.repo.SetWaterIntake(r.Context(), userID, date, req.Glasses); err != nil {
		g.log.Error("Failed to set water intake", zap.Error(err), zap.String("user_id", userID))
		httpCode, errMsg := apperrorsToHTTP(err)
		http.Error(w, errMsg, httpCode)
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

func apperrorsToHTTP(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	return apperrors.HTTPStatus(err), apperrors.Message(err)
}
