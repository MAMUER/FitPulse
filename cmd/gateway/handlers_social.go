package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/MAMUER/project/internal/middleware"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

const (
	// msgDBUnavailable — user-facing message when the database is not configured.
	msgDBUnavailable = "database unavailable"
	// msgDefaultName — fallback display name for a user without a set name.
	msgDefaultName = "Участник"
)

// ---------------------------------------------------------------------------
// Leaderboard
// ---------------------------------------------------------------------------

// @Summary      Leaderboard
// @Description  Returns the top users by points.
// @Tags         leaderboard
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/leaderboard [get]
func (g *gateway) getLeaderboardHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	if g.repo == nil {
		writeJSON(w, map[string]interface{}{"status": "ok", "leaderboard": []interface{}{}})
		return
	}
	rows, err := g.repo.ListLeaderboard(r.Context())
	if err != nil {
		g.log.Error("Failed to load leaderboard", zap.Error(err))
		http.Error(w, "failed to load leaderboard", http.StatusInternalServerError)
		return
	}
	entries := make([]map[string]interface{}, 0, len(rows))
	for _, e := range rows {
		id, _ := e["user_id"].(string)
		item := map[string]interface{}{
			"user_id":      id,
			"display_name": e["display_name"],
			"points":       e["points"],
			"xp":           e["xp"],
			"workouts":     e["workouts"],
			"me":           id == userID,
		}
		entries = append(entries, item)
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "leaderboard": entries})
}

// @Summary      Sync my leaderboard stats
// @Description  Upserts the caller's display name and score.
// @Tags         leaderboard
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/leaderboard/me [put]
func (g *gateway) syncLeaderboardHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if g.repo == nil {
		http.Error(w, msgDBUnavailable, http.StatusServiceUnavailable)
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
		Points      int    `json:"points"`
		XP          int    `json:"xp"`
		Workouts    int    `json:"workouts"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(req.DisplayName)
	if name == "" {
		name = msgDefaultName
	}
	if req.Points < 0 {
		req.Points = 0
	}
	if req.XP < 0 {
		req.XP = 0
	}
	if req.Workouts < 0 {
		req.Workouts = 0
	}

	err := g.repo.UpsertLeaderboard(r.Context(), userID, name, req.Points, req.XP, req.Workouts)
	if err != nil {
		g.log.Error("Failed to sync leaderboard", zap.Error(err))
		http.Error(w, "failed to sync leaderboard", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok"})
}

// @Summary      Search users by display name
// @Tags         users
// @Produce      json
// @Param        q   query     string  true  "Name substring"
// @Success      200 {object}  map[string]interface{}
// @Router       /api/v1/users/search [get]
func (g *gateway) searchUsersHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	if g.repo == nil {
		writeJSON(w, map[string]interface{}{"status": "ok", "users": []interface{}{}})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 {
		writeJSON(w, map[string]interface{}{"status": "ok", "users": []interface{}{}})
		return
	}

	users, err := g.repo.SearchUsers(r.Context(), q, userID)
	if err != nil {
		g.log.Error("Failed to search users", zap.Error(err))
		http.Error(w, "failed to search users", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "users": users})
}

// ---------------------------------------------------------------------------
// Friend requests
// ---------------------------------------------------------------------------

// @Summary      Send a friend request
// @Tags         friends
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/friends/request [post]
func (g *gateway) sendFriendRequestHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if g.repo == nil {
		http.Error(w, msgDBUnavailable, http.StatusServiceUnavailable)
		return
	}

	var req struct {
		ToUserID string `json:"to_user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}
	to := strings.TrimSpace(req.ToUserID)
	if to == "" || to == userID {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}

	err := g.repo.CreateFriendRequest(r.Context(), userID, to)
	if err != nil {
		g.log.Error("Failed to send friend request", zap.Error(err))
		http.Error(w, "failed to send friend request", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok"})
}

// @Summary      List incoming friend requests
// @Tags         friends
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/friends/requests [get]
func (g *gateway) listFriendRequestsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if g.repo == nil {
		writeJSON(w, map[string]interface{}{"status": "ok", "requests": []interface{}{}})
		return
	}

	requests, err := g.repo.ListFriendRequests(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to list friend requests", zap.Error(err))
		http.Error(w, "failed to list friend requests", http.StatusInternalServerError)
		return
	}
	for _, req := range requests {
		if name, _ := req["display_name"].(string); name == "" {
			req["display_name"] = msgDefaultName
		}
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "requests": requests})
}

// @Summary      Accept or decline a friend request
// @Tags         friends
// @Produce      json
// @Param        id      path  int     true  "Request id"
// @Param        action  path  string  true  "accept | decline"
// @Success      200     {object}  map[string]interface{}
// @Router       /api/v1/friends/requests/{id}/{action} [post]
func (g *gateway) respondFriendRequestHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if g.repo == nil {
		http.Error(w, msgDBUnavailable, http.StatusServiceUnavailable)
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}
	action := chi.URLParam(r, "action")
	if action != "accept" && action != "decline" {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}

	fromID, currentStatus, err := g.repo.GetFriendRequest(r.Context(), id, userID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "заявка не найдена", http.StatusNotFound)
		return
	}
	if err != nil {
		g.log.Error("Failed to load friend request", zap.Error(err))
		http.Error(w, "failed to load friend request", http.StatusInternalServerError)
		return
	}
	if currentStatus != "pending" {
		writeJSON(w, map[string]interface{}{"status": "ok"})
		return
	}

	newStatus := "declined"
	if action == "accept" {
		newStatus = "accepted"
	}
	if err := g.repo.UpdateFriendRequestStatus(r.Context(), id, newStatus); err != nil {
		g.log.Error("Failed to update friend request", zap.Error(err))
		http.Error(w, "failed to update friend request", http.StatusInternalServerError)
		return
	}

	if action == "accept" {
		g.linkFriends(fromID, userID)
		g.linkFriends(userID, fromID)
	}
	writeJSON(w, map[string]interface{}{"status": "ok"})
}

// linkFriends adds friendID to userID's friends list if not already present.
func (g *gateway) linkFriends(userID, friendID string) {
	if userID == "" || friendID == "" || userID == friendID {
		return
	}
	name := strings.TrimSpace(g.repo.GetDisplayName(context.Background(), friendID))
	if name == "" {
		name = msgDefaultName
	}
	if g.repo.FriendExists(context.Background(), userID, friendID) {
		return
	}
	if err := g.repo.AddFriend(context.Background(), userID, name, friendID); err != nil {
		g.log.Error("Failed to link friends", zap.Error(err))
	}
}
