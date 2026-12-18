package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	userpb "github.com/MAMUER/project/api/gen/user"
	"github.com/MAMUER/project/internal/auth/password"
	"github.com/MAMUER/project/internal/middleware"
	"github.com/MAMUER/project/internal/validator"
	"go.uber.org/zap"
)

var hashPassword = password.HashArgon2id

func (g *gateway) changePasswordHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userID == "" {
		g.log.Error(errUnauthorized, zap.String("handler", "changePassword"))
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode change-password request", zap.Error(err))
		http.Error(w, errBadRequest, http.StatusBadRequest)
		return
	}
	if req.OldPassword == "" || req.NewPassword == "" {
		http.Error(w, "old_password and new_password are required", http.StatusBadRequest)
		return
	}
	if err := validator.ValidatePassword(req.NewPassword); err != nil {
		http.Error(w, translateError(err.Error()), http.StatusBadRequest)
		return
	}
	if g.repo == nil {
		http.Error(w, errDatabaseUnavailable, http.StatusServiceUnavailable)
		return
	}
	currentHash, err := g.repo.GetPasswordHash(r.Context(), userID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	if err != nil {
		g.log.Error("Failed to read password hash", zap.Error(err))
		http.Error(w, errDatabaseError, http.StatusInternalServerError)
		return
	}
	if !password.VerifyArgon2id(currentHash, req.OldPassword) {
		g.log.Warn("Change password rejected: wrong current password",
			zap.String("user_id", userID))
		http.Error(w, "invalid current password", http.StatusUnauthorized)
		return
	}
	newHash, err := hashPassword(req.NewPassword)
	if err != nil {
		g.log.Error("Failed to hash new password", zap.Error(err))
		http.Error(w, errDatabaseError, http.StatusInternalServerError)
		return
	}
	if err := g.repo.UpdatePasswordHash(r.Context(), userID, newHash); err != nil {
		g.log.Error("Failed to update password", zap.Error(err))
		http.Error(w, errDatabaseError, http.StatusInternalServerError)
		return
	}
	if err := g.repo.DeleteRefreshTokens(r.Context(), userID); err != nil {
		g.log.Warn("Failed to revoke refresh tokens after password change", zap.Error(err))
	}
	writeJSON(w, map[string]interface{}{"status": "ok"})
}
func (g *gateway) changeEmailHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userID == "" {
		g.log.Error(errUnauthorized, zap.String("handler", "changeEmail"))
		http.Error(w, msgUnauthorized, http.StatusUnauthorized)
		return
	}
	var req struct {
		NewEmail string `json:"new_email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode change-email request", zap.Error(err))
		http.Error(w, errBadRequest, http.StatusBadRequest)
		return
	}
	if req.NewEmail == "" || req.Password == "" {
		http.Error(w, "new_email and password are required", http.StatusBadRequest)
		return
	}
	resp, err := g.userClient.ChangeEmail(r.Context(), &userpb.ChangeEmailRequest{
		UserId:   userID,
		NewEmail: req.NewEmail,
		Password: req.Password,
	})
	if err != nil {
		g.log.Error("Change email failed", zap.Error(err))
		httpCode, errMsg := grpcToHTTPStatus(err)
		http.Error(w, errMsg, httpCode)
		return
	}
	writeJSON(w, map[string]interface{}{
		"status":  "ok",
		"message": resp.GetMessage(),
	})
	if g.repo != nil {
		if err := g.repo.DeleteRefreshTokens(r.Context(), userID); err != nil {
			g.log.Warn("Failed to revoke refresh tokens after email change", zap.Error(err))
		}
	}
}
