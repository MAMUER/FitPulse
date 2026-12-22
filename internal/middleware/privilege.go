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
			WriteErrorPage(w, http.StatusNotFound)
			return
			}
			if db == nil {
				log.Error("Privilege check unavailable: database not configured")
				WriteErrorPage(w, http.StatusServiceUnavailable)
				return
			}
			var actualRole string
			err := db.QueryRowContext(r.Context(),
				"SELECT role FROM users WHERE id = $1",
				userID,
			).Scan(&actualRole)
			if errors.Is(err, sql.ErrNoRows) {
				log.Warn("User not found during privilege check", zap.String("user_id", sanitize.LogString(userID)))
		WriteErrorPage(w, http.StatusNotFound)
			return
			}
			if err != nil {
				log.Error("Database error during privilege check", zap.Error(err))
				WriteErrorPage(w, http.StatusInternalServerError)
				return
			}
			if actualRole != requiredRole {
				log.Warn("Insufficient privileges",
					zap.String("user_id", sanitize.LogString(userID)),
					zap.String("required_role", sanitize.LogString(requiredRole)),
					zap.String("actual_role", sanitize.LogString(actualRole)),
				)
				log.Error("Access denied: insufficient privileges")
				WriteErrorPage(w, http.StatusNotFound)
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
