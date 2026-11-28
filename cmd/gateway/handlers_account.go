package main

import (
	"net/http"

	"github.com/MAMUER/project/internal/middleware"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"go.uber.org/zap"
)

func (g *gateway) deleteAccountHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userID == "" {
		g.writeJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": msgUnauthorized})
		return
	}
	if g.repo == nil {
		g.writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{"error": "db unavailable"})
		return
	}

	explicit := []pgrepo.Statement{
		{Query: "DELETE FROM friends WHERE user_id = $1", Args: []interface{}{userID}},
		{Query: "DELETE FROM friend_requests WHERE from_user_id = $1", Args: []interface{}{userID}},
		{Query: "DELETE FROM nutrition_meals WHERE user_id = $1", Args: []interface{}{userID}},
		{Query: "DELETE FROM calendar_events WHERE user_id = $1", Args: []interface{}{userID}},
		{Query: "DELETE FROM menstrual_cycles WHERE user_id = $1", Args: []interface{}{userID}},
		{Query: "DELETE FROM leaderboard WHERE user_id = $1", Args: []interface{}{userID}},
		{Query: "DELETE FROM reports WHERE reporter_id = $1", Args: []interface{}{userID}},
	}

	if err := g.repo.DeleteAccount(r.Context(), userID, explicit); err != nil {
		g.log.Error("delete account failed", zap.Error(err))
		g.writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "failed to delete account"})
		return
	}

	g.writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok", "message": "account deleted"})
}
