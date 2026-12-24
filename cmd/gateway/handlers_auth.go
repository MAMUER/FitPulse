package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image/png"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	userpb "github.com/MAMUER/project/api/gen/user"
	"github.com/MAMUER/project/internal/auth/password"
	"github.com/MAMUER/project/internal/config"
	"github.com/MAMUER/project/internal/middleware"
	"github.com/MAMUER/project/internal/profanity"
	"github.com/MAMUER/project/internal/sanitize"
	"github.com/MAMUER/project/internal/validator"
	"github.com/google/uuid"
	"github.com/pquerna/otp"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/time/rate"
)

const (
	totpRateLimitAttempts       = 5
	errUnauthorized             = "Unauthorized access"
	errYandexOAuthNotConfigured = "Yandex OAuth not configured"
	errCriticalSessionRequired  = "Critical session required"
	errTOTPRateLimitExceeded    = "TOTP rate limit exceeded"
	yandexOAuthStateCookie      = "yandex_oauth_state"
	yandexCaptchaCookieName     = "yandex_captcha_token"
	yandexCaptchaCookieMaxAge   = 600
	headerContentType           = "Content-Type"
	headerCorrelationID         = "X-Correlation-ID"
	contentTypeJSON             = "application/json"
	accessTokenCookieName       = "fitpulse-access-token"
	refreshTokenCookieName      = "fitpulse-refresh-token"
	refreshTokenPrefix          = "refresh:"
	refreshFingerprintPrefix    = "refresh:fp:"
	refreshIssuedPrefix         = "refresh:issued:"
	refreshRevokedPrefix        = "refresh:revoked:"
	refreshGracePrefix          = "refresh:grace:"
	refreshGraceTTL             = 30 * time.Second
	twoFATempPrefix             = "2fa_temp:"
	resetCodePrefix             = "reset:"
)

type refreshGraceEntry struct {
	UserID  string `json:"user_id"`
	Refresh string `json:"refresh"`
}

type totpRateLimiter struct {
	limiter   *rate.Limiter
	expiresAt time.Time
}

var generateOAuthState = func() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate oauth state: %w", err)
	}
	return hex.EncodeToString(b), nil
}

var generateResetCode = func() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate reset code: %w", err)
	}
	n := binary.BigEndian.Uint64(b) % 1000000
	return fmt.Sprintf("%06d", n), nil
}

func hashResetCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func debugEndpointsEnabled() bool {
	env := config.GetEnv("APP_ENV", "production")
	return env != "" && env != "production"
}

func (g *gateway) userTOTPEnabled(ctx context.Context, userID string) bool {
	if userID == "" {
		return false
	}
	resp, err := g.userClient.GetUserClaims(ctx, &userpb.GetUserClaimsRequest{UserId: userID})
	if err != nil {
		g.log.Warn("Could not check TOTP status", zap.Error(err), zap.String("user_id", sanitize.LogString(userID)))
		return false
	}
	return resp.GetTotpEnabled()
}
func (g *gateway) issueJWT(ctx context.Context, userID string) (string, error) {
	if userID == "" {
		return "", errors.New("user_id is empty")
	}
	resp, err := g.userClient.GetUserClaims(ctx, &userpb.GetUserClaimsRequest{UserId: userID})
	if err != nil {
		return "", fmt.Errorf("query user for JWT: %w", err)
	}
	token, err := g.tokenProvider.GenerateAccessToken(userID, resp.GetEmail(), resp.GetRole(), 15*time.Minute)
	if err != nil {
		return "", fmt.Errorf("issue jwt: %w", err)
	}
	return token, nil
}
func (g *gateway) issueRefreshToken(ctx context.Context, userID string) (string, error) {
	if g.valkeyDB == nil {
		return "", errors.New("valkey unavailable")
	}
	token := g.tokenProvider.GenerateRefreshToken()
	fingerprint := g.tokenProvider.ComputeTokenFingerprint(token)
	key := refreshTokenPrefix + token
	fpKey := refreshFingerprintPrefix + fingerprint
	issuedKey := refreshIssuedPrefix + userID
	pipe := g.valkeyDB.Pipeline()
	pipe.Set(ctx, key, userID, 7*24*time.Hour)
	pipe.Set(ctx, fpKey, userID, 7*24*time.Hour)
	pipe.SAdd(ctx, issuedKey, token)
	pipe.Expire(ctx, issuedKey, 7*24*time.Hour)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return "", fmt.Errorf("issue refresh token: %w", err)
	}
	return token, nil
}
func (g *gateway) rotateRefreshToken(ctx context.Context, oldToken string) (string, string, error) {
	userID, err := g.valkeyDB.Get(ctx, refreshTokenPrefix+oldToken).Result()
	if err != nil {
		if access, refresh, ok := g.replayRefreshGrace(ctx, oldToken); ok {
			return access, refresh, nil
		}
		fingerprint := g.tokenProvider.ComputeTokenFingerprint(oldToken)
		fpUserID, fpErr := g.valkeyDB.Get(ctx, refreshFingerprintPrefix+fingerprint).Result()
		if fpErr == nil && fpUserID != "" {
			revokedKey := refreshRevokedPrefix + fpUserID
			isRevoked, memberErr := g.valkeyDB.SIsMember(ctx, revokedKey, fingerprint).Result()
			if memberErr == nil && isRevoked {
				g.invalidateAllUserSessions(ctx, fpUserID)
				_ = g.valkeyDB.Del(ctx, refreshGracePrefix+oldToken).Err()
				g.log.Warn("Refresh token reuse detected, all sessions invalidated",
					zap.String("user_id", sanitize.LogString(fpUserID)))
				return "", "", errors.New("refresh token reuse detected")
			}
		}
		return "", "", errors.New("invalid refresh token")
	}
	newAccess, err := g.issueJWT(ctx, userID)
	if err != nil {
		return "", "", err
	}
	newRefresh, err := g.issueRefreshToken(ctx, userID)
	if err != nil {
		return "", "", err
	}
	oldFingerprint := g.tokenProvider.ComputeTokenFingerprint(oldToken)
	revokedKey := refreshRevokedPrefix + userID
	issuedKey := refreshIssuedPrefix + userID
	gracePayload, marshalErr := json.Marshal(refreshGraceEntry{UserID: userID, Refresh: newRefresh})
	if marshalErr != nil {
		return "", "", fmt.Errorf("encode refresh grace state: %w", marshalErr)
	}
	pipe := g.valkeyDB.TxPipeline()
	pipe.Del(ctx, refreshTokenPrefix+oldToken)
	pipe.SAdd(ctx, revokedKey, oldFingerprint)
	pipe.Expire(ctx, revokedKey, 7*24*time.Hour)
	pipe.SRem(ctx, issuedKey, oldToken)
	pipe.Set(ctx, refreshGracePrefix+oldToken, gracePayload, refreshGraceTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		g.log.Warn("Failed to persist refresh token rotation state", zap.Error(err))
	}
	return newAccess, newRefresh, nil
}

func (g *gateway) replayRefreshGrace(ctx context.Context, oldToken string) (string, string, bool) {
	raw, err := g.valkeyDB.Get(ctx, refreshGracePrefix+oldToken).Result()
	if err != nil || raw == "" {
		return "", "", false
	}
	var grace refreshGraceEntry
	if err := json.Unmarshal([]byte(raw), &grace); err != nil {
		return "", "", false
	}
	if grace.UserID == "" || grace.Refresh == "" {
		return "", "", false
	}
	access, err := g.issueJWT(ctx, grace.UserID)
	if err != nil {
		g.log.Warn("Failed to replay refresh grace token", zap.Error(err))
		return "", "", false
	}
	return access, grace.Refresh, true
}
func (g *gateway) invalidateAllUserSessions(ctx context.Context, userID string) {
	if g.sessionStore != nil {
		if err := g.sessionStore.InvalidateUserSession(ctx, userID); err != nil {
			g.log.Warn("Failed to invalidate user session", zap.Error(err))
		}
	}
	keys := []string{
		refreshIssuedPrefix + userID,
		refreshRevokedPrefix + userID,
	}
	pattern := "refresh:*" + userID + "*"
	var cursor uint64
	for {
		keysFound, nextCursor, err := g.valkeyDB.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			break
		}
		keys = append(keys, keysFound...)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	if len(keys) > 0 {
		if err := g.valkeyDB.Del(ctx, keys...).Err(); err != nil {
			g.log.Warn("Failed to delete user session keys", zap.Error(err))
		}
	}
}
func (g *gateway) enforceTOTPRateLimit(ctx context.Context, key string) error {
	valkeyKey := "2fa_rate:" + key
	if g.valkeyDB != nil {
		count, err := g.valkeyDB.Incr(ctx, valkeyKey).Result()
		if err == nil {
			if count == 1 {
				if err := g.valkeyDB.Expire(ctx, valkeyKey, time.Minute).Err(); err != nil {
					g.log.Warn("Failed to set 2FA rate limit expiry", zap.Error(err))
				}
			}
			if count > totpRateLimitAttempts {
				return errors.New("too many 2FA attempts")
			}
			return nil
		}
		g.log.Warn("Valkey 2FA rate limit unavailable", zap.Error(err))
	}
	if countOverLimit(g, key) {
		return errors.New("too many 2FA attempts")
	}
	return nil
}
func countOverLimit(g *gateway, key string) bool {
	v, loaded := g.totpRateLimiters.LoadOrStore(key, &totpRateLimiter{
		limiter:   rate.NewLimiter(totpRateLimitAttempts, totpRateLimitAttempts),
		expiresAt: time.Now().Add(time.Minute),
	})
	limiter, ok := v.(*totpRateLimiter)
	if !ok {
		return false
	}
	if !loaded || time.Now().After(limiter.expiresAt) {
		limiter = &totpRateLimiter{
			limiter:   rate.NewLimiter(totpRateLimitAttempts, totpRateLimitAttempts),
			expiresAt: time.Now().Add(time.Minute),
		}
		g.totpRateLimiters.Store(key, limiter)
	}
	return !limiter.limiter.Allow()
}
func (g *gateway) requireCriticalSession(r *http.Request, userID string) error {
	if g.sessionStore == nil {
		return nil
	}
	token := r.Header.Get("X-Critical-Session-Token")
	if token == "" {
		g.log.Warn("Critical action without critical session token",
			zap.String("user_id", sanitize.LogString(userID)),
			zap.String("path", sanitize.LogString(r.URL.Path)),
		)
		return nil
	}
	if err := g.sessionStore.ValidateCriticalSession(r.Context(), token, userID); err != nil {
		g.log.Warn("Invalid critical session token",
			zap.Error(err),
			zap.String("user_id", sanitize.LogString(userID)),
			zap.String("path", sanitize.LogString(r.URL.Path)),
		)
		return fmt.Errorf("invalid critical session: %w", err)
	}
	return nil
}
func (g *gateway) requireTOTPAuth(w http.ResponseWriter, r *http.Request, handlerName, rateLimitPrefix string) (string, bool) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userID == "" {
		g.log.Error(errUnauthorized, zap.String("handler", handlerName))
		middleware.WriteErrorPage(w, http.StatusNotFound)
		return "", false
	}
	if err := g.requireCriticalSession(r, userID); err != nil {
		g.log.Error(errCriticalSessionRequired, zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusPreconditionRequired)
		return "", false
	}
	if err := g.enforceTOTPRateLimit(r.Context(), rateLimitPrefix+":"+userID); err != nil {
		g.log.Error(errTOTPRateLimitExceeded, zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusTooManyRequests)
		return "", false
	}
	return userID, true
}

// @Summary      Create critical session token
// @Description  Creates a critical session token required for sensitive operations like 2FA setup or disable
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/auth/critical-session [post]
func (g *gateway) criticalSessionHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userID == "" {
		g.log.Error(errUnauthorized, zap.String("handler", "criticalSession"))
		middleware.WriteErrorPage(w, http.StatusNotFound)
		return
	}
	if g.sessionStore == nil {
		g.log.Error("Session store unavailable")
		middleware.WriteErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	token, err := g.sessionStore.CreateCriticalSession(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to create critical session", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"critical_session_token": token,
	}); err != nil {
		g.log.Error("Failed to encode critical session response", zap.Error(err))
	}
}
func encodeQRCodeBase64(qrCodeURL string) (string, error) {
	key, err := otp.NewKeyFromURL(qrCodeURL)
	if err != nil {
		return "", fmt.Errorf("parse otp key URL: %w", err)
	}
	img, err := key.Image(256, 256)
	if err != nil {
		return "", fmt.Errorf("render qr code image: %w", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("encode qr code PNG: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// @Summary      Register new user
// @Description  Registers a new user account with email, password, full name and role
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Registration request body"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/register [post]
func (g *gateway) registerHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode register request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	if err := validator.ValidateRegisterRequest(&userpb.RegisterRequest{
		Email: req.Email, Password: req.Password, FullName: req.FullName, Role: req.Role,
	}); err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	if profanity.Contains(req.FullName) {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	resp, err := g.userClient.Register(r.Context(), &userpb.RegisterRequest{
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
		Role:     req.Role,
	})
	if err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		g.log.Error("Register failed", zap.Error(err))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	response := map[string]interface{}{"status": "ok"}
	if resp.GetMessage() != "" {
		response["message"] = resp.GetMessage()
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		g.log.Error(logFailedToEncodeResponse, zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
}

// @Summary      Register with invite code
// @Description  Registers a new user using an invite code with additional profile details
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Registration with invite request body"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/register/invite [post]
func (g *gateway) registerWithInviteHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		FullName   string `json:"full_name"`
		InviteCode string `json:"invite_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode register with invite request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	if err := validator.ValidatePassword(req.Password); err != nil {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	resp, err := g.userClient.RegisterWithInvite(r.Context(), &userpb.RegisterWithInviteRequest{
		Email:      req.Email,
		Password:   req.Password,
		FullName:   req.FullName,
		InviteCode: req.InviteCode,
	})
	if err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		g.log.Error("Register with invite failed", zap.Error(err))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	response := map[string]interface{}{
		"status":  "ok",
		"user_id": resp.GetUserId(),
	}
	if resp.GetMessage() != "" {
		response["message"] = resp.GetMessage()
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		g.log.Error(logFailedToEncodeResponse, zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
}

// @Summary      Validate invite code
// @Description  Validates an invite code and returns associated role and specialty
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Invite code validation request"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/invite/validate [post]
func (g *gateway) validateInviteCodeHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode validate invite request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	resp, err := g.userClient.ValidateInviteCode(r.Context(), &userpb.ValidateInviteCodeRequest{
		Code: req.Code,
	})
	if err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		g.log.Error("Failed to validate invite code", zap.Error(err))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"is_valid":  resp.GetIsValid(),
		"role":      resp.GetRole(),
		"specialty": resp.GetSpecialty(),
		"error":     resp.GetErrorMessage(),
	}); err != nil {
		g.log.Error(logFailedToEncodeResponse, zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
}

// @Summary      User login
// @Description  Authenticates user with email and password, returns JWT tokens or requires 2FA verification
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Login credentials"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      429  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/login [post]
func (g *gateway) loginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode login request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if err := validator.ValidateLoginRequest(&userpb.LoginRequest{
		Email: req.Email, Password: req.Password,
	}); err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	if g.repo != nil {
		emailHash := sha256.Sum256([]byte(req.Email))
		emailHashHex := hex.EncodeToString(emailHash[:])
		exists, existsErr := g.repo.UserExistsByEmailHash(r.Context(), emailHashHex)
		if existsErr != nil {
			g.log.Error("Failed to check email for login", zap.Error(existsErr))
			middleware.WriteErrorPage(w, http.StatusServiceUnavailable)
			return
		}
		if !exists {
			middleware.WriteErrorPage(w, http.StatusUnauthorized)
			return
		}
	}
	resp, err := g.userClient.Login(r.Context(), &userpb.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		httpCode, errMsg := grpcToHTTPStatus(err)
		email := html.EscapeString(strings.ReplaceAll(strings.ReplaceAll(req.Email, "\n", ""), "\r", ""))
		g.log.Error("Login failed", zap.Error(err), zap.String("email", sanitize.LogString(email)))
		if httpCode == http.StatusUnauthorized && strings.Contains(errMsg, "Email not confirmed") {
			g.log.Warn("Login attempt with unconfirmed email", zap.String("email", sanitize.LogString(email)))
			middleware.WriteErrorPage(w, http.StatusUnauthorized)
			return
		}
		g.log.Error("Login request failed", zap.Int("http_code", httpCode), zap.String("error", sanitize.LogString(errMsg)))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	if g.userTOTPEnabled(r.Context(), resp.GetUserId()) {
		g.writeTwoFARequired(r.Context(), w, resp.GetUserId(), "Failed to encode 2FA response")
		return
	}
	g.writeLoginSuccess(r.Context(), w, resp)
}
func (g *gateway) writeTwoFARequired(ctx context.Context, w http.ResponseWriter, userID, encodeErrorMessage string) {
	tempToken := uuid.New().String()
	if err := g.valkeyDB.Set(ctx, twoFATempPrefix+tempToken, userID, 5*time.Minute).Err(); err != nil {
		g.log.Error("Failed to store 2FA temporary token", zap.Error(err))
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"requires_2fa": true,
		"temp_token":   tempToken,
		"message":      "Please provide your 2FA code",
	}); err != nil {
		g.log.Error(encodeErrorMessage, zap.Error(err))
	}
}
func (g *gateway) writeLoginSuccess(ctx context.Context, w http.ResponseWriter, resp *userpb.LoginResponse) {
	setAccessCookie(w, resp.GetAccessToken())
	if refreshToken, err := g.issueRefreshToken(ctx, resp.GetUserId()); err == nil {
		setRefreshCookie(w, refreshToken)
	} else {
		g.log.Warn("Failed to issue refresh token", zap.Error(err))
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "ok",
		"token_type": resp.GetTokenType(),
		"expires_in": 900,
	}); err != nil {
		g.log.Error("Failed to encode login response", zap.Error(err))
	}
}

// @Summary      User logout
// @Description  Logs out the current user and invalidates the server session
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/logout [post]
func (g *gateway) logoutHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if ok && g.sessionStore != nil {
		if err := g.sessionStore.InvalidateUserSession(r.Context(), userID); err != nil {
			g.log.Warn("Failed to invalidate server session", zap.String("user_id", sanitize.LogString(userID)), zap.Error(err))
		}
	}
	logoutHeaders := middleware.LogoutHeaders()
	for key, values := range logoutHeaders {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	accessCookie := &http.Cookie{
		Name:     accessTokenCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	}
	http.SetCookie(w, accessCookie)
	refreshCookie := &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	}
	http.SetCookie(w, refreshCookie)
	w.Header().Set(headerContentType, contentTypeJSON)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "logged_out"}); err != nil {
		g.log.Error("Failed to encode logout response", zap.Error(err))
	}
}

// @Summary      Confirm email address
// @Description  Confirms user email address using the provided confirmation token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Email confirmation token"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/auth/confirm [post]
func (g *gateway) confirmEmailHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode confirm email request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	if req.Token == "" {
		g.log.Error("Missing token in confirm email request")
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	resp, err := g.userClient.ConfirmEmail(r.Context(), &userpb.ConfirmEmailRequest{Token: req.Token})
	if err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		g.log.Error("Confirm email failed", zap.Error(err))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"message": "Email confirmed. You can now log in.",
		"user_id": resp.GetUserId(),
	}); err != nil {
		g.log.Error(logFailedToEncodeResponse, zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
}

// @Summary      Email confirmation page
// @Description  Serves the email confirmation HTML page
// @Tags         Auth
// @Produce      html
// @Success      200  {string}  string
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /confirm [get]
func (g *gateway) emailConfirmPageHandler(w http.ResponseWriter, _ *http.Request) {
	indexPath := "./web/dist/index.html"
	indexBytes, err := os.ReadFile(indexPath) // #nosec G304 -- путь фиксирован в коде
	if err != nil {
		g.log.Error("Failed to load index.html", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	w.Header().Set(headerContentType, "text/html; charset=utf-8")
	if _, err := w.Write(indexBytes); err != nil {
		g.log.Error("Failed to write index.html", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
}

// @Summary      Initiate Yandex ID OAuth login
// @Description  Redirects user to Yandex ID consent screen
// @Tags         Auth
// @Produce      html
// @Success      307  {string}  string
// @Failure      501  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/auth/yandex [get]
func (g *gateway) yandexLoginHandler(w http.ResponseWriter, r *http.Request) {
	if g.yandexOAuthConfig == nil {
		g.log.Error(errYandexOAuthNotConfigured)
		middleware.WriteErrorPage(w, http.StatusNotImplemented)
		return
	}
	if captchaToken := r.URL.Query().Get("captcha_token"); captchaToken != "" && g.captchaProvider != nil {
		http.SetCookie(w, &http.Cookie{
			Name:     yandexCaptchaCookieName,
			Value:    captchaToken,
			Path:     "/",
			MaxAge:   yandexCaptchaCookieMaxAge,
			Expires:  time.Now().Add(time.Duration(yandexCaptchaCookieMaxAge) * time.Second),
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})
	}
	state, err := generateOAuthState()
	if err != nil {
		g.log.Error("Failed to generate Yandex OAuth state", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     yandexOAuthStateCookie,
		Value:    state,
		Path:     "/",
		MaxAge:   600,
		Expires:  time.Now().Add(10 * time.Minute),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	redirectURL := g.yandexOAuthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
}

// @Summary      Yandex ID OAuth callback
// @Description  Handles Yandex ID OAuth callback, exchanges authorization code for access token and user info
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        state  query  string  false  "OAuth state parameter"
// @Param        code   query  string  false  "Authorization code from Yandex"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      429  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/auth/yandex/callback [get]
func (g *gateway) yandexCallbackHandler(w http.ResponseWriter, r *http.Request) {
	if g.yandexOAuthConfig == nil {
		g.log.Error(errYandexOAuthNotConfigured)
		middleware.WriteErrorPage(w, http.StatusNotImplemented)
		return
	}
	if g.captchaProvider != nil {
		var captchaToken string
		if cookie, err := r.Cookie(yandexCaptchaCookieName); err == nil {
			captchaToken = cookie.Value
		}
		clientIP := getClientIP(r)
		if !g.ValidateCaptcha(captchaToken, clientIP) {
			g.log.Warn("Yandex OAuth callback without valid CAPTCHA", zap.String("ip", sanitize.LogString(clientIP)))
			http.SetCookie(w, &http.Cookie{
				Name:     yandexCaptchaCookieName,
				Value:    "",
				Path:     "/",
				HttpOnly: true,
				Secure:   true,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   -1,
			})
			mw := &captchaMiddleware{
				provider: g.captchaProvider,
				log:      g.log.Logger,
			}
			mw.WriteCaptchaRequired(w, g.captchaSiteKey)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     yandexCaptchaCookieName,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
	}
	accessToken, ok := g.yandexAccessToken(w, r)
	if !ok {
		return
	}
	yandexUserInfo, err := g.fetchYandexUserInfo(r.Context(), accessToken)
	if err != nil {
		g.log.Error("Failed to fetch Yandex userinfo", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	emailVal := yandexUserInfo.DefaultEmail
	if emailVal == "" {
		emailVal = yandexUserInfo.Email
	}
	grpcResp, err := g.userClient.AuthenticateYandex(r.Context(), &userpb.AuthenticateYandexRequest{
		YandexId:  yandexUserInfo.ID,
		Email:     emailVal,
		Login:     yandexUserInfo.Login,
		FirstName: yandexUserInfo.FirstName,
		LastName:  yandexUserInfo.LastName,
	})
	if err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		g.log.Error("Yandex auth failed", zap.Error(err))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	if g.userTOTPEnabled(r.Context(), grpcResp.GetUserId()) {
		g.writeTwoFARequired(r.Context(), w, grpcResp.GetUserId(), "Failed to encode Yandex 2FA response")
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	accessCookie := &http.Cookie{
		Name:     accessTokenCookieName,
		Value:    grpcResp.GetAccessToken(),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   900,
	}
	http.SetCookie(w, accessCookie)
	http.Redirect(w, r, "/", http.StatusFound)
}

type yandexUserInfo struct {
	ID           string `json:"id"`
	Login        string `json:"login"`
	DefaultEmail string `json:"default_email"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Email        string `json:"email"`
}

func (g *gateway) yandexAccessToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	state := r.URL.Query().Get("state")
	cookie, err := r.Cookie(yandexOAuthStateCookie)
	if err != nil || state == "" || cookie == nil || subtle.ConstantTimeCompare([]byte(state), []byte(cookie.Value)) != 1 {
		g.log.Error("Invalid OAuth state")
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return "", false
	}
	http.SetCookie(w, &http.Cookie{
		Name:     yandexOAuthStateCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	code := r.URL.Query().Get("code")
	if code == "" {
		g.log.Error("Missing authorization code")
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return "", false
	}
	token, err := g.yandexOAuthConfig.Exchange(r.Context(), code)
	if err != nil {
		g.log.Error("Failed to exchange Yandex code", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return "", false
	}
	accessToken, ok := token.Extra("access_token").(string)
	if !ok || accessToken == "" {
		g.log.Error("Yandex token missing access_token")
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return "", false
	}
	return accessToken, true
}
func (g *gateway) fetchYandexUserInfo(ctx context.Context, accessToken string) (*yandexUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://login.yandex.ru/info?format=json", nil)
	if err != nil {
		return nil, fmt.Errorf("create user info request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	client := &http.Client{Timeout: 10 * time.Second}
	userInfoResp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch user info: %w", err)
	}
	defer func() {
		if closeErr := userInfoResp.Body.Close(); closeErr != nil {
			g.log.Warn("Failed to close Yandex user info response body", zap.Error(closeErr))
		}
	}()
	if userInfoResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info returned status %d", userInfoResp.StatusCode)
	}
	var info yandexUserInfo
	if err := json.NewDecoder(userInfoResp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("decode user info: %w", err)
	}
	if info.ID == "" || info.DefaultEmail == "" {
		return nil, errors.New("user info missing required fields")
	}
	return &info, nil
}

// @Summary      Setup TOTP two-factor authentication
// @Description  Generates TOTP secret and QR code for two-factor authentication setup
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      412  {object}  map[string]interface{}
// @Failure      429  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/auth/2fa/setup [post]
func (g *gateway) setupTOTPHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := g.requireTOTPAuth(w, r, "setupTOTP", "setup")
	if !ok {
		return
	}
	resp, err := g.userClient.SetupTOTP(r.Context(), &userpb.SetupTOTPRequest{UserId: userID})
	if err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		g.log.Error("TOTP setup failed", zap.Error(err))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	qrCodeBase64, err := encodeQRCodeBase64(resp.QrCodeUrl)
	if err != nil {
		g.log.Warn("Failed to encode TOTP QR code", zap.Error(err))
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"qr_code_url":    resp.QrCodeUrl,
		"qr_code_base64": qrCodeBase64,
		"secret":         resp.Secret,
		"backup_codes":   resp.BackupCodes,
	}); err != nil {
		g.log.Error("Failed to encode TOTP setup response", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
}

// @Summary      Confirm TOTP setup
// @Description  Verifies TOTP passcode and completes two-factor authentication setup
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "TOTP confirmation request"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      412  {object}  map[string]interface{}
// @Failure      429  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/auth/2fa/confirm [post]
func (g *gateway) confirmTOTPHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := g.requireTOTPAuth(w, r, "confirmTOTP", "confirm")
	if !ok {
		return
	}
	var req struct {
		Passcode    string   `json:"passcode"`
		TempSecret  string   `json:"temp_secret"`
		BackupCodes []string `json:"backup_codes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode confirm TOTP request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	resp, err := g.userClient.ConfirmTOTP(r.Context(), &userpb.ConfirmTOTPRequest{
		UserId:      userID,
		Passcode:    req.Passcode,
		TempSecret:  req.TempSecret,
		BackupCodes: req.BackupCodes,
	})
	if g.handleGRPCError(w, err, "Failed to confirm TOTP") {
		return
	}
	if !resp.Success {
		g.log.Warn("TOTP confirmation failed", zap.String("message", resp.Message))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	if g.writeJSONMap(w, map[string]interface{}{
		"success": resp.Success,
		"message": resp.Message,
	}, "Failed to encode TOTP confirm response") {
		return
	}
}

// @Summary      Verify TOTP code
// @Description  Verifies TOTP passcode using temporary token and returns access tokens
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "TOTP verification request"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      429  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/auth/2fa/verify [post]
func (g *gateway) verifyTOTPHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := g.decodeVerifyTOTPRequest(w, r)
	if !ok {
		return
	}
	userID, ok := g.resolveTwoFATempToken(w, r, req.TempToken)
	if !ok {
		return
	}
	rateLimitErr := g.enforceTOTPRateLimit(r.Context(), "verify:"+userID)
	if rateLimitErr != nil {
		g.log.Error(errTOTPRateLimitExceeded, zap.Error(rateLimitErr))
		middleware.WriteErrorPage(w, http.StatusTooManyRequests)
		return
	}
	resp, err := g.userClient.VerifyTOTP(r.Context(), &userpb.VerifyTOTPRequest{
		UserId:       userID,
		Passcode:     req.Passcode,
		IsBackupCode: req.IsBackupCode,
	})
	if err != nil {
		httpCode, _ := grpcToHTTPStatus(err)
		g.log.Error("Failed to verify TOTP", zap.Error(err))
		middleware.WriteErrorPage(w, httpCode)
		return
	}
	if !resp.Valid {
		g.log.Error("Invalid TOTP code")
		middleware.WriteErrorPage(w, http.StatusUnauthorized)
		return
	}
	if err := g.valkeyDB.Del(r.Context(), twoFATempPrefix+req.TempToken).Err(); err != nil {
		g.log.Warn("Failed to delete 2FA temporary token", zap.Error(err))
	}
	g.writeSessionCookies(r.Context(), w, userID)
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":                 "ok",
		"token_type":             "Bearer",
		"expires_in":             900,
		"backup_codes_remaining": resp.BackupCodesRemaining,
	}); err != nil {
		g.log.Error("Failed to encode 2FA verify response", zap.Error(err))
	}
}

type verifyTOTPRequest struct {
	TempToken    string `json:"temp_token"`
	Passcode     string `json:"passcode"`
	IsBackupCode bool   `json:"is_backup_code"`
}

func (g *gateway) decodeVerifyTOTPRequest(w http.ResponseWriter, r *http.Request) (*verifyTOTPRequest, bool) {
	var req verifyTOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode verify TOTP request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return nil, false
	}
	if req.TempToken == "" || req.Passcode == "" {
		g.log.Error("Missing temp_token or passcode in verify TOTP request")
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return nil, false
	}
	return &req, true
}
func (g *gateway) resolveTwoFATempToken(w http.ResponseWriter, r *http.Request, tempToken string) (string, bool) {
	userID, err := g.valkeyDB.Get(r.Context(), twoFATempPrefix+tempToken).Result()
	if err != nil {
		g.log.Error("Invalid or expired 2FA session", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusUnauthorized)
		return "", false
	}
	return userID, true
}
func (g *gateway) writeSessionCookies(ctx context.Context, w http.ResponseWriter, userID string) {
	accessToken, err := g.issueJWT(ctx, userID)
	if err != nil {
		g.log.Error("Failed to issue JWT after 2FA", zap.Error(err), zap.String("user_id", sanitize.LogString(userID)))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	refreshToken, rtErr := g.issueRefreshToken(ctx, userID)
	if rtErr != nil {
		g.log.Warn("Failed to issue refresh token after 2FA", zap.Error(rtErr))
	}
	setAccessCookie(w, accessToken)
	if rtErr == nil {
		setRefreshCookie(w, refreshToken)
	}
}
func setAccessCookie(w http.ResponseWriter, accessToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     accessTokenCookieName,
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   900,
	})
}
func setRefreshCookie(w http.ResponseWriter, refreshToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   7 * 24 * 60 * 60,
	})
}
func clearAuthCookies(w http.ResponseWriter) {
	for _, name := range []string{accessTokenCookieName, refreshTokenCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
			MaxAge:   -1,
		})
	}
}

// @Summary      Disable TOTP two-factor authentication
// @Description  Disables two-factor authentication after verifying current passcode
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "TOTP disable request"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      412  {object}  map[string]interface{}
// @Failure      429  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/auth/2fa/disable [post]
func (g *gateway) disableTOTPHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := g.requireTOTPAuth(w, r, "disableTOTP", "disable")
	if !ok {
		return
	}
	var req struct {
		Passcode string `json:"passcode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode disable TOTP request", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	resp, err := g.userClient.DisableTOTP(r.Context(), &userpb.DisableTOTPRequest{
		UserId:   userID,
		Passcode: req.Passcode,
	})
	if g.handleGRPCError(w, err, "Failed to disable TOTP") {
		return
	}
	if g.writeJSONMap(w, map[string]interface{}{
		"success": resp.Success,
		"message": resp.Message,
	}, "Failed to encode TOTP disable response") {
		return
	}
}

// @Summary      Get TOTP status
// @Description  Returns whether TOTP is enabled and remaining backup codes count
// @Tags         Auth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/auth/2fa/status [get]
func (g *gateway) totpStatusHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userID == "" {
		g.log.Error(errUnauthorized, zap.String("handler", "totpStatus"))
		middleware.WriteErrorPage(w, http.StatusNotFound)
		return
	}
	resp, err := g.userClient.GetUserClaims(r.Context(), &userpb.GetUserClaimsRequest{UserId: userID})
	if err != nil {
		g.log.Error("Failed to load TOTP status", zap.Error(err), zap.String("user_id", sanitize.LogString(userID)))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"enabled":                resp.GetTotpEnabled(),
		"backup_codes_remaining": resp.GetTotpBackupCodesRemaining(),
	}); err != nil {
		g.log.Error("Failed to encode TOTP status response", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
}

// @Summary      Refresh access token
// @Description  Rotates refresh token and returns new access and refresh tokens
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Refresh token request"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/auth/refresh [post]
func (g *gateway) refreshHandler(w http.ResponseWriter, r *http.Request) {
	var refreshToken string
	if cookie, err := r.Cookie(refreshTokenCookieName); err == nil {
		refreshToken = cookie.Value
	}
	if refreshToken == "" {
		g.log.Error("Missing refresh_token in cookie")
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	accessToken, newRefresh, err := g.rotateRefreshToken(r.Context(), refreshToken)
	if err != nil {
		g.log.Warn("Refresh token rotation failed", zap.Error(err))
		clearAuthCookies(w)
		middleware.WriteErrorPage(w, http.StatusUnauthorized)
		return
	}
	accessCookie := &http.Cookie{
		Name:     accessTokenCookieName,
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   900,
	}
	http.SetCookie(w, accessCookie)
	refreshCookie := &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    newRefresh,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   7 * 24 * 60 * 60,
	}
	http.SetCookie(w, refreshCookie)
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "ok",
		"token_type": "Bearer",
		"expires_in": 900,
	}); err != nil {
		g.log.Error("Failed to encode refresh response", zap.Error(err))
	}
}

// @Summary      Request password reset
// @Description  Sends password reset code to user email
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Email for password reset"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /api/v1/auth/forgot-password [post]
func (g *gateway) forgotPasswordHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	if err := validator.ValidateEmail(email); err != nil {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	if g.repo == nil || g.valkeyDB == nil {
		g.log.Error("Password reset unavailable: missing repo or valkey")
		middleware.WriteErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	emailHash := sha256.Sum256([]byte(email))
	emailHashHex := hex.EncodeToString(emailHash[:])
	exists, err := g.repo.UserExistsByEmailHash(r.Context(), emailHashHex)
	if err != nil {
		g.log.Error("Failed to check email for password reset", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	if !exists {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	code, codeErr := generateResetCode()
	if codeErr != nil {
		g.log.Error("Failed to generate password reset code", zap.Error(codeErr))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	codeHash := hashResetCode(code)
	key := resetCodePrefix + email
	if err := g.valkeyDB.Set(r.Context(), key, codeHash, 15*time.Minute).Err(); err != nil {
		g.log.Error("Failed to store password reset code", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	if g.emailSender != nil {
		go func() {
			emailCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 15*time.Second)
			defer cancel()
			if sendErr := g.emailSender.SendPasswordResetEmail(emailCtx, email, code, ""); sendErr != nil {
				g.log.Warn("Failed to send password reset email",
					zap.Error(sendErr),
					zap.String("email", sanitize.LogString(email)))
			}
		}()
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	resp := map[string]interface{}{
		"status":  "ok",
		"message": "Код отправлен на email",
	}
	if debugEndpointsEnabled() {
		resp["debug_code"] = code
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		g.log.Error("Failed to encode password reset response", zap.Error(err))
	}
}

// @Summary      Reset password with code
// @Description  Resets user password using email code
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Reset password request"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /api/v1/auth/reset [post]
func (g *gateway) resetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	email, code, newPassword, errMsg, status := g.decodeResetRequest(r)
	if errMsg != "" {
		middleware.WriteErrorPage(w, status)
		return
	}
	if g.valkeyDB == nil || g.repo == nil {
		g.log.Error("Password reset rejected: token store or repo unavailable")
		middleware.WriteErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	emailHashHex := hashEmail(email)
	exists, err := g.repo.UserExistsByEmailHash(r.Context(), emailHashHex)
	if err != nil {
		g.log.Error("Failed to check email for password reset", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	if !exists {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	if !g.resetPasswordCodeValid(r.Context(), email, code) {
		middleware.WriteErrorPage(w, http.StatusBadRequest)
		return
	}
	hash, hashErr := password.HashArgon2id(newPassword)
	if hashErr != nil {
		g.log.Error("Failed to hash new password", zap.Error(hashErr))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	if err := g.repo.UpdatePasswordByEmail(r.Context(), emailHashHex, hash); err != nil {
		g.log.Error("Failed to update password", zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return
	}
	g.valkeyDB.Del(r.Context(), resetCodePrefix+email)
	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"message": "Пароль изменён",
	})
}

func (g *gateway) decodeResetRequest(r *http.Request) (email, code, newPassword string, errMsg string, status int) {
	var req struct {
		Email       string `json:"email"`
		Code        string `json:"code"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return "", "", "", errBadRequest, http.StatusBadRequest
	}
	email = strings.ToLower(strings.TrimSpace(req.Email))
	code = strings.TrimSpace(req.Code)
	newPassword = req.NewPassword
	if email == "" || code == "" || newPassword == "" {
		return "", "", "", "email, code и new_password обязательны", http.StatusBadRequest
	}
	if err := validator.ValidateEmail(email); err != nil {
		return "", "", "", translateError(err.Error()), http.StatusBadRequest
	}
	if !regexp.MustCompile(`^\d{6}$`).MatchString(code) {
		return "", "", "", msgInvalidResetCodeFormat, http.StatusBadRequest
	}
	if err := validator.ValidatePassword(newPassword); err != nil {
		return "", "", "", translateError(err.Error()), http.StatusBadRequest
	}
	return email, code, newPassword, "", 0
}

func (g *gateway) resetPasswordCodeValid(ctx context.Context, email, code string) bool {
	stored, getErr := g.valkeyDB.Get(ctx, resetCodePrefix+email).Result()
	if getErr != nil || stored == "" {
		g.log.Warn("Invalid password reset code", zap.String("email", sanitize.LogString(email)))
		return false
	}
	incomingHash := hashResetCode(code)
	if subtle.ConstantTimeCompare([]byte(stored), []byte(incomingHash)) != 1 {
		g.log.Warn("Invalid password reset code", zap.String("email", sanitize.LogString(email)))
		return false
	}
	return true
}

func hashEmail(email string) string {
	sum := sha256.Sum256([]byte(email))
	return hex.EncodeToString(sum[:])
}

func (g *gateway) handleGRPCError(w http.ResponseWriter, err error, msg string) bool {
	if err == nil {
		return false
	}
	httpCode, _ := grpcToHTTPStatus(err)
	g.log.Error(msg, zap.Error(err))
	middleware.WriteErrorPage(w, httpCode)
	return true
}
func (g *gateway) writeJSONMap(w http.ResponseWriter, data map[string]interface{}, errorMsg string) bool {
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		g.log.Error(errorMsg, zap.Error(err))
		middleware.WriteErrorPage(w, http.StatusInternalServerError)
		return true
	}
	return false
}


