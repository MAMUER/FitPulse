package middleware

type ContextKey string

const (
	CorrelationIDKey ContextKey = "correlation_id"
	UserIDKey        ContextKey = "user_id"
	RoleKey          ContextKey = "role"
	RequestIDKey     ContextKey = "request_id"
	AccessTokenKey   ContextKey = "access_token"
)
