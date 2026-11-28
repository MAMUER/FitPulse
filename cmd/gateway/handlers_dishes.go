package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/MAMUER/project/internal/middleware"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"go.uber.org/zap"
)

// maxDishesPerUser ограничивает число собственных блюд на аккаунт, чтобы
// пользователь случайно не «засрал» БД.
const maxDishesPerUser = 100

// listDishesFromDB returns global + user dishes, optionally filtered by slot
// and/or a case-insensitive name substring.
func (g *gateway) listDishesFromDB(
	ctx context.Context,
	userID, slot, query string,
) ([]map[string]interface{}, error) {
	if g.repo == nil {
		return []map[string]interface{}{}, nil
	}
	return g.repo.ListDishes(ctx, userID, slot, query)
}

// @Summary      List dishes
// @Description  Returns the dish catalog (global + user), optionally filtered.
// @Tags         dishes
// @Produce      json
// @Param        slot   query     string  false  "meal slot"
// @Param        q      query     string  false  "search query"
// @Success      200    {object}  map[string]interface{}
// @Router       /api/v1/dishes [get]
func (g *gateway) getDishesHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	if g.repo == nil {
		writeJSON(w, map[string]interface{}{"status": "ok", "dishes": []interface{}{}})
		return
	}
	slot := r.URL.Query().Get("slot")
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	dishes, err := g.listDishesFromDB(r.Context(), userID, slot, query)
	if err != nil {
		g.log.Error("Failed to list dishes", zap.Error(err))
		http.Error(w, "failed to list dishes", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "dishes": dishes})
}

// @Summary      Add custom dish
// @Description  Adds a user-owned dish to the catalog.
// @Tags         dishes
// @Accept       json
// @Produce      json
// @Param        body  body      object  true  "Dish payload"
// @Success      200   {object}  map[string]interface{}
// @Router       /api/v1/dishes [post]
func (g *gateway) addDishHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if g.repo == nil {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}

	var req struct {
		Name     string `json:"name"`
		MealSlot string `json:"meal_slot"`
		Kcal     int    `json:"kcal"`
		ProteinG int    `json:"protein_g"`
		FatG     int    `json:"fat_g"`
		CarbsG   int    `json:"carbs_g"`
		ImageURL string `json:"image_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}
	slot := strings.TrimSpace(req.MealSlot)
	if slot == "" {
		slot = "any"
	}
	// Ограничиваем размер data URL, чтобы не складывать в БД мегабайты base64.
	imageURL := strings.TrimSpace(req.ImageURL)
	if len(imageURL) > 400_000 {
		http.Error(w, "слишком большое фото", http.StatusRequestEntityTooLarge)
		return
	}

	// Не даём пользователю завалить БД случайными записями: максимум 100
	// собственных блюд на аккаунт.
	count, err := g.repo.CountDishes(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to count dishes", zap.Error(err))
		http.Error(w, "failed to add dish", http.StatusInternalServerError)
		return
	}
	if count >= maxDishesPerUser {
		http.Error(w, "достигнут лимит собственных блюд", http.StatusConflict)
		return
	}

	id, err := g.repo.CreateDish(r.Context(), userID, pgrepo.DishInput{
		Name:     name,
		Slot:     slot,
		ImageURL: imageURL,
		Kcal:     req.Kcal,
		Protein:  req.ProteinG,
		Fat:      req.FatG,
		Carbs:    req.CarbsG,
	})
	if err != nil {
		g.log.Error("Failed to add dish", zap.Error(err))
		http.Error(w, "failed to add dish", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "id": id})
}
