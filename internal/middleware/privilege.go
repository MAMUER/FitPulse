package middleware

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/MAMUER/project/internal/sanitize"
	"go.uber.org/zap"
)

type PrivilegeKey struct{}

func RequirePrivilege(db *sql.DB, requiredRole string, log *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := r.Context().Value(UserIDKey).(string)
			if !ok || userID == "" {
				log.Error("Unauthorized access in RequirePrivilege")
				http.Error(w, msgLoginRequired, http.StatusUnauthorized)
				return
			}
			if db == nil {
				log.Error("Privilege check unavailable: database not configured")
				http.Error(w, "Сервис временно недоступен", http.StatusServiceUnavailable)
				return
			}
			var actualRole string
			err := db.QueryRowContext(r.Context(),
				"SELECT role FROM users WHERE id = $1",
				userID,
			).Scan(&actualRole)
			if errors.Is(err, sql.ErrNoRows) {
				log.Warn("User not found during privilege check", zap.String("user_id", sanitize.LogString(userID)))
				http.Error(w, msgLoginRequired, http.StatusUnauthorized)
				return
			}
			if err != nil {
				log.Error("Database error during privilege check", zap.Error(err))
				http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
				return
			}
			if actualRole != requiredRole {
				log.Warn("Insufficient privileges",
					zap.String("user_id", sanitize.LogString(userID)),
					zap.String("required_role", sanitize.LogString(requiredRole)),
					zap.String("actual_role", sanitize.LogString(actualRole)),
				)
				log.Error("Access denied: insufficient privileges")
				http.Error(w, msgNotFound, http.StatusNotFound)
				return
			}
			ctx := context.WithValue(r.Context(), PrivilegeKey{}, actualRole)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
func GetConfirmedPrivilege(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(PrivilegeKey{}).(string)
	return role, ok
}
