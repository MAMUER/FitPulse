package middleware

import (
	"net/http"
	"strconv"
	"strings"
)

type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

func DefaultCORSConfig() CORSConfig {
	return CORSConfig{
		AllowedOrigins:   []string{},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization", "X-Correlation-ID", "X-Captcha-Token", "X-Captcha-Bypass"},
		AllowCredentials: true,
		MaxAge:           300,
	}
}
func CORS(cfg CORSConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if isOriginAllowed(cfg.AllowedOrigins, origin, cfg.AllowCredentials) {
				setCORSHeaders(w, cfg, origin)
			}
			if isPreflight(r.Method) {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isOriginAllowed(allowedOrigins []string, origin string, allowCredentials bool) bool {
	if origin == "" {
		return false
	}
	for _, allowedOrigin := range allowedOrigins {
		if allowedOrigin == "*" && !allowCredentials {
			return true
		}
		if allowedOrigin != "" && allowedOrigin == origin {
			return true
		}
	}
	return false
}
func setCORSHeaders(w http.ResponseWriter, cfg CORSConfig, origin string) {
	w.Header().Set("Access-Control-Allow-Origin", origin)
	if cfg.AllowCredentials {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	if len(cfg.AllowedMethods) > 0 {
		w.Header().Set("Access-Control-Allow-Methods", joinStrings(cfg.AllowedMethods))
	}
	if len(cfg.AllowedHeaders) > 0 {
		w.Header().Set("Access-Control-Allow-Headers", joinStrings(cfg.AllowedHeaders))
	}
	if cfg.MaxAge > 0 {
		w.Header().Set("Access-Control-Max-Age", strconv.Itoa(cfg.MaxAge))
	}
}
func isPreflight(method string) bool {
	return method == http.MethodOptions
}
func joinStrings(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return strings.Join(ss, ", ")
}
