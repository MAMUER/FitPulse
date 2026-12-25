package middleware

import (
	"crypto/subtle"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MAMUER/project/internal/sanitize"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

type visitor struct {
	mu       sync.Mutex
	limiter  *rate.Limiter
	lastSeen time.Time
}
type userVisitor struct {
	mu       sync.Mutex
	limiter  *rate.Limiter
	lastSeen time.Time
}
type authVisitor struct {
	mu       sync.Mutex
	limiter  *rate.Limiter
	lastSeen time.Time
}
type rateLimiter struct {
	visitors sync.Map
}
type userRateLimiter struct {
	visitors sync.Map
}
type authRateLimiter struct {
	visitors sync.Map
}

var RateLimiterInstance = &rateLimiter{}
var UserRateLimiterInstance = &userRateLimiter{}
var AuthRateLimiterInstance = &authRateLimiter{}

func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			RateLimiterInstance.visitors.Range(func(key, value interface{}) bool {
				v := value.(*visitor)
				v.mu.Lock()
				expired := time.Since(v.lastSeen) > 10*time.Minute
				v.mu.Unlock()
				if expired {
					RateLimiterInstance.visitors.Delete(key)
				}
				return true
			})
			UserRateLimiterInstance.visitors.Range(func(key, value interface{}) bool {
				v := value.(*userVisitor)
				v.mu.Lock()
				expired := time.Since(v.lastSeen) > 10*time.Minute
				v.mu.Unlock()
				if expired {
					UserRateLimiterInstance.visitors.Delete(key)
				}
				return true
			})
			AuthRateLimiterInstance.visitors.Range(func(key, value interface{}) bool {
				v := value.(*authVisitor)
				v.mu.Lock()
				expired := time.Since(v.lastSeen) > 10*time.Minute
				v.mu.Unlock()
				if expired {
					AuthRateLimiterInstance.visitors.Delete(key)
				}
				return true
			})
		}
	}()
}
func resetRateLimiters() {
	RateLimiterInstance.visitors.Range(func(key, value interface{}) bool {
		RateLimiterInstance.visitors.Delete(key)
		return true
	})
	UserRateLimiterInstance.visitors.Range(func(key, value interface{}) bool {
		UserRateLimiterInstance.visitors.Delete(key)
		return true
	})
	AuthRateLimiterInstance.visitors.Range(func(key, value interface{}) bool {
		AuthRateLimiterInstance.visitors.Delete(key)
		return true
	})
}
func ResetRateLimiterForIP(ip string) {
	RateLimiterInstance.visitors.Delete(ip)
	suffix := "\x00" + ip
	AuthRateLimiterInstance.visitors.Range(func(key, value interface{}) bool {
		if keyString, ok := key.(string); ok && strings.HasSuffix(keyString, suffix) {
			AuthRateLimiterInstance.visitors.Delete(key)
		}
		return true
	})
}

func setRetryAfter(w http.ResponseWriter, limiter *rate.Limiter) {
	seconds := 60
	if limiter != nil {
		limit := float64(limiter.Limit())
		if limit > 0 {
			seconds = int(math.Ceil(1.0 / limit))
		}
	}
	if seconds < 1 {
		seconds = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
}
func ResetUserRateLimiterForID(userID string) {
	UserRateLimiterInstance.visitors.Delete(userID)
}

type CaptchaValidator interface {
	ValidateCaptcha(token, clientIP string) bool
}

func AuthRateLimit(log *zap.Logger, captcha ...CaptchaValidator) func(http.Handler) http.Handler {
	var validator CaptchaValidator
	if len(captcha) > 0 {
		validator = captcha[0]
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorizeAuthRequest(w, r, next, log, validator)
		})
	}
}
func authorizeAuthRequest(
	w http.ResponseWriter,
	r *http.Request,
	next http.Handler,
	log *zap.Logger,
	validator CaptchaValidator,
) {
	if r.URL.Path != "/api/v1/login" && r.URL.Path != "/api/v1/register" {
		next.ServeHTTP(w, r)
		return
	}
	if hasValidCaptchaBypass(r) {
		next.ServeHTTP(w, r)
		return
	}
	ip := getClientIP(r)
	visitor := authVisitorFor(ip, r.URL.Path)
	visitor.mu.Lock()
	visitor.lastSeen = time.Now()
	visitor.mu.Unlock()
	if visitor.limiter.Allow() {
		next.ServeHTTP(w, r)
		return
	}
	if captchaVerified(validator, r, ip) {
		next.ServeHTTP(w, r)
		return
	}
	log.Warn(
		"Auth rate limit exceeded",
		zap.String("path", sanitize.LogString(r.URL.Path)),
		zap.String("ip", sanitize.LogString(ip)),
	)
	w.Header().Set("X-Captcha-Required", "true")
	setRetryAfter(w, visitor.limiter)
	WriteErrorPage(w, http.StatusTooManyRequests)
}
func authVisitorFor(ip, path string) *authVisitor {
	key := path + "\x00" + ip
	visitor, ok := AuthRateLimiterInstance.visitors.Load(key)
	if !ok {
		created := &authVisitor{
			limiter:  rate.NewLimiter(5.0/60.0, 5),
			lastSeen: time.Now(),
		}
		actual, _ := AuthRateLimiterInstance.visitors.LoadOrStore(key, created)
		visitor = actual
	}
	return visitor.(*authVisitor)
}
func captchaVerified(validator CaptchaValidator, r *http.Request, ip string) bool {
	if validator == nil {
		return false
	}
	return validator.ValidateCaptcha(r.Header.Get("X-Captcha-Token"), ip)
}

func hasValidCaptchaBypass(r *http.Request) bool {
	secret := os.Getenv("CAPTCHA_BYPASS_SECRET")
	if secret == "" {
		return false
	}
	provided := r.Header.Get("X-Captcha-Bypass")
	if provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) == 1
}
func RateLimit(log *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health" || r.URL.Path == "/api/v1/auth/refresh" {
				next.ServeHTTP(w, r)
				return
			}
			ip := getClientIP(r)
			v, ok := RateLimiterInstance.visitors.Load(ip)
			if !ok {
				limiter := rate.NewLimiter(50, 200)
				RateLimiterInstance.visitors.Store(ip, &visitor{limiter: limiter, lastSeen: time.Now()})
				v, _ = RateLimiterInstance.visitors.Load(ip)
			}
			vis := v.(*visitor)
			vis.mu.Lock()
			vis.lastSeen = time.Now()
			vis.mu.Unlock()
			if !vis.limiter.Allow() {
				log.Warn("Rate limit exceeded", zap.String("path", sanitize.LogString(r.URL.Path)), zap.String("ip", sanitize.LogString(ip)))
				w.Header().Set("X-Captcha-Required", "true")
				setRetryAfter(w, vis.limiter)
				WriteErrorPage(w, http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func UserRateLimit(log *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := r.Context().Value(UserIDKey).(string)
			if !ok || userID == "" {
				next.ServeHTTP(w, r)
				return
			}
			if r.URL.Path == "/health" || r.URL.Path == "/api/v1/auth/refresh" {
				next.ServeHTTP(w, r)
				return
			}
			v, loaded := UserRateLimiterInstance.visitors.Load(userID)
			if !loaded {
				limiter := rate.NewLimiter(100, 200)
				stored := &userVisitor{limiter: limiter, lastSeen: time.Now()}
				UserRateLimiterInstance.visitors.Store(userID, stored)
				v = stored
			}
			vis := v.(*userVisitor)
			vis.mu.Lock()
			vis.lastSeen = time.Now()
			vis.mu.Unlock()
			if !vis.limiter.Allow() {
				log.Warn("User rate limit exceeded", zap.String("user_id", sanitize.LogString(userID)), zap.String("path", sanitize.LogString(r.URL.Path)))
				setRetryAfter(w, vis.limiter)
				WriteErrorPage(w, http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
