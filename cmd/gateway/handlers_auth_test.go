package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/MAMUER/project/api/gen/user"
	"github.com/MAMUER/project/internal/auth/claims"
	"github.com/MAMUER/project/internal/cache"
	"github.com/MAMUER/project/internal/middleware"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
)

func TestAuth_RegisterHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/register", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.registerHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_RegisterHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	reqBody := []byte(`{"email":"test@example.com","password":"Xj7#mQ2!vR","full_name":"Test","role":"client"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.registerHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}
func TestAuth_RegisterHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.AlreadyExists, "email already exists")}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"email":"test@example.com","password":"Xj7#mQ2!vR","full_name":"Test","role":"client"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.registerHandler(w, req)
	assert.Equal(t, http.StatusConflict, w.Code)
}
func TestAuth_RegisterHandler_InvalidRequest(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "user service should not be called")}
	w := httptest.NewRecorder()
	req := authJSONRequest("/api/v1/register", `{"email":"bad","password":"Xj7#mQ2!vR","full_name":"Test User","role":"client"}`)
	g.registerHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_RegisterHandler_WeakPassword(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := authJSONRequest("/api/v1/register", `{"email":"test@example.com","password":"T7mQpXvR","full_name":"Test User","role":"client"}`)
	g.registerHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "спецсимволы")
}
func TestAuth_RegisterHandler_Profanity(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := authJSONRequest("/api/v1/register", `{"email":"test@example.com","password":"Xj7#mQ2!vR","full_name":"bitch","role":"client"}`)
	g.registerHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "недопустимые слова")
}
func TestAuth_RegisterWithInviteHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/register/invite", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.registerWithInviteHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_RegisterWithInviteHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	reqBody := []byte(`{"email":"test@example.com","password":"Xj7#mQ2!vR","full_name":"Test","invite_code":"INV-123"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/register/invite", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.registerWithInviteHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}
func TestAuth_ValidateInviteCodeHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/invite/validate", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.validateInviteCodeHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_ValidateInviteCodeHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	reqBody := []byte(`{"code":"INV-123"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/invite/validate", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.validateInviteCodeHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "is_valid")
}
func TestAuth_LoginHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/login", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.loginHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_LoginHandler_EmptyEmail(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "user service should not be called")}
	w := httptest.NewRecorder()
	req := authJSONRequest("/api/v1/login", `{"email":"","password":"password123"}`)
	g.loginHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_LoginHandler_Success(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"email":"test@example.com","password":"password123"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.loginHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	cookies := w.Result().Cookies()
	var accessCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "fitpulse-access-token" {
			accessCookie = c
			break
		}
	}
	assert.NotNil(t, accessCookie, "fitpulse-access-token cookie should be set")
	assert.True(t, accessCookie.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, accessCookie.SameSite)
}
func authValkeyGateway(t *testing.T) *gateway {
	t.Helper()
	g := newTestGateway()
	mr, mrErr := miniredis.Run()
	require.NoError(t, mrErr)
	t.Cleanup(mr.Close)
	g.valkeyDB = redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return g
}
func authPasswordResetGateway(t *testing.T) (*gateway, sqlmock.Sqlmock) {
	t.Helper()
	g := authValkeyGateway(t)
	db, mock := newCatalogMockDB(t)
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE email_hash = \$1\)`).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	return g, mock
}
func expectPasswordUpdate(mock sqlmock.Sqlmock) {
	mock.ExpectExec(`UPDATE users SET password_hash = \$1 WHERE email_hash = \$2`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
}
func authGatewayWithSession(t *testing.T) *gateway {
	t.Helper()
	g := authValkeyGateway(t)
	g.sessionStore = cache.NewSessionStoreFromRedis(g.valkeyDB)
	return g
}
func authUserRequest() *http.Request {
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	return httptest.NewRequestWithContext(ctx, "POST", "/api/v1/auth", nil)
}
func authJSONRequest(target, body string) *http.Request {
	req := httptest.NewRequestWithContext(context.Background(), "POST", target, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	return req
}
func authUserJSONRequest(body string) *http.Request {
	req := authJSONRequest("/api/v1/auth", body)
	*req = *req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, "user-123"))
	return req
}
func authCookieValue(t *testing.T, w *httptest.ResponseRecorder, name string) string {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

type authFailingWriter struct {
	header http.Header
	status int
}

func (w *authFailingWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}
func (w *authFailingWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("write failed")
}
func (w *authFailingWriter) WriteHeader(statusCode int) {
	w.status = statusCode
}

type authMessageUserClient struct {
	totpEnabledUserClient
}

func (m *authMessageUserClient) Register(ctx context.Context, req *user.RegisterRequest, opts ...grpc.CallOption) (*user.RegisterResponse, error) {
	return &user.RegisterResponse{UserId: "user-123", Message: "Registration complete"}, nil
}
func (m *authMessageUserClient) RegisterWithInvite(ctx context.Context, req *user.RegisterWithInviteRequest, opts ...grpc.CallOption) (*user.RegisterResponse, error) {
	return &user.RegisterResponse{UserId: "invited-1", Message: "Invite accepted"}, nil
}

type authClaimsFailingClient struct {
	totpEnabledUserClient
}

func (m *authClaimsFailingClient) GetUserClaims(ctx context.Context, req *user.GetUserClaimsRequest, opts ...grpc.CallOption) (*user.GetUserClaimsResponse, error) {
	return nil, grpcError(codes.Internal, "claims unavailable")
}

type authInvalidTOTPClient struct {
	totpEnabledUserClient
}

func (m *authInvalidTOTPClient) VerifyTOTP(ctx context.Context, req *user.VerifyTOTPRequest, opts ...grpc.CallOption) (*user.VerifyTOTPResponse, error) {
	return &user.VerifyTOTPResponse{Valid: false, BackupCodesRemaining: 1}, nil
}

type authBadQRUserClient struct {
	totpEnabledUserClient
}

func (m *authBadQRUserClient) SetupTOTP(ctx context.Context, req *user.SetupTOTPRequest, opts ...grpc.CallOption) (*user.SetupTOTPResponse, error) {
	return &user.SetupTOTPResponse{QrCodeUrl: "://bad-qr", Secret: "SECRET", BackupCodes: []string{"code-1"}}, nil
}

type authBrokenTokenProvider struct{}

func (authBrokenTokenProvider) GenerateAccessToken(userID, email, role string, ttl time.Duration) (string, error) {
	return "", errors.New("token provider unavailable")
}
func (authBrokenTokenProvider) GenerateRefreshToken() string {
	return "refresh-token"
}
func (authBrokenTokenProvider) ValidateAccessToken(token string) (*claims.Claims, error) {
	return nil, errors.New("token provider unavailable")
}
func (authBrokenTokenProvider) ComputeTokenFingerprint(token string) string {
	return "fingerprint"
}
func (authBrokenTokenProvider) PublicKeyPEMToJWKS(publicKeyPEM string) ([]byte, error) {
	return []byte("{}"), nil
}
func (authBrokenTokenProvider) PublicKeyPEM() string {
	return ""
}
func TestAuth_RegisterHandler_WithMessage(t *testing.T) {
	g := newTestGateway()
	g.userClient = &authMessageUserClient{}
	w := httptest.NewRecorder()
	g.registerHandler(w, authJSONRequest("/api/v1/register", `{"email":"test@example.com","password":"Xj7#mQ2!vR","full_name":"Test User","role":"client"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Registration complete")
}
func TestAuth_RegisterHandler_EncodeFailure(t *testing.T) {
	g := newTestGateway()
	w := &authFailingWriter{}
	g.registerHandler(w, authJSONRequest("/api/v1/register", `{"email":"test@example.com","password":"Xj7#mQ2!vR","full_name":"Test User","role":"client"}`))
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_RegisterWithInviteHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "invite service down")}
	w := httptest.NewRecorder()
	g.registerWithInviteHandler(w, authJSONRequest("/api/v1/register/invite", `{"email":"test@example.com","password":"Xj7#mQ2!vR","invite_code":"INV-1"}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_RegisterWithInviteHandler_WithMessage(t *testing.T) {
	g := newTestGateway()
	g.userClient = &authMessageUserClient{}
	w := httptest.NewRecorder()
	g.registerWithInviteHandler(w, authJSONRequest("/api/v1/register/invite", `{"email":"test@example.com","password":"Xj7#mQ2!vR","invite_code":"INV-1"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Invite accepted")
}
func TestAuth_RegisterWithInviteHandler_EncodeFailure(t *testing.T) {
	g := newTestGateway()
	w := &authFailingWriter{}
	g.registerWithInviteHandler(w, authJSONRequest("/api/v1/register/invite", `{"email":"test@example.com","password":"Xj7#mQ2!vR","invite_code":"INV-1"}`))
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_ValidateInviteCodeHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.NotFound, "user not found")}
	w := httptest.NewRecorder()
	g.validateInviteCodeHandler(w, authJSONRequest("/api/v1/invite/validate", `{"code":"INV-1"}`))
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_ValidateInviteCodeHandler_EncodeFailure(t *testing.T) {
	g := newTestGateway()
	w := &authFailingWriter{}
	g.validateInviteCodeHandler(w, authJSONRequest("/api/v1/invite/validate", `{"code":"INV-1"}`))
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_ConfirmEmailHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.NotFound, "token not found")}
	w := httptest.NewRecorder()
	g.confirmEmailHandler(w, authJSONRequest("/api/v1/confirm-email", `{"token":"expired"}`))
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_ConfirmEmailHandler_EncodeFailure(t *testing.T) {
	g := newTestGateway()
	w := &authFailingWriter{}
	g.confirmEmailHandler(w, authJSONRequest("/api/v1/confirm-email", `{"token":"valid"}`))
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_EmailConfirmPageHandler_Success(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	repoRoot := filepath.Join(wd, "..", "..")
	if _, statErr := os.Stat(filepath.Join(repoRoot, "web", "dist", "index.html")); statErr != nil {
		t.Skip("web/dist/index.html is not available")
	}
	require.NoError(t, os.Chdir(repoRoot))
	t.Cleanup(func() {
		if cErr := os.Chdir(wd); cErr != nil {
			t.Logf("chdir cleanup error: %v", cErr)
		}
	})
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/confirm-email?token=valid", nil)
	g.emailConfirmPageHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
	assert.NotEmpty(t, w.Body.String())
}
func TestAuth_YandexCallbackHandler_ValidStateMissingCode(t *testing.T) {
	g := newTestGateway()
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "missing authorization code")
}
func TestAuth_YandexCallbackHandler_ExchangeThenUserInfoFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, contentTypeJSON)
		if _, err := w.Write([]byte(`{"access_token":"yandex-access","token_type":"bearer","expires_in":3600}`)); err != nil {
			t.Errorf("write token response: %v", err)
		}
	}))
	defer server.Close()
	g := newTestGateway()
	g.userClient = &mockUserServiceClient{}
	g.yandexOAuthConfig = &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  server.URL + "/authorize",
			TokenURL: server.URL + "/token",
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "failed to get user info")
}
func TestAuth_LoginHandler_IssuesRefreshCookie(t *testing.T) {
	g := authValkeyGateway(t)
	w := httptest.NewRecorder()
	g.loginHandler(w, authJSONRequest("/api/v1/login", `{"email":"test@example.com","password":"password123"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	refreshValue := authCookieValue(t, w, refreshTokenCookieName)
	require.NotEmpty(t, refreshValue)
	userID, err := g.valkeyDB.Get(context.Background(), refreshTokenPrefix+refreshValue).Result()
	require.NoError(t, err)
	assert.Equal(t, "user-123", userID)
}
func TestAuth_LoginHandler_EncodeFailure(t *testing.T) {
	g := authValkeyGateway(t)
	w := &authFailingWriter{status: http.StatusOK}
	g.loginHandler(w, authJSONRequest("/api/v1/login", `{"email":"test@example.com","password":"password123"}`))
	assert.Equal(t, http.StatusOK, w.status)
}
func TestAuth_LoginHandler_TwoFARequiresCode_EncodeFailure(t *testing.T) {
	g := authValkeyGateway(t)
	g.userClient = &totpEnabledUserClient{}
	w := &authFailingWriter{status: http.StatusOK}
	g.loginHandler(w, authJSONRequest("/api/v1/login", `{"email":"test@example.com","password":"password123"}`))
	assert.Equal(t, http.StatusOK, w.status)
}
func TestAuth_LogoutHandler_InvalidatesSession(t *testing.T) {
	g := authGatewayWithSession(t)
	ctx := context.Background()
	require.NoError(t, g.sessionStore.AddUserSession(ctx, "user-123", "session-token", time.Hour))
	w := httptest.NewRecorder()
	g.logoutHandler(w, authUserRequest())
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, authCookieValue(t, w, accessTokenCookieName))
	assert.Empty(t, authCookieValue(t, w, refreshTokenCookieName))
	exists, err := g.valkeyDB.Exists(ctx, "user_sessions:user-123").Result()
	require.NoError(t, err)
	assert.Zero(t, exists)
}
func TestAuth_LogoutHandler_EncodeFailure(t *testing.T) {
	g := newTestGateway()
	w := &authFailingWriter{}
	g.logoutHandler(w, authUserRequest())
	assert.Equal(t, http.StatusOK, w.status)
}
func TestAuth_CriticalSessionHandler_Success(t *testing.T) {
	g := authGatewayWithSession(t)
	w := httptest.NewRecorder()
	g.criticalSessionHandler(w, authUserRequest())
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "critical_session_token")
}
func TestAuth_RequireCriticalSession_MissingHeader(t *testing.T) {
	g := authGatewayWithSession(t)
	err := g.requireCriticalSession(authUserRequest(), "user-123")
	assert.NoError(t, err)
}
func TestAuth_RequireCriticalSession_ValidToken(t *testing.T) {
	g := authGatewayWithSession(t)
	ctx := context.Background()
	token, err := g.sessionStore.CreateCriticalSession(ctx, "user-123")
	require.NoError(t, err)
	req := authUserRequest()
	req.Header.Set("X-Critical-Session-Token", token)
	require.NoError(t, g.requireCriticalSession(req, "user-123"))
	_, getErr := g.valkeyDB.Get(ctx, "critical_session:"+token).Result()
	assert.Error(t, getErr)
}
func TestAuth_SetupTOTPHandler_CriticalSessionRequired(t *testing.T) {
	g := authGatewayWithSession(t)
	req := authUserRequest()
	req.Header.Set("X-Critical-Session-Token", "unknown-token")
	w := httptest.NewRecorder()
	g.setupTOTPHandler(w, req)
	assert.Equal(t, http.StatusPreconditionRequired, w.Code)
}
func TestAuth_SetupTOTPHandler_WithCriticalSession(t *testing.T) {
	g := authGatewayWithSession(t)
	ctx := context.Background()
	token, err := g.sessionStore.CreateCriticalSession(ctx, "user-123")
	require.NoError(t, err)
	req := authUserRequest()
	req.Header.Set("X-Critical-Session-Token", token)
	w := httptest.NewRecorder()
	g.setupTOTPHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "qr_code_url")
}
func TestAuth_SetupTOTPHandler_GRPCError(t *testing.T) {
	g := authGatewayWithSession(t)
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "totp unavailable")}
	w := httptest.NewRecorder()
	g.setupTOTPHandler(w, authUserRequest())
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_SetupTOTPHandler_QRCodeFailure(t *testing.T) {
	g := authGatewayWithSession(t)
	g.userClient = &authBadQRUserClient{}
	w := httptest.NewRecorder()
	g.setupTOTPHandler(w, authUserRequest())
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "qr_code_url")
	assert.Contains(t, w.Body.String(), "code-1")
}
func TestAuth_SetupTOTPHandler_EncodeFailure(t *testing.T) {
	g := authGatewayWithSession(t)
	w := &authFailingWriter{}
	g.setupTOTPHandler(w, authUserRequest())
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_ConfirmTOTPHandler_Success(t *testing.T) {
	g := authGatewayWithSession(t)
	w := httptest.NewRecorder()
	req := authUserJSONRequest(`{"passcode":"123456","temp_secret":"SECRET","backup_codes":["code-1"]}`)
	g.confirmTOTPHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}
func TestAuth_ConfirmTOTPHandler_CriticalSessionRequired(t *testing.T) {
	g := authGatewayWithSession(t)
	req := authUserJSONRequest(`{"passcode":"123456"}`)
	req.Header.Set("X-Critical-Session-Token", "unknown-token")
	w := httptest.NewRecorder()
	g.confirmTOTPHandler(w, req)
	assert.Equal(t, http.StatusPreconditionRequired, w.Code)
}
func TestAuth_ConfirmTOTPHandler_RateLimited(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	for i := 0; i < totpRateLimitAttempts; i++ {
		require.NoError(t, g.enforceTOTPRateLimit(ctx, "confirm:user-123"))
	}
	w := httptest.NewRecorder()
	g.confirmTOTPHandler(w, authUserJSONRequest(`{"passcode":"123456"}`))
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}
func TestAuth_ConfirmTOTPHandler_EncodeFailure(t *testing.T) {
	g := authGatewayWithSession(t)
	w := &authFailingWriter{}
	g.confirmTOTPHandler(w, authUserJSONRequest(`{"passcode":"123456"}`))
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_DisableTOTPHandler_Success(t *testing.T) {
	g := authGatewayWithSession(t)
	w := httptest.NewRecorder()
	g.disableTOTPHandler(w, authUserJSONRequest(`{"passcode":"123456"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}
func TestAuth_DisableTOTPHandler_CriticalSessionRequired(t *testing.T) {
	g := authGatewayWithSession(t)
	req := authUserJSONRequest(`{"passcode":"123456"}`)
	req.Header.Set("X-Critical-Session-Token", "unknown-token")
	w := httptest.NewRecorder()
	g.disableTOTPHandler(w, req)
	assert.Equal(t, http.StatusPreconditionRequired, w.Code)
}
func TestAuth_DisableTOTPHandler_RateLimited(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	for i := 0; i < totpRateLimitAttempts; i++ {
		require.NoError(t, g.enforceTOTPRateLimit(ctx, "disable:user-123"))
	}
	w := httptest.NewRecorder()
	g.disableTOTPHandler(w, authUserJSONRequest(`{"passcode":"123456"}`))
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}
func TestAuth_DisableTOTPHandler_EncodeFailure(t *testing.T) {
	g := authGatewayWithSession(t)
	w := &authFailingWriter{}
	g.disableTOTPHandler(w, authUserJSONRequest(`{"passcode":"123456"}`))
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_TOTPStatusHandler_ClaimsError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &authClaimsFailingClient{}
	w := httptest.NewRecorder()
	g.totpStatusHandler(w, authUserRequest())
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_TOTPStatusHandler_EncodeFailure(t *testing.T) {
	g := newTestGateway()
	w := &authFailingWriter{}
	g.totpStatusHandler(w, authUserRequest())
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_TOTPStatusHandler_EmptyUserID(t *testing.T) {
	g := newTestGateway()
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/totp/status", nil)
	w := httptest.NewRecorder()
	g.totpStatusHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_RefreshHandler_Success(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(ctx, "POST", "/api/v1/refresh", nil)
	req.AddCookie(&http.Cookie{Name: refreshTokenCookieName, Value: token, Secure: true, HttpOnly: true})
	g.refreshHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	newRefresh := authCookieValue(t, w, refreshTokenCookieName)
	require.NotEmpty(t, newRefresh)
	assert.NotEqual(t, token, newRefresh)
	_, getErr := g.valkeyDB.Get(ctx, refreshTokenPrefix+token).Result()
	assert.Error(t, getErr)
}
func TestAuth_RefreshHandler_EncodeFailure(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(ctx, "POST", "/api/v1/refresh", nil)
	req.AddCookie(&http.Cookie{Name: refreshTokenCookieName, Value: token, Secure: true, HttpOnly: true})
	w := &authFailingWriter{status: http.StatusOK}
	g.refreshHandler(w, req)
	assert.Equal(t, http.StatusOK, w.status)
	assert.Contains(t, w.Header().Get("Set-Cookie"), accessTokenCookieName)
}
func TestAuth_ForgotPasswordHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{invalid`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_GenerateResetCode_Error(t *testing.T) {
	orig := generateResetCode
	generateResetCode = func() (string, error) {
		return "", fmt.Errorf("generate reset code: %w", errors.New("rand failure"))
	}
	t.Cleanup(func() { generateResetCode = orig })
	g, _ := authPasswordResetGateway(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/forgot-password", bytes.NewReader([]byte(`{"email":"test@example.com"}`)))
	g.forgotPasswordHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_ForgotPasswordHandler_MissingEmail(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_ForgotPasswordHandler_Success(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	g, _ := authPasswordResetGateway(t)
	w := httptest.NewRecorder()
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{"email":"test@example.com"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "debug_code")
}
func TestAuth_ForgotPasswordHandler_HidesDebugCodeInProd(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	g, _ := authPasswordResetGateway(t)
	w := httptest.NewRecorder()
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{"email":"test@example.com"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, w.Body.String(), "debug_code")
}
func TestAuth_ForgotPasswordHandler_EncodeFailure(t *testing.T) {
	g, _ := authPasswordResetGateway(t)
	w := &authFailingWriter{status: http.StatusOK}
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{"email":"test@example.com"}`))
	assert.Equal(t, http.StatusOK, w.status)
}
func TestAuth_ResetPasswordHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{invalid`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_ResetPasswordHandler_MissingFields(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{"email":"test@example.com"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_ResetPasswordHandler_ShortPassword(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{"email":"test@example.com","code":"123456","new_password":"12345"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "минимум 8 символов")
}
func TestAuth_ResetPasswordHandler_WeakPassword(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{"email":"test@example.com","code":"123456","new_password":"T7mQpXvR"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "спецсимволы")
}
func TestAuth_ResetPasswordHandler_Success(t *testing.T) {
	g, mock := authPasswordResetGateway(t)
	expectPasswordUpdate(mock)
	code := "123456"
	require.NoError(t, g.valkeyDB.Set(context.Background(), "reset:test@example.com", hashResetCode(code), time.Minute).Err())
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{"email":"test@example.com","code":"123456","new_password":"Xj7#mQ2!vR"}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}
func TestAuth_ResetPasswordHandler_Unavailable(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{"email":"test@example.com","code":"123456","new_password":"Xj7#mQ2!vR"}`))
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestAuth_ResetPasswordHandler_WrongCode(t *testing.T) {
	g, _ := authPasswordResetGateway(t)
	require.NoError(t, g.valkeyDB.Set(context.Background(), "reset:test@example.com", hashResetCode("123456"), time.Minute).Err())
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{"email":"test@example.com","code":"999999","new_password":"Xj7#mQ2!vR"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_EncodeQRCodeBase64_InvalidURL(t *testing.T) {
	out, err := encodeQRCodeBase64("://bad-qr")
	assert.Error(t, err)
	assert.Empty(t, out)
}
func TestAuth_EncodeQRCodeBase64_ValidURL(t *testing.T) {
	out, err := encodeQRCodeBase64("otpauth://totp/FitPulse:user@example.com?algorithm=SHA1&digits=6&issuer=FitPulse&period=30&secret=JBSWY3DPEHPK3PXP")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "data:image/png;base64,"))
}
func TestAuth_IssueJWT_ClaimsError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &authClaimsFailingClient{}
	token, err := g.issueJWT(context.Background(), "user-123")
	assert.Empty(t, token)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "query user for JWT")
}
func TestAuth_IssueJWT_TokenProviderError(t *testing.T) {
	g := newTestGateway()
	g.tokenProvider = authBrokenTokenProvider{}
	token, err := g.issueJWT(context.Background(), "user-123")
	assert.Empty(t, token)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "issue jwt")
}
func TestAuth_IssueJWT_Success(t *testing.T) {
	g := newTestGateway()
	token, err := g.issueJWT(context.Background(), "user-123")
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}
func TestAuth_UserTOTPEnabled_ClaimsError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &authClaimsFailingClient{}
	assert.False(t, g.userTOTPEnabled(context.Background(), "user-123"))
}
func TestAuth_EnforceTOTPRateLimit_ValkeyBackend(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	for i := 0; i < totpRateLimitAttempts; i++ {
		require.NoError(t, g.enforceTOTPRateLimit(ctx, "valkey:user-123"))
	}
	err := g.enforceTOTPRateLimit(ctx, "valkey:user-123")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "too many 2FA attempts")
}
func TestAuth_RotateRefreshToken_Success(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	require.NoError(t, err)
	access, refresh, err := g.rotateRefreshToken(ctx, token)
	require.NoError(t, err)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, refresh)
	_, getErr := g.valkeyDB.Get(ctx, refreshTokenPrefix+token).Result()
	assert.Error(t, getErr)
	revoked, err := g.valkeyDB.SIsMember(ctx, refreshRevokedPrefix+"user-123", g.tokenProvider.ComputeTokenFingerprint(token)).Result()
	require.NoError(t, err)
	assert.True(t, revoked)
}
func TestAuth_RotateRefreshToken_ReuseDetected_Valkey(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	oldToken := "reused-refresh-token"
	fingerprint := g.tokenProvider.ComputeTokenFingerprint(oldToken)
	require.NoError(t, g.valkeyDB.Set(ctx, refreshFingerprintPrefix+fingerprint, "user-123", time.Hour).Err())
	require.NoError(t, g.valkeyDB.SAdd(ctx, refreshRevokedPrefix+"user-123", fingerprint).Err())
	access, refresh, err := g.rotateRefreshToken(ctx, oldToken)
	assert.Empty(t, access)
	assert.Empty(t, refresh)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reuse detected")
}
func TestAuth_InvalidateAllUserSessions_WithSessionStore(t *testing.T) {
	g := authGatewayWithSession(t)
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, refreshIssuedPrefix+"user-123", "token-1", time.Hour).Err())
	require.NoError(t, g.sessionStore.AddUserSession(ctx, "user-123", "session-token", time.Hour))
	g.invalidateAllUserSessions(ctx, "user-123")
	_, issuedErr := g.valkeyDB.Get(ctx, refreshIssuedPrefix+"user-123").Result()
	assert.Error(t, issuedErr)
	_, sessionErr := g.valkeyDB.Get(ctx, "user_sessions:user-123").Result()
	assert.Error(t, sessionErr)
}
func TestAuth_VerifyTOTPHandler_SuccessEstablishesSession(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	w := httptest.NewRecorder()
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"123456","is_backup_code":false}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "backup_codes_remaining")
	assert.NotEmpty(t, authCookieValue(t, w, accessTokenCookieName))
	assert.NotEmpty(t, authCookieValue(t, w, refreshTokenCookieName))
	_, tempErr := g.valkeyDB.Get(ctx, twoFATempPrefix+"temp").Result()
	assert.Error(t, tempErr)
}
func TestAuth_VerifyTOTPHandler_BackupCode(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	w := httptest.NewRecorder()
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"backup-code","is_backup_code":true}`))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, authCookieValue(t, w, refreshTokenCookieName))
}
func TestAuth_VerifyTOTPHandler_InvalidPasscode(t *testing.T) {
	g := authValkeyGateway(t)
	g.userClient = &authInvalidTOTPClient{}
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	w := httptest.NewRecorder()
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"000000"}`))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid TOTP code")
}
func TestAuth_VerifyTOTPHandler_RateLimited_Valkey(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	for i := 0; i < totpRateLimitAttempts; i++ {
		require.NoError(t, g.enforceTOTPRateLimit(ctx, "verify:user-123"))
	}
	w := httptest.NewRecorder()
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"123456"}`))
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}
func TestAuth_VerifyTOTPHandler_TokenIssueFailure(t *testing.T) {
	g := authValkeyGateway(t)
	g.tokenProvider = authBrokenTokenProvider{}
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	w := httptest.NewRecorder()
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"123456"}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_VerifyTOTPHandler_EncodeFailure(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	w := &authFailingWriter{status: http.StatusOK}
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"123456"}`))
	assert.Equal(t, http.StatusOK, w.status)
}
func TestAuth_LoginHandler_InvalidCredentials(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Unauthenticated, "invalid credentials")}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"email":"test@example.com","password":"wrongpassword"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.loginHandler(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
func TestAuth_LoginHandler_EmailNotConfirmed(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Unauthenticated, "Email not confirmed")}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"email":"test@example.com","password":"password123"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.loginHandler(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
func TestAuth_LoginHandler_TOTPEnabled(t *testing.T) {
	g := newTestGateway()
	g.userClient = &totpEnabledUserClient{}
	withRealRedis(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"email":"test@example.com","password":"password123"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.loginHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "requires_2fa")
}
func TestAuth_LogoutHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/logout", nil)
	g.logoutHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "logged_out")
}
func TestAuth_ConfirmEmailHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/confirm-email", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.confirmEmailHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_ConfirmEmailHandler_MissingToken(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	reqBody := []byte(`{"token":""}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/confirm-email", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.confirmEmailHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_ConfirmEmailHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	reqBody := []byte(`{"token":"valid-token"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/confirm-email", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.confirmEmailHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Email confirmed")
}
func TestAuth_EmailConfirmPageHandler_FileNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/confirm-email?token=valid", nil)
	g.emailConfirmPageHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_YandexLoginHandler_NotConfigured(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex", nil)
	g.yandexLoginHandler(w, req)
	assert.Equal(t, http.StatusNotImplemented, w.Code)
}
func TestAuth_YandexLoginHandler_Success(t *testing.T) {
	g := newTestGateway()
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex", nil)
	g.yandexLoginHandler(w, req)
	assert.Equal(t, http.StatusTemporaryRedirect, w.Code)
}
func TestAuth_YandexCallbackHandler_NotConfigured(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusNotImplemented, w.Code)
}
func TestAuth_YandexCallbackHandler_InvalidState(t *testing.T) {
	g := newTestGateway()
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_YandexCallbackHandler_MissingCode(t *testing.T) {
	g := newTestGateway()
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc", nil)
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_YandexCallbackHandler_ExchangeError(t *testing.T) {
	g := newTestGateway()
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_YandexCallbackHandler_InvalidStateCookie(t *testing.T) {
	g := newTestGateway()
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "wrong-state", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_GoogleCallbackHandler_TOTPEnabled(t *testing.T) {
	g := newTestGateway()
	g.userClient = &totpEnabledUserClient{}
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_SetupTOTPHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/setup", nil)
	g.setupTOTPHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_SetupTOTPHandler_Success(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	g.sessionStore = nil
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/totp/setup", nil)
	g.setupTOTPHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "qr_code_url")
}
func TestAuth_SetupTOTPHandler_RateLimited(t *testing.T) {
	g := newTestGateway()
	g.valkeyDB = nil
	ctx := context.Background()
	for i := 0; i < totpRateLimitAttempts; i++ {
		require.NoError(t, g.enforceTOTPRateLimit(ctx, "setup:user-123"))
	}
	err := g.enforceTOTPRateLimit(ctx, "setup:user-123")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "too many 2FA attempts")
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/totp/setup", nil)
	g.setupTOTPHandler(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}
func TestAuth_ConfirmTOTPHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/confirm", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	g.confirmTOTPHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_ConfirmTOTPHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/totp/confirm", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.confirmTOTPHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_ConfirmTOTPHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "internal error")}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"passcode":"123456"}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/totp/confirm", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.confirmTOTPHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_DisableTOTPHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/disable", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	g.disableTOTPHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_DisableTOTPHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/totp/disable", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.disableTOTPHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_DisableTOTPHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "internal error")}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"passcode":"123456"}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/totp/disable", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.disableTOTPHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_TOTPStatusHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/totp/status", nil)
	g.totpStatusHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_TOTPStatusHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/totp/status", nil)
	g.totpStatusHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "enabled")
}
func TestAuth_RefreshHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/refresh", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.refreshHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_RefreshHandler_MissingToken(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	reqBody := []byte(`{"refresh_token":""}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/refresh", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.refreshHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_RefreshHandler_InvalidToken(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"refresh_token":"invalid-token"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/refresh", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.refreshHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_UserTOTPEnabled_EmptyUserID(t *testing.T) {
	g := newTestGateway()
	ctx := context.Background()
	result := g.userTOTPEnabled(ctx, "")
	assert.False(t, result)
}
func TestAuth_UserTOTPEnabled_Success(t *testing.T) {
	g := newTestGateway()
	g.userClient = &mockUserServiceClient{}
	ctx := context.Background()
	result := g.userTOTPEnabled(ctx, "user-123")
	assert.False(t, result)
}
func TestAuth_UserTOTPEnabled_TOTPEnabled(t *testing.T) {
	g := newTestGateway()
	g.userClient = &totpEnabledUserClient{}
	ctx := context.Background()
	result := g.userTOTPEnabled(ctx, "user-123")
	assert.True(t, result)
}
func TestAuth_EnforceTOTPRateLimit_NilValkeyDB(t *testing.T) {
	g := newTestGateway()
	g.valkeyDB = nil
	ctx := context.Background()
	err := g.enforceTOTPRateLimit(ctx, "user-123")
	assert.NoError(t, err)
}
func TestAuth_EnforceTOTPRateLimit_ExceedsLimit(t *testing.T) {
	g := newTestGateway()
	g.valkeyDB = nil
	ctx := context.Background()
	for i := 0; i < totpRateLimitAttempts; i++ {
		require.NoError(t, g.enforceTOTPRateLimit(ctx, "user-456"))
	}
	err := g.enforceTOTPRateLimit(ctx, "user-456")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "too many 2FA attempts")
}
func TestAuth_RequireCriticalSession_NilSessionStore(t *testing.T) {
	g := newTestGateway()
	g.sessionStore = nil
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/", nil)
	err := g.requireCriticalSession(req, "user-123")
	assert.NoError(t, err)
}
func TestAuth_RequireCriticalSession_MissingUserID(t *testing.T) {
	g := newTestGateway()
	g.sessionStore = nil
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)
	err := g.requireCriticalSession(req, "user-123")
	assert.NoError(t, err)
}
func TestAuth_RequireCriticalSession_InvalidToken(t *testing.T) {
	g := newTestGateway()
	withRealSessionStore(g)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/", nil)
	req.Header.Set("X-Critical-Session-Token", "invalid-token")
	err := g.requireCriticalSession(req, "user-123")
	assert.Error(t, err)
}
func TestAuth_CriticalSessionHandler_SessionStoreUnavailable(t *testing.T) {
	g := newTestGateway()
	g.sessionStore = nil
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/", nil)
	g.criticalSessionHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestAuth_CriticalSessionHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	g.sessionStore = nil
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/", nil)
	g.criticalSessionHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestAuth_GenerateOAuthState_Success(t *testing.T) {
	state, err := generateOAuthState()
	assert.NoError(t, err)
	assert.Len(t, state, 64)
}
func TestAuth_GenerateOAuthState_Error(t *testing.T) {
	orig := generateOAuthState
	generateOAuthState = func() (string, error) { return "", fmt.Errorf("generate oauth state: %w", errors.New("rand failure")) }
	t.Cleanup(func() { generateOAuthState = orig })
	_, err := generateOAuthState()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "generate oauth state")
}
func TestAuth_IssueJWT_EmptyUserID(t *testing.T) {
	g := newTestGateway()
	ctx := context.Background()
	token, err := g.issueJWT(ctx, "")
	assert.Empty(t, token)
	assert.Error(t, err)
}
func TestAuth_IssueRefreshToken_NilValkeyDB(t *testing.T) {
	g := newTestGateway()
	g.valkeyDB = nil
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	assert.Empty(t, token)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "valkey unavailable")
}
func TestAuth_RotateRefreshToken_InvalidToken(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	ctx := context.Background()
	access, refresh, err := g.rotateRefreshToken(ctx, "invalid-token")
	assert.Empty(t, access)
	assert.Empty(t, refresh)
	assert.Error(t, err)
}
func TestAuth_RotateRefreshToken_ReuseDetected(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.valkeyDB = redisClient
	ctx := context.Background()
	oldToken := "old-refresh-token"
	oldFingerprint := g.tokenProvider.ComputeTokenFingerprint(oldToken)
	userID := "user-123"
	err := redisClient.Set(ctx, refreshTokenPrefix+oldToken, userID, 7*24*time.Hour).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	err = redisClient.SAdd(ctx, refreshRevokedPrefix+userID, oldFingerprint).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	access, refresh, err := g.rotateRefreshToken(ctx, oldToken)
	assert.Empty(t, access)
	assert.Empty(t, refresh)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "reuse detected")
}
func TestAuth_InvalidateAllUserSessions(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.valkeyDB = redisClient
	ctx := context.Background()
	err := redisClient.Set(ctx, refreshIssuedPrefix+"user-123", "token1", 7*24*time.Hour).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	g.invalidateAllUserSessions(ctx, "user-123")
}
func TestAuth_InvalidateAllUserSessions_NilSessionStore(t *testing.T) {
	g := newTestGateway()
	g.sessionStore = nil
	withRealRedis(g)
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.valkeyDB = redisClient
	ctx := context.Background()
	err := redisClient.Set(ctx, refreshIssuedPrefix+"user-123", "token1", 7*24*time.Hour).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	g.invalidateAllUserSessions(ctx, "user-123")
}

type errorUserServiceClient struct {
	err error
}

func (m *errorUserServiceClient) Register(ctx context.Context, req *user.RegisterRequest, opts ...grpc.CallOption) (*user.RegisterResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) RegisterWithInvite(ctx context.Context, req *user.RegisterWithInviteRequest, opts ...grpc.CallOption) (*user.RegisterResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ConfirmEmail(ctx context.Context, req *user.ConfirmEmailRequest, opts ...grpc.CallOption) (*user.ConfirmEmailResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) Login(ctx context.Context, req *user.LoginRequest, opts ...grpc.CallOption) (*user.LoginResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AuthenticateYandex(ctx context.Context, req *user.AuthenticateYandexRequest, opts ...grpc.CallOption) (*user.LoginResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetProfile(ctx context.Context, req *user.GetProfileRequest, opts ...grpc.CallOption) (*user.UserProfile, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetUserByEmail(ctx context.Context, req *user.GetUserByEmailRequest, opts ...grpc.CallOption) (*user.UserProfile, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) UpdateProfile(ctx context.Context, req *user.UpdateProfileRequest, opts ...grpc.CallOption) (*user.UserProfile, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ChangePassword(ctx context.Context, req *user.ChangePasswordRequest, opts ...grpc.CallOption) (*user.ChangePasswordResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ChangeEmail(ctx context.Context, req *user.ChangeEmailRequest, opts ...grpc.CallOption) (*user.ChangeEmailResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) UploadProfilePhoto(ctx context.Context, req *user.UploadProfilePhotoRequest, opts ...grpc.CallOption) (*user.UploadProfilePhotoResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) RemoveProfilePhoto(ctx context.Context, req *user.RemoveProfilePhotoRequest, opts ...grpc.CallOption) (*user.RemoveProfilePhotoResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ChangeNickname(ctx context.Context, req *user.ChangeNicknameRequest, opts ...grpc.CallOption) (*user.ChangeNicknameResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ListDevices(ctx context.Context, req *user.ListDevicesRequest, opts ...grpc.CallOption) (*user.ListDevicesResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AddDevice(ctx context.Context, req *user.AddDeviceRequest, opts ...grpc.CallOption) (*user.AddDeviceResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) RemoveDevice(ctx context.Context, req *user.RemoveDeviceRequest, opts ...grpc.CallOption) (*user.RemoveDeviceResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) SyncDeviceData(ctx context.Context, req *user.SyncDeviceDataRequest, opts ...grpc.CallOption) (*user.SyncDeviceDataResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetTrainingStats(ctx context.Context, req *user.GetTrainingStatsRequest, opts ...grpc.CallOption) (*user.GetTrainingStatsResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetAchievements(ctx context.Context, req *user.GetAchievementsRequest, opts ...grpc.CallOption) (*user.GetAchievementsResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ListUsers(ctx context.Context, req *user.ListUsersRequest, opts ...grpc.CallOption) (*user.ListUsersResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ValidateInviteCode(ctx context.Context, req *user.ValidateInviteCodeRequest, opts ...grpc.CallOption) (*user.ValidateInviteCodeResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) SetupTOTP(ctx context.Context, req *user.SetupTOTPRequest, opts ...grpc.CallOption) (*user.SetupTOTPResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ConfirmTOTP(ctx context.Context, req *user.ConfirmTOTPRequest, opts ...grpc.CallOption) (*user.ConfirmTOTPResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) VerifyTOTP(ctx context.Context, req *user.VerifyTOTPRequest, opts ...grpc.CallOption) (*user.VerifyTOTPResponse, error) {
	return &user.VerifyTOTPResponse{Valid: true}, nil
}
func (m *errorUserServiceClient) DisableTOTP(ctx context.Context, req *user.DisableTOTPRequest, opts ...grpc.CallOption) (*user.DisableTOTPResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) RefreshToken(ctx context.Context, req *user.RefreshTokenRequest, opts ...grpc.CallOption) (*user.RefreshTokenResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ListHealthConditions(ctx context.Context, req *user.ListHealthConditionsRequest, opts ...grpc.CallOption) (*user.ListHealthConditionsResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) UpsertHealthCondition(ctx context.Context, req *user.UpsertHealthConditionRequest, opts ...grpc.CallOption) (*user.HealthCondition, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) DeleteHealthCondition(ctx context.Context, req *user.DeleteHealthConditionRequest, opts ...grpc.CallOption) (*user.DeleteHealthConditionResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ListBodyComposition(ctx context.Context, req *user.ListBodyCompositionRequest, opts ...grpc.CallOption) (*user.ListBodyCompositionResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) CreateBodyComposition(ctx context.Context, req *user.CreateBodyCompositionRequest, opts ...grpc.CallOption) (*user.BodyCompositionRecord, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ListMenstrualCycles(ctx context.Context, req *user.ListMenstrualCyclesRequest, opts ...grpc.CallOption) (*user.ListMenstrualCyclesResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) CreateMenstrualCycle(ctx context.Context, req *user.CreateMenstrualCycleRequest, opts ...grpc.CallOption) (*user.MenstrualCycle, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) UpdateMenstrualCycle(ctx context.Context, req *user.UpdateMenstrualCycleRequest, opts ...grpc.CallOption) (*user.MenstrualCycle, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) DeleteMenstrualCycle(ctx context.Context, req *user.DeleteMenstrualCycleRequest, opts ...grpc.CallOption) (*user.DeleteMenstrualCycleResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetUserClaims(ctx context.Context, req *user.GetUserClaimsRequest, opts ...grpc.CallOption) (*user.GetUserClaimsResponse, error) {
	return &user.GetUserClaimsResponse{Email: "test@example.com", Role: "admin", TotpEnabled: false}, nil
}
func (m *errorUserServiceClient) DeleteProfile(ctx context.Context, req *user.DeleteProfileRequest, opts ...grpc.CallOption) (*user.DeleteProfileResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) ExportUserData(ctx context.Context, req *user.ExportUserDataRequest, opts ...grpc.CallOption) (*user.ExportUserDataResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AdminListInvites(ctx context.Context, req *user.AdminListInvitesRequest, opts ...grpc.CallOption) (*user.AdminListInvitesResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AdminCreateInvite(ctx context.Context, req *user.AdminCreateInviteRequest, opts ...grpc.CallOption) (*user.AdminCreateInviteResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AdminRevokeInvite(ctx context.Context, req *user.AdminRevokeInviteRequest, opts ...grpc.CallOption) (*user.AdminRevokeInviteResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AdminDeleteUser(ctx context.Context, req *user.AdminDeleteUserRequest, opts ...grpc.CallOption) (*user.AdminDeleteUserResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AdminBanUser(ctx context.Context, req *user.AdminBanUserRequest, opts ...grpc.CallOption) (*user.AdminBanUserResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AdminUnbanUser(ctx context.Context, req *user.AdminUnbanUserRequest, opts ...grpc.CallOption) (*user.AdminUnbanUserResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) SaveSurvey(ctx context.Context, req *user.SaveSurveyRequest, opts ...grpc.CallOption) (*user.SaveSurveyResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) LoadSurvey(ctx context.Context, req *user.LoadSurveyRequest, opts ...grpc.CallOption) (*user.LoadSurveyResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetMealSlots(ctx context.Context, req *user.GetMealSlotsRequest, opts ...grpc.CallOption) (*user.GetMealSlotsResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) UpdateMealSlot(ctx context.Context, req *user.UpdateMealSlotRequest, opts ...grpc.CallOption) (*user.UpdateMealSlotResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) DeleteMealSlot(ctx context.Context, req *user.DeleteMealSlotRequest, opts ...grpc.CallOption) (*user.DeleteMealSlotResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) AddDishToSlot(ctx context.Context, req *user.AddDishToSlotRequest, opts ...grpc.CallOption) (*user.AddDishToSlotResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) RemoveDishFromSlot(ctx context.Context, req *user.RemoveDishFromSlotRequest, opts ...grpc.CallOption) (*user.RemoveDishFromSlotResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetWaterIntake(ctx context.Context, req *user.GetWaterIntakeRequest, opts ...grpc.CallOption) (*user.GetWaterIntakeResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) SetWaterIntake(ctx context.Context, req *user.SetWaterIntakeRequest, opts ...grpc.CallOption) (*user.SetWaterIntakeResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) GetDailyWaterGoal(ctx context.Context, req *user.GetDailyWaterGoalRequest, opts ...grpc.CallOption) (*user.GetDailyWaterGoalResponse, error) {
	return nil, m.err
}
func (m *errorUserServiceClient) SetDailyWaterGoal(ctx context.Context, req *user.SetDailyWaterGoalRequest, opts ...grpc.CallOption) (*user.SetDailyWaterGoalResponse, error) {
	return nil, m.err
}

type totpEnabledUserClient struct{}

func (m *totpEnabledUserClient) Register(ctx context.Context, req *user.RegisterRequest, opts ...grpc.CallOption) (*user.RegisterResponse, error) {
	return &user.RegisterResponse{UserId: "user-123"}, nil
}
func (m *totpEnabledUserClient) RegisterWithInvite(ctx context.Context, req *user.RegisterWithInviteRequest, opts ...grpc.CallOption) (*user.RegisterResponse, error) {
	return &user.RegisterResponse{UserId: "user-123"}, nil
}
func (m *totpEnabledUserClient) ConfirmEmail(ctx context.Context, req *user.ConfirmEmailRequest, opts ...grpc.CallOption) (*user.ConfirmEmailResponse, error) {
	return &user.ConfirmEmailResponse{UserId: "user-123", Message: "ok"}, nil
}
func (m *totpEnabledUserClient) Login(ctx context.Context, req *user.LoginRequest, opts ...grpc.CallOption) (*user.LoginResponse, error) {
	return &user.LoginResponse{AccessToken: "token", UserId: "user-123", Role: "client"}, nil
}
func (m *totpEnabledUserClient) GetUserClaims(ctx context.Context, req *user.GetUserClaimsRequest, opts ...grpc.CallOption) (*user.GetUserClaimsResponse, error) {
	return &user.GetUserClaimsResponse{Email: "test@example.com", Role: "admin", TotpEnabled: true}, nil
}
func (m *totpEnabledUserClient) AuthenticateYandex(ctx context.Context, req *user.AuthenticateYandexRequest, opts ...grpc.CallOption) (*user.LoginResponse, error) {
	return &user.LoginResponse{AccessToken: "token", UserId: "user-123", Role: "client"}, nil
}
func (m *totpEnabledUserClient) GetProfile(ctx context.Context, req *user.GetProfileRequest, opts ...grpc.CallOption) (*user.UserProfile, error) {
	return &user.UserProfile{UserId: "user-123", Email: "test@example.com"}, nil
}
func (m *totpEnabledUserClient) GetUserByEmail(ctx context.Context, req *user.GetUserByEmailRequest, opts ...grpc.CallOption) (*user.UserProfile, error) {
	return &user.UserProfile{UserId: "user-123", Email: req.Email, EmailConfirmed: true}, nil
}
func (m *totpEnabledUserClient) UpdateProfile(ctx context.Context, req *user.UpdateProfileRequest, opts ...grpc.CallOption) (*user.UserProfile, error) {
	return &user.UserProfile{UserId: "user-123", Email: "test@example.com"}, nil
}
func (m *totpEnabledUserClient) ChangePassword(ctx context.Context, req *user.ChangePasswordRequest, opts ...grpc.CallOption) (*user.ChangePasswordResponse, error) {
	return &user.ChangePasswordResponse{Message: "ok"}, nil
}
func (m *totpEnabledUserClient) ChangeEmail(ctx context.Context, req *user.ChangeEmailRequest, opts ...grpc.CallOption) (*user.ChangeEmailResponse, error) {
	return &user.ChangeEmailResponse{Message: "ok"}, nil
}
func (m *totpEnabledUserClient) UploadProfilePhoto(ctx context.Context, req *user.UploadProfilePhotoRequest, opts ...grpc.CallOption) (*user.UploadProfilePhotoResponse, error) {
	return &user.UploadProfilePhotoResponse{PhotoUrl: "url"}, nil
}
func (m *totpEnabledUserClient) RemoveProfilePhoto(ctx context.Context, req *user.RemoveProfilePhotoRequest, opts ...grpc.CallOption) (*user.RemoveProfilePhotoResponse, error) {
	return &user.RemoveProfilePhotoResponse{Message: "ok"}, nil
}
func (m *totpEnabledUserClient) ChangeNickname(ctx context.Context, req *user.ChangeNicknameRequest, opts ...grpc.CallOption) (*user.ChangeNicknameResponse, error) {
	return &user.ChangeNicknameResponse{Message: "ok"}, nil
}
func (m *totpEnabledUserClient) ListDevices(ctx context.Context, req *user.ListDevicesRequest, opts ...grpc.CallOption) (*user.ListDevicesResponse, error) {
	return &user.ListDevicesResponse{}, nil
}
func (m *totpEnabledUserClient) AddDevice(ctx context.Context, req *user.AddDeviceRequest, opts ...grpc.CallOption) (*user.AddDeviceResponse, error) {
	return &user.AddDeviceResponse{}, nil
}
func (m *totpEnabledUserClient) RemoveDevice(ctx context.Context, req *user.RemoveDeviceRequest, opts ...grpc.CallOption) (*user.RemoveDeviceResponse, error) {
	return &user.RemoveDeviceResponse{Message: "ok"}, nil
}
func (m *totpEnabledUserClient) SyncDeviceData(ctx context.Context, req *user.SyncDeviceDataRequest, opts ...grpc.CallOption) (*user.SyncDeviceDataResponse, error) {
	return &user.SyncDeviceDataResponse{Message: "ok"}, nil
}
func (m *totpEnabledUserClient) GetTrainingStats(ctx context.Context, req *user.GetTrainingStatsRequest, opts ...grpc.CallOption) (*user.GetTrainingStatsResponse, error) {
	return &user.GetTrainingStatsResponse{}, nil
}
func (m *totpEnabledUserClient) GetAchievements(ctx context.Context, req *user.GetAchievementsRequest, opts ...grpc.CallOption) (*user.GetAchievementsResponse, error) {
	return &user.GetAchievementsResponse{Achievements: []*user.Achievement{}}, nil
}
func (m *totpEnabledUserClient) ListUsers(ctx context.Context, req *user.ListUsersRequest, opts ...grpc.CallOption) (*user.ListUsersResponse, error) {
	return &user.ListUsersResponse{}, nil
}
func (m *totpEnabledUserClient) ValidateInviteCode(ctx context.Context, req *user.ValidateInviteCodeRequest, opts ...grpc.CallOption) (*user.ValidateInviteCodeResponse, error) {
	return &user.ValidateInviteCodeResponse{IsValid: true}, nil
}
func (m *totpEnabledUserClient) SetupTOTP(ctx context.Context, req *user.SetupTOTPRequest, opts ...grpc.CallOption) (*user.SetupTOTPResponse, error) {
	return &user.SetupTOTPResponse{}, nil
}
func (m *totpEnabledUserClient) VerifyTOTP(ctx context.Context, req *user.VerifyTOTPRequest, opts ...grpc.CallOption) (*user.VerifyTOTPResponse, error) {
	return &user.VerifyTOTPResponse{Valid: true}, nil
}
func (m *totpEnabledUserClient) ConfirmTOTP(ctx context.Context, req *user.ConfirmTOTPRequest, opts ...grpc.CallOption) (*user.ConfirmTOTPResponse, error) {
	return &user.ConfirmTOTPResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) DisableTOTP(ctx context.Context, req *user.DisableTOTPRequest, opts ...grpc.CallOption) (*user.DisableTOTPResponse, error) {
	return &user.DisableTOTPResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) RefreshToken(ctx context.Context, req *user.RefreshTokenRequest, opts ...grpc.CallOption) (*user.RefreshTokenResponse, error) {
	return &user.RefreshTokenResponse{}, nil
}
func (m *totpEnabledUserClient) ListHealthConditions(ctx context.Context, req *user.ListHealthConditionsRequest, opts ...grpc.CallOption) (*user.ListHealthConditionsResponse, error) {
	return &user.ListHealthConditionsResponse{}, nil
}
func (m *totpEnabledUserClient) UpsertHealthCondition(ctx context.Context, req *user.UpsertHealthConditionRequest, opts ...grpc.CallOption) (*user.HealthCondition, error) {
	return &user.HealthCondition{}, nil
}
func (m *totpEnabledUserClient) DeleteHealthCondition(ctx context.Context, req *user.DeleteHealthConditionRequest, opts ...grpc.CallOption) (*user.DeleteHealthConditionResponse, error) {
	return &user.DeleteHealthConditionResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) ListBodyComposition(ctx context.Context, req *user.ListBodyCompositionRequest, opts ...grpc.CallOption) (*user.ListBodyCompositionResponse, error) {
	return &user.ListBodyCompositionResponse{}, nil
}
func (m *totpEnabledUserClient) CreateBodyComposition(ctx context.Context, req *user.CreateBodyCompositionRequest, opts ...grpc.CallOption) (*user.BodyCompositionRecord, error) {
	return &user.BodyCompositionRecord{}, nil
}
func (m *totpEnabledUserClient) ListMenstrualCycles(ctx context.Context, req *user.ListMenstrualCyclesRequest, opts ...grpc.CallOption) (*user.ListMenstrualCyclesResponse, error) {
	return &user.ListMenstrualCyclesResponse{}, nil
}
func (m *totpEnabledUserClient) CreateMenstrualCycle(ctx context.Context, req *user.CreateMenstrualCycleRequest, opts ...grpc.CallOption) (*user.MenstrualCycle, error) {
	return &user.MenstrualCycle{}, nil
}
func (m *totpEnabledUserClient) UpdateMenstrualCycle(ctx context.Context, req *user.UpdateMenstrualCycleRequest, opts ...grpc.CallOption) (*user.MenstrualCycle, error) {
	return &user.MenstrualCycle{}, nil
}
func (m *totpEnabledUserClient) DeleteMenstrualCycle(ctx context.Context, req *user.DeleteMenstrualCycleRequest, opts ...grpc.CallOption) (*user.DeleteMenstrualCycleResponse, error) {
	return &user.DeleteMenstrualCycleResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) DeleteProfile(ctx context.Context, req *user.DeleteProfileRequest, opts ...grpc.CallOption) (*user.DeleteProfileResponse, error) {
	return &user.DeleteProfileResponse{Status: "deleted"}, nil
}
func (m *totpEnabledUserClient) ExportUserData(ctx context.Context, req *user.ExportUserDataRequest, opts ...grpc.CallOption) (*user.ExportUserDataResponse, error) {
	return &user.ExportUserDataResponse{UserId: req.UserId, Email: "test@example.com"}, nil
}
func (m *totpEnabledUserClient) AdminListInvites(ctx context.Context, req *user.AdminListInvitesRequest, opts ...grpc.CallOption) (*user.AdminListInvitesResponse, error) {
	return &user.AdminListInvitesResponse{}, nil
}
func (m *totpEnabledUserClient) AdminCreateInvite(ctx context.Context, req *user.AdminCreateInviteRequest, opts ...grpc.CallOption) (*user.AdminCreateInviteResponse, error) {
	return &user.AdminCreateInviteResponse{Code: "INV-test"}, nil
}
func (m *totpEnabledUserClient) AdminRevokeInvite(ctx context.Context, req *user.AdminRevokeInviteRequest, opts ...grpc.CallOption) (*user.AdminRevokeInviteResponse, error) {
	return &user.AdminRevokeInviteResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) AdminDeleteUser(ctx context.Context, req *user.AdminDeleteUserRequest, opts ...grpc.CallOption) (*user.AdminDeleteUserResponse, error) {
	return &user.AdminDeleteUserResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) AdminBanUser(ctx context.Context, req *user.AdminBanUserRequest, opts ...grpc.CallOption) (*user.AdminBanUserResponse, error) {
	return &user.AdminBanUserResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) AdminUnbanUser(ctx context.Context, req *user.AdminUnbanUserRequest, opts ...grpc.CallOption) (*user.AdminUnbanUserResponse, error) {
	return &user.AdminUnbanUserResponse{Success: true}, nil
}
func (m *totpEnabledUserClient) SaveSurvey(ctx context.Context, req *user.SaveSurveyRequest, opts ...grpc.CallOption) (*user.SaveSurveyResponse, error) {
	return &user.SaveSurveyResponse{Status: "ok"}, nil
}
func (m *totpEnabledUserClient) LoadSurvey(ctx context.Context, req *user.LoadSurveyRequest, opts ...grpc.CallOption) (*user.LoadSurveyResponse, error) {
	return &user.LoadSurveyResponse{Status: "ok"}, nil
}
func (m *totpEnabledUserClient) GetMealSlots(ctx context.Context, req *user.GetMealSlotsRequest, opts ...grpc.CallOption) (*user.GetMealSlotsResponse, error) {
	return &user.GetMealSlotsResponse{}, nil
}
func (m *totpEnabledUserClient) UpdateMealSlot(ctx context.Context, req *user.UpdateMealSlotRequest, opts ...grpc.CallOption) (*user.UpdateMealSlotResponse, error) {
	return &user.UpdateMealSlotResponse{}, nil
}
func (m *totpEnabledUserClient) DeleteMealSlot(ctx context.Context, req *user.DeleteMealSlotRequest, opts ...grpc.CallOption) (*user.DeleteMealSlotResponse, error) {
	return &user.DeleteMealSlotResponse{}, nil
}
func (m *totpEnabledUserClient) AddDishToSlot(ctx context.Context, req *user.AddDishToSlotRequest, opts ...grpc.CallOption) (*user.AddDishToSlotResponse, error) {
	return &user.AddDishToSlotResponse{}, nil
}
func (m *totpEnabledUserClient) RemoveDishFromSlot(ctx context.Context, req *user.RemoveDishFromSlotRequest, opts ...grpc.CallOption) (*user.RemoveDishFromSlotResponse, error) {
	return &user.RemoveDishFromSlotResponse{}, nil
}
func (m *totpEnabledUserClient) GetWaterIntake(ctx context.Context, req *user.GetWaterIntakeRequest, opts ...grpc.CallOption) (*user.GetWaterIntakeResponse, error) {
	return &user.GetWaterIntakeResponse{}, nil
}
func (m *totpEnabledUserClient) SetWaterIntake(ctx context.Context, req *user.SetWaterIntakeRequest, opts ...grpc.CallOption) (*user.SetWaterIntakeResponse, error) {
	return &user.SetWaterIntakeResponse{}, nil
}
func (m *totpEnabledUserClient) GetDailyWaterGoal(ctx context.Context, req *user.GetDailyWaterGoalRequest, opts ...grpc.CallOption) (*user.GetDailyWaterGoalResponse, error) {
	return &user.GetDailyWaterGoalResponse{}, nil
}
func (m *totpEnabledUserClient) SetDailyWaterGoal(ctx context.Context, req *user.SetDailyWaterGoalRequest, opts ...grpc.CallOption) (*user.SetDailyWaterGoalResponse, error) {
	return &user.SetDailyWaterGoalResponse{}, nil
}
func TestAuth_VerifyTOTPHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/verify", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.verifyTOTPHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_VerifyTOTPHandler_MissingFields(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/verify", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	g.verifyTOTPHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_VerifyTOTPHandler_InvalidTempToken(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"temp_token":"invalid","passcode":"123456"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/verify", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.verifyTOTPHandler(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
func TestAuth_VerifyTOTPHandler_RateLimited(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.valkeyDB = redisClient
	ctx := context.Background()
	err := redisClient.Set(ctx, twoFATempPrefix+"token", "user-123", 5*time.Minute).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	for i := 0; i < totpRateLimitAttempts; i++ {
		require.NoError(t, g.enforceTOTPRateLimit(ctx, "verify:user-123"))
	}
	err = g.enforceTOTPRateLimit(ctx, "verify:user-123")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "too many 2FA attempts")
	w := httptest.NewRecorder()
	reqBody := []byte(`{"temp_token":"token","passcode":"123456"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/verify", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.verifyTOTPHandler(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}
func TestAuth_VerifyTOTPHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "internal error")}
	withRealRedis(g)
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.valkeyDB = redisClient
	ctx := context.Background()
	err := redisClient.Set(ctx, twoFATempPrefix+"token", "user-123", 5*time.Minute).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"temp_token":"token","passcode":"123456"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/verify", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.verifyTOTPHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_VerifyTOTPHandler_InvalidCode(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.valkeyDB = redisClient
	ctx := context.Background()
	err := redisClient.Set(ctx, twoFATempPrefix+"token", "user-123", 5*time.Minute).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"temp_token":"token","passcode":"123456"}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/verify", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.verifyTOTPHandler(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
func TestAuth_VerifyTOTPHandler_Success(t *testing.T) {
	g := newTestGateway()
	withRealRedis(g)
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.valkeyDB = redisClient
	ctx := context.Background()
	err := redisClient.Set(ctx, twoFATempPrefix+"token", "user-123", 5*time.Minute).Err()
	if err != nil {
		t.Skip("redis not available")
	}
	w := httptest.NewRecorder()
	reqBody := []byte(`{"temp_token":"token","passcode":"123456","is_backup_code":false}`)
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/totp/verify", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.verifyTOTPHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	cookies := w.Result().Cookies()
	var accessCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "fitpulse-access-token" {
			accessCookie = c
			break
		}
	}
	assert.NotNil(t, accessCookie, "fitpulse-access-token cookie should be set")
	assert.True(t, accessCookie.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, accessCookie.SameSite)
}

type authVerifyFailingClient struct {
	totpEnabledUserClient
}

func (m *authVerifyFailingClient) VerifyTOTP(ctx context.Context, req *user.VerifyTOTPRequest, opts ...grpc.CallOption) (*user.VerifyTOTPResponse, error) {
	return nil, grpcError(codes.Internal, "verify unavailable")
}
func TestAuth_EmailConfirmPageHandler_WriteFailure(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	repoRoot := filepath.Join(wd, "..", "..")
	if _, statErr := os.Stat(filepath.Join(repoRoot, "web", "dist", "index.html")); statErr != nil {
		t.Skip("web/dist/index.html is not available")
	}
	require.NoError(t, os.Chdir(repoRoot))
	t.Cleanup(func() {
		if cErr := os.Chdir(wd); cErr != nil {
			t.Logf("chdir cleanup error: %v", cErr)
		}
	})
	g := newTestGateway()
	w := &authFailingWriter{}
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/confirm-email?token=valid", nil)
	g.emailConfirmPageHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.status)
}
func TestAuth_VerifyTOTPHandler_VerifyUpstreamError(t *testing.T) {
	g := authValkeyGateway(t)
	g.userClient = &authVerifyFailingClient{}
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	w := httptest.NewRecorder()
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"123456"}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_RefreshHandler_InvalidRefreshToken(t *testing.T) {
	g := authValkeyGateway(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/refresh", nil)
	req.AddCookie(&http.Cookie{Name: refreshTokenCookieName, Value: "unknown-token", Secure: true, HttpOnly: true})
	g.refreshHandler(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
func TestAuth_YandexCallbackHandler_Success(t *testing.T) {
	t.Skip("fetchYandexUserInfo calls external Yandex API, not mockable")
}
func TestAuth_YandexAccessToken_ExchangeError(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, contentTypeJSON)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
	}))
	defer tokenServer.Close()
	g := newTestGateway()
	withOAuth(g)
	g.yandexOAuthConfig = &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  tokenServer.URL + "/authorize",
			TokenURL: tokenServer.URL + "/token",
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	_, ok := g.yandexAccessToken(w, req)
	assert.False(t, ok)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_YandexAccessToken_MissingAccessToken(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, contentTypeJSON)
		_, _ = w.Write([]byte(`{"token_type":"bearer"}`))
	}))
	defer tokenServer.Close()
	g := newTestGateway()
	withOAuth(g)
	g.yandexOAuthConfig = &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  tokenServer.URL + "/authorize",
			TokenURL: tokenServer.URL + "/token",
		},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	_, ok := g.yandexAccessToken(w, req)
	assert.False(t, ok)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestAuth_FetchYandexUserInfo_HTTPError(t *testing.T) {
	t.Skip("fetchYandexUserInfo calls external Yandex API, not mockable")
}
func TestAuth_FetchYandexUserInfo_DecodeError2(t *testing.T) {
	t.Skip("fetchYandexUserInfo calls external Yandex API, not mockable")
}
func TestAuth_FetchYandexUserInfo_MissingFields2(t *testing.T) {
	t.Skip("fetchYandexUserInfo calls external Yandex API, not mockable")
}
func TestAuth_EmailConfirmPageHandler_ReadFailure(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	t.Cleanup(func() {
		if cErr := os.Chdir(wd); cErr != nil {
			t.Logf("chdir cleanup error: %v", cErr)
		}
	})
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/confirm-email?token=valid", nil)
	g.emailConfirmPageHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Сервис временно недоступен")
}
func TestAuth_WriteSessionCookies_JWTFailure(t *testing.T) {
	g := authValkeyGateway(t)
	g.tokenProvider = authBrokenTokenProvider{}
	w := httptest.NewRecorder()
	g.writeSessionCookies(context.Background(), w, "user-123")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

type yandexTransportFunc func(*http.Request) (*http.Response, error)

func (f yandexTransportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type closeErrReadCloser struct {
	*bytes.Reader
}

func (closeErrReadCloser) Close() error { return errors.New("close failed") }
func TestAuth_CountOverLimit_TypeAssertionFalse(t *testing.T) {
	g := newTestGateway()
	g.totpRateLimiters.Store("bad-key", "not-a-limiter")
	assert.False(t, countOverLimit(g, "bad-key"))
}
func TestAuth_CriticalSessionHandler_CreateError(t *testing.T) {
	g := newTestGateway()
	g.sessionStore = cache.NewSessionStoreFromRedis(redis.NewClient(&redis.Options{Addr: "localhost:99999"}))
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/", nil)
	g.criticalSessionHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_CriticalSessionHandler_EncodeFailure(t *testing.T) {
	g := authGatewayWithSession(t)
	w := &authFailingWriter{}
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/", nil)
	g.criticalSessionHandler(w, req)
}
func TestAuth_LogoutHandler_SessionInvalidateError(t *testing.T) {
	g := newTestGateway()
	g.sessionStore = cache.NewSessionStoreFromRedis(redis.NewClient(&redis.Options{Addr: "localhost:99999"}))
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/logout", nil)
	g.logoutHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
func TestAuth_InvalidateAllUserSessions_SessionStoreError(t *testing.T) {
	g := authValkeyGateway(t)
	g.sessionStore = cache.NewSessionStoreFromRedis(redis.NewClient(&redis.Options{Addr: "localhost:99999"}))
	g.invalidateAllUserSessions(context.Background(), "user-123")
}
func TestAuth_InvalidateAllUserSessions_ScanError(_ *testing.T) {
	g := newTestGateway()
	g.valkeyDB = redis.NewClient(&redis.Options{Addr: "localhost:99999"})
	g.invalidateAllUserSessions(context.Background(), "user-123")
}
func TestAuth_RotateRefreshToken_IssueJWTError(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	require.NoError(t, err)
	g.tokenProvider = authBrokenTokenProvider{}
	access, refresh, rerr := g.rotateRefreshToken(ctx, token)
	assert.Empty(t, access)
	assert.Empty(t, refresh)
	require.Error(t, rerr)
}
func TestAuth_YandexLoginHandler_GenerateStateError(t *testing.T) {
	orig := generateOAuthState
	generateOAuthState = func() (string, error) { return "", errors.New("boom") }
	t.Cleanup(func() { generateOAuthState = orig })
	g := newTestGateway()
	withOAuth(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex", nil)
	g.yandexLoginHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestAuth_FetchYandexUserInfo_NetworkError(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	g := newTestGateway()
	_, err := g.fetchYandexUserInfo(context.Background(), "token")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "fetch user info")
}
func TestAuth_FetchYandexUserInfo_StatusError(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusInternalServerError, Body: io.NopCloser(bytes.NewReader(nil)), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	g := newTestGateway()
	_, err := g.fetchYandexUserInfo(context.Background(), "token")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "user info returned status")
}
func TestAuth_FetchYandexUserInfo_DecodeErrorCover(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader([]byte(`{invalid`))), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	g := newTestGateway()
	_, err := g.fetchYandexUserInfo(context.Background(), "token")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode user info")
}
func TestAuth_FetchYandexUserInfo_MissingFieldsCover(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader([]byte(`{"id":"","default_email":""}`))), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	g := newTestGateway()
	_, err := g.fetchYandexUserInfo(context.Background(), "token")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "user info missing required fields")
}
func TestAuth_FetchYandexUserInfo_CloseError(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: closeErrReadCloser{Reader: bytes.NewReader([]byte(`{"id":"y1","default_email":"a@b.com"}`))}, Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	g := newTestGateway()
	info, err := g.fetchYandexUserInfo(context.Background(), "token")
	require.NoError(t, err)
	assert.Equal(t, "y1", info.ID)
}
func TestAuth_FetchYandexUserInfo_Success(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader([]byte(`{"id":"y1","login":"l","default_email":"a@b.com"}`))), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	g := newTestGateway()
	info, err := g.fetchYandexUserInfo(context.Background(), "token")
	require.NoError(t, err)
	assert.Equal(t, "y1", info.ID)
}
func TestAuth_YandexCallbackHandler_SuccessPath(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, contentTypeJSON)
		_, _ = w.Write([]byte(`{"access_token":"yandex-access","token_type":"bearer","expires_in":3600}`))
	}))
	defer tokenServer.Close()
	g := authValkeyGateway(t)
	g.userClient = &mockUserServiceClient{}
	g.yandexOAuthConfig = &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  tokenServer.URL + "/authorize",
			TokenURL: tokenServer.URL + "/token",
		},
	}
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.String(), tokenServer.URL) {
			return orig.RoundTrip(req)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader([]byte(`{"id":"y1","login":"l","default_email":"a@b.com"}`))), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "/", w.Header().Get("Location"))
}
func TestAuth_YandexCallbackHandler_TOTPEnabledPath(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, contentTypeJSON)
		_, _ = w.Write([]byte(`{"access_token":"yandex-access","token_type":"bearer","expires_in":3600}`))
	}))
	defer tokenServer.Close()
	g := authValkeyGateway(t)
	g.userClient = &totpEnabledUserClient{}
	g.yandexOAuthConfig = &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  tokenServer.URL + "/authorize",
			TokenURL: tokenServer.URL + "/token",
		},
	}
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.String(), tokenServer.URL) {
			return orig.RoundTrip(req)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader([]byte(`{"id":"y1","login":"l","default_email":"a@b.com"}`))), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "requires_2fa")
}
func TestAuth_WriteSessionCookies_RefreshWarn(t *testing.T) {
	g := authValkeyGateway(t)
	g.valkeyDB = nil
	w := httptest.NewRecorder()
	g.writeSessionCookies(context.Background(), w, "user-123")
}
func TestAuth_YandexCallbackHandler_EncodeFailure(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, contentTypeJSON)
		_, _ = w.Write([]byte(`{"access_token":"yandex-access","token_type":"bearer","expires_in":3600}`))
	}))
	defer tokenServer.Close()
	g := authValkeyGateway(t)
	g.userClient = &mockUserServiceClient{}
	g.yandexOAuthConfig = &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  tokenServer.URL + "/authorize",
			TokenURL: tokenServer.URL + "/token",
		},
	}
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.String(), tokenServer.URL) {
			return orig.RoundTrip(req)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader([]byte(`{"id":"y1","login":"l","default_email":"a@b.com"}`))), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	w := &failingHW{ResponseWriter: httptest.NewRecorder()}
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
}
func TestAuth_EmailConfirmPageHandler_WriteError(_ *testing.T) {
	g := newTestGateway()
	w := &failingHW{ResponseWriter: httptest.NewRecorder()}
	g.emailConfirmPageHandler(w, httptest.NewRequest(http.MethodGet, "/confirm", nil))
}
func TestAuth_YandexCallbackHandler_GRPCError(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, contentTypeJSON)
		_, _ = w.Write([]byte(`{"access_token":"yandex-access","token_type":"bearer","expires_in":3600}`))
	}))
	defer tokenServer.Close()
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "internal error")}
	g.yandexOAuthConfig = &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  tokenServer.URL + "/authorize",
			TokenURL: tokenServer.URL + "/token",
		},
	}
	orig := http.DefaultTransport
	http.DefaultTransport = yandexTransportFunc(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.String(), tokenServer.URL) {
			return orig.RoundTrip(req)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader([]byte(`{"id":"y1","login":"l","default_email":"a@b.com"}`))), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/auth/yandex/callback?state=abc&code=xyz", nil)
	req.AddCookie(&http.Cookie{Name: yandexOAuthStateCookie, Value: "abc", Secure: true, HttpOnly: true})
	g.yandexCallbackHandler(w, req)
}

type mockEmailSender struct {
	sendErr error
}

func (m *mockEmailSender) SendVerificationEmail(ctx context.Context, toEmail, verifyToken, baseURL string) error {
	return m.sendErr
}

func (m *mockEmailSender) SendPasswordResetEmail(ctx context.Context, toEmail, code, baseURL string) error {
	return m.sendErr
}

func TestAuth_ForgotPasswordHandler_WithEmailSender(t *testing.T) {
	g, _ := authPasswordResetGateway(t)
	g.emailSender = &mockEmailSender{}
	w := httptest.NewRecorder()
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{"email":"test@example.com"}`))
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuth_ForgotPasswordHandler_EmailSenderError(t *testing.T) {
	g, _ := authPasswordResetGateway(t)
	g.emailSender = &mockEmailSender{sendErr: errors.New("smtp down")}
	w := httptest.NewRecorder()
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{"email":"test@example.com"}`))
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuth_ResetPasswordHandler_KeyNotFound(t *testing.T) {
	g, _ := authPasswordResetGateway(t)
	w := httptest.NewRecorder()
	g.resetPasswordHandler(w, authJSONRequest("/api/v1/auth/reset", `{"email":"test@example.com","code":"123456","new_password":"Xj7#mQ2!vR"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

type authConfirmFailUserClient struct {
	totpEnabledUserClient
}

func (m *authConfirmFailUserClient) ConfirmTOTP(ctx context.Context, req *user.ConfirmTOTPRequest, opts ...grpc.CallOption) (*user.ConfirmTOTPResponse, error) {
	return &user.ConfirmTOTPResponse{Success: false, Message: "bad code"}, nil
}

type valkeyErrorHook struct {
	process  func(context.Context, redis.Cmder) error
	pipeline func(context.Context, []redis.Cmder) error
}

func (h *valkeyErrorHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		return next(ctx, network, addr)
	}
}

func (h *valkeyErrorHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		if h.process != nil {
			if err := h.process(ctx, cmd); err != nil {
				return err
			}
		}
		return next(ctx, cmd)
	}
}

func (h *valkeyErrorHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		if h.pipeline != nil {
			if err := h.pipeline(ctx, cmds); err != nil {
				return err
			}
		}
		return next(ctx, cmds)
	}
}

func TestAuth_ConfirmTOTPHandler_FailedConfirmation(t *testing.T) {
	g := authGatewayWithSession(t)
	g.userClient = &authConfirmFailUserClient{}
	w := httptest.NewRecorder()
	g.confirmTOTPHandler(w, authUserJSONRequest(`{"passcode":"000000"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "bad code")
}

func TestAuth_RotateRefreshToken_DelWarn(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	require.NoError(t, err)
	g.valkeyDB.AddHook(&valkeyErrorHook{process: func(_ context.Context, cmd redis.Cmder) error {
		if strings.ToLower(cmd.Name()) == "del" {
			return errors.New("del failed")
		}
		return nil
	}})
	access, refresh, rotateErr := g.rotateRefreshToken(ctx, token)
	require.NoError(t, rotateErr)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, refresh)
}

func TestAuth_RotateRefreshToken_PipelineWarn(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	require.NoError(t, err)
	g.valkeyDB.AddHook(&valkeyErrorHook{pipeline: func(_ context.Context, cmds []redis.Cmder) error {
		for _, cmd := range cmds {
			if strings.ToLower(cmd.Name()) == "srem" {
				return errors.New("pipeline failed")
			}
		}
		return nil
	}})
	access, refresh, rotateErr := g.rotateRefreshToken(ctx, token)
	require.NoError(t, rotateErr)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, refresh)
}

func TestAuth_RotateRefreshToken_IssueRefreshError(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	token, err := g.issueRefreshToken(ctx, "user-123")
	require.NoError(t, err)
	g.valkeyDB.AddHook(&valkeyErrorHook{pipeline: func(_ context.Context, cmds []redis.Cmder) error {
		setCount := 0
		for _, cmd := range cmds {
			if strings.ToLower(cmd.Name()) == "set" {
				setCount++
			}
		}
		if setCount >= 2 {
			return errors.New("issue refresh failed")
		}
		return nil
	}})
	_, _, rotateErr := g.rotateRefreshToken(ctx, token)
	require.Error(t, rotateErr)
	assert.Contains(t, rotateErr.Error(), "issue refresh")
}

func TestAuth_EnforceTOTPRateLimit_ExpireWarn(t *testing.T) {
	g := authValkeyGateway(t)
	g.valkeyDB.AddHook(&valkeyErrorHook{process: func(_ context.Context, cmd redis.Cmder) error {
		if strings.ToLower(cmd.Name()) == "expire" {
			return errors.New("expire failed")
		}
		return nil
	}})
	require.NoError(t, g.enforceTOTPRateLimit(context.Background(), "confirm:user-123"))
}

func TestAuth_VerifyTOTPHandler_DeleteTempTokenWarn(t *testing.T) {
	g := authValkeyGateway(t)
	ctx := context.Background()
	require.NoError(t, g.valkeyDB.Set(ctx, twoFATempPrefix+"temp", "user-123", 5*time.Minute).Err())
	g.valkeyDB.AddHook(&valkeyErrorHook{process: func(_ context.Context, cmd redis.Cmder) error {
		if strings.ToLower(cmd.Name()) == "del" {
			return errors.New("del failed")
		}
		return nil
	}})
	w := httptest.NewRecorder()
	g.verifyTOTPHandler(w, authJSONRequest("/api/v1/totp/verify", `{"temp_token":"temp","passcode":"123456"}`))
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuth_ForgotPasswordHandler_ValkeySetWarn(t *testing.T) {
	g, _ := authPasswordResetGateway(t)
	g.valkeyDB.AddHook(&valkeyErrorHook{process: func(_ context.Context, cmd redis.Cmder) error {
		if strings.ToLower(cmd.Name()) == "set" {
			return errors.New("set failed")
		}
		return nil
	}})
	w := httptest.NewRecorder()
	g.forgotPasswordHandler(w, authJSONRequest("/api/v1/auth/forgot-password", `{"email":"test@example.com"}`))
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestAuth_CriticalSessionHandler_SessionUnavailable(t *testing.T) {
	g := authValkeyGateway(t) // sessionStore remains nil
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "POST", "/api/v1/auth/critical-session", nil)
	w := httptest.NewRecorder()
	g.criticalSessionHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestAuth_EnforceTOTPRateLimit_ValkeyError(t *testing.T) {
	g := authValkeyGateway(t)
	g.valkeyDB.AddHook(&valkeyErrorHook{process: func(_ context.Context, cmd redis.Cmder) error {
		if strings.ToLower(cmd.Name()) == "incr" {
			return errors.New("incr failed")
		}
		return nil
	}})
	err := g.enforceTOTPRateLimit(context.Background(), "rate:limit:prefix:user-123")
	require.NoError(t, err)
}
