package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/MAMUER/project/internal/middleware"
	"go.uber.org/zap"
)

// friendsTableAvailable сообщает, сконфигурирована ли БД для друзей.
func (g *gateway) friendsTableAvailable() bool {
	return g.repo != nil
}

// msgInvalidRequest — user-facing message for malformed friend payloads.
const msgInvalidRequest = "неверный запрос"

// listFriendsFromDB возвращает друзей пользователя из таблицы friends.
func (g *gateway) listFriendsFromDB(
	ctx context.Context,
	userID string,
) ([]map[string]interface{}, error) {
	if g.repo == nil {
		return []map[string]interface{}{}, nil
	}
	rows, err := g.repo.ListFriends(ctx, userID)
	if err != nil {
		return nil, err
	}
	friends := make([]map[string]interface{}, 0, len(rows))
	for _, f := range rows {
		status, _ := f["status"].(string)
		online := status == "online" || status == "gym" || status == "pool"
		item := map[string]interface{}{
			"id":     f["id"],
			"name":   f["friend_name"],
			"status": status,
			"online": online,
			"added":  true,
		}
		if v, ok := f["friend_user_id"]; ok {
			item["friend_user_id"] = v
		}
		friends = append(friends, item)
	}
	return friends, nil
}

// @Summary      List friends
// @Description  Returns the user's friends list.
// @Tags         friends
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/friends [get]
func (g *gateway) getFriendsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		g.log.Error(errUnauthorized, zap.String("handler", "getFriends"))
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}

	if !g.friendsTableAvailable() {
		writeJSON(w, map[string]interface{}{"status": "ok", "friends": []interface{}{}})
		return
	}

	friends, err := g.listFriendsFromDB(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to list friends", zap.Error(err))
		http.Error(w, "failed to list friends", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "friends": friends})
}

// @Summary      Add friend
// @Description  Adds a friend to the user's list.
// @Tags         friends
// @Accept       json
// @Produce      json
// @Param        body  body      object  true  "Friend payload"
// @Success      200   {object}  map[string]interface{}
// @Router       /api/v1/friends [post]
func (g *gateway) addFriendHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if !g.friendsTableAvailable() {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}

	var req struct {
		FriendName   string `json:"friend_name"`
		FriendUserID string `json:"friend_user_id"`
		Status       string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(req.FriendName)
	if name == "" {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "offline"
	}

	var friendUserID sql.NullString
	if v := strings.TrimSpace(req.FriendUserID); v != "" {
		friendUserID = sql.NullString{String: v, Valid: true}
	}

	id, err := g.repo.CreateFriend(r.Context(), userID, name, friendUserID, status)
	if err != nil {
		g.log.Error("Failed to add friend", zap.Error(err))
		http.Error(w, "failed to add friend", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok", "id": id})
}

// @Summary      Remove friend
// @Description  Removes a friend by id.
// @Tags         friends
// @Produce      json
// @Param        id   path      int  true  "Friend id"
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/friends/{id} [delete]
func (g *gateway) removeFriendHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if !g.friendsTableAvailable() {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/v1/friends/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, msgInvalidRequest, http.StatusBadRequest)
		return
	}

	if err := g.repo.DeleteFriend(r.Context(), id, userID); err != nil {
		g.log.Error("Failed to remove friend", zap.Error(err))
		http.Error(w, "failed to remove friend", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok"})
}
