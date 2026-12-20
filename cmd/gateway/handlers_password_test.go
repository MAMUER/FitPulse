package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	userpb "github.com/MAMUER/project/api/gen/user"
	"github.com/MAMUER/project/internal/auth/password"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type mockUserClient struct {
	userpb.UserServiceClient
	changeEmailFunc func(ctx context.Context, in *userpb.ChangeEmailRequest, opts ...grpc.CallOption) (*userpb.ChangeEmailResponse, error)
}

func (m *mockUserClient) ChangeEmail(ctx context.Context, in *userpb.ChangeEmailRequest, opts ...grpc.CallOption) (*userpb.ChangeEmailResponse, error) {
	return m.changeEmailFunc(ctx, in, opts...)
}

func TestChangePassword_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.changePasswordHandler(
		w,
		catalogReq(context.Background(), "POST", "/api/v1/auth/change-password", ""),
	)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestChangePassword_Validation(t *testing.T) {
	g := newTestGateway()
	cases := []struct {
		name string
		body string
	}{
		{"empty body", `{}`},
		{"short new password", `{"old_password":"oldpass123","new_password":"short"}`},
		{"weak new password without special character", `{"old_password":"oldpass123","new_password":"T7mQpXvR"}`},
		{"missing old password", `{"new_password":"Xj7#mQ2!vR"}`},
		{"broken json", `not-json`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			g.changePasswordHandler(
				w,
				catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", tc.body),
			)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}
func TestChangePassword_WeakPasswordMessage(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"T7mQpXvR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "спецсимволы")
}
func TestChangePassword_WrongCurrentPassword(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	hash, err := password.HashArgon2id("oldpass123")
	require.NoError(t, err)
	mock.ExpectQuery("SELECT password_hash FROM users").
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"password_hash"}).AddRow(hash))
	w := httptest.NewRecorder()
	body := `{"old_password":"wrongpass","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid current password")
}
func TestChangePassword_Success(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	hash, err := password.HashArgon2id("oldpass123")
	require.NoError(t, err)
	mock.ExpectQuery("SELECT password_hash FROM users").
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"password_hash"}).AddRow(hash))
	mock.ExpectExec("UPDATE users SET password_hash").
		WithArgs(sqlmock.AnyArg(), "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM refresh_tokens").
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestChangePassword_UserNotFound(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery("SELECT password_hash FROM users").
		WithArgs("u1").
		WillReturnError(sql.ErrNoRows)
	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
func TestChangePassword_NoRepo(t *testing.T) {
	g := newTestGateway()
	g.repo = nil
	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestChangePassword_HashReadError(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	mock.ExpectQuery("SELECT password_hash FROM users").
		WithArgs("u1").
		WillReturnError(errors.New("db down"))
	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestChangePassword_UpdateError(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	hash, err := password.HashArgon2id("oldpass123")
	require.NoError(t, err)
	mock.ExpectQuery("SELECT password_hash FROM users").
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"password_hash"}).AddRow(hash))
	mock.ExpectExec("UPDATE users SET password_hash").
		WithArgs(sqlmock.AnyArg(), "u1").
		WillReturnError(errors.New("update failed"))
	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestChangePassword_RevokeTokensErrorStillSucceeds(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	hash, err := password.HashArgon2id("oldpass123")
	require.NoError(t, err)
	mock.ExpectQuery("SELECT password_hash FROM users").
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"password_hash"}).AddRow(hash))
	mock.ExpectExec("UPDATE users SET password_hash").
		WithArgs(sqlmock.AnyArg(), "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM refresh_tokens").
		WithArgs("u1").
		WillReturnError(errors.New("revoke failed"))
	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestChangePassword_HashNewPasswordError(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	hash, err := password.HashArgon2id("oldpass123")
	require.NoError(t, err)
	mock.ExpectQuery("SELECT password_hash FROM users").
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"password_hash"}).AddRow(hash))

	origHashPassword := hashPassword
	hashPassword = func(string) (string, error) { return "", errors.New("boom") }
	t.Cleanup(func() { hashPassword = origHashPassword })

	w := httptest.NewRecorder()
	body := `{"old_password":"oldpass123","new_password":"Xj7#mQ2!vR"}`
	g.changePasswordHandler(w, catalogReq(catalogCtx(), "POST", "/api/v1/auth/change-password", body))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Ошибка базы данных")
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestChangeEmail_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	g.changeEmailHandler(w, catalogReq(context.Background(), "PUT", "/api/v1/auth/email", `{}`))
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestChangeEmail_Validation(t *testing.T) {
	g := newTestGateway()
	cases := []struct {
		name string
		body string
	}{
		{"empty body", `{}`},
		{"missing password", `{"new_email":"a@b.c"}`},
		{"missing email", `{"password":"secret123"}`},
		{"broken json", `not-json`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			g.changeEmailHandler(w, catalogReq(catalogCtx(), "PUT", "/api/v1/auth/email", tc.body))
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}
func TestChangeEmail_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &mockUserClient{
		changeEmailFunc: func(ctx context.Context, in *userpb.ChangeEmailRequest, opts ...grpc.CallOption) (*userpb.ChangeEmailResponse, error) {
			return nil, errors.New("grpc error")
		},
	}
	w := httptest.NewRecorder()
	body := `{"new_email":"new@example.com","password":"secret123"}`
	g.changeEmailHandler(w, catalogReq(catalogCtx(), "PUT", "/api/v1/auth/email", body))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestChangeEmail_Success(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	g.userClient = &mockUserClient{
		changeEmailFunc: func(ctx context.Context, in *userpb.ChangeEmailRequest, opts ...grpc.CallOption) (*userpb.ChangeEmailResponse, error) {
			return &userpb.ChangeEmailResponse{Message: "email changed"}, nil
		},
	}
	mock.ExpectExec("DELETE FROM refresh_tokens").
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	w := httptest.NewRecorder()
	body := `{"new_email":"new@example.com","password":"secret123"}`
	g.changeEmailHandler(w, catalogReq(catalogCtx(), "PUT", "/api/v1/auth/email", body))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "email changed")
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestChangeEmail_RevokeTokensErrorStillSucceeds(t *testing.T) {
	db, mock := newCatalogMockDB(t)
	g := newTestGateway()
	g.repo = pgrepo.NewGatewayRepository(db)
	g.userClient = &mockUserClient{
		changeEmailFunc: func(ctx context.Context, in *userpb.ChangeEmailRequest, opts ...grpc.CallOption) (*userpb.ChangeEmailResponse, error) {
			return &userpb.ChangeEmailResponse{Message: "email changed"}, nil
		},
	}
	mock.ExpectExec("DELETE FROM refresh_tokens").
		WithArgs("u1").
		WillReturnError(errors.New("revoke failed"))
	w := httptest.NewRecorder()
	body := `{"new_email":"new@example.com","password":"secret123"}`
	g.changeEmailHandler(w, catalogReq(catalogCtx(), "PUT", "/api/v1/auth/email", body))
	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestChangeEmail_SuccessNoRepo(t *testing.T) {
	g := newTestGateway()
	g.repo = nil
	g.userClient = &mockUserClient{
		changeEmailFunc: func(ctx context.Context, in *userpb.ChangeEmailRequest, opts ...grpc.CallOption) (*userpb.ChangeEmailResponse, error) {
			return &userpb.ChangeEmailResponse{Message: "email changed"}, nil
		},
	}
	w := httptest.NewRecorder()
	body := `{"new_email":"new@example.com","password":"secret123"}`
	g.changeEmailHandler(w, catalogReq(catalogCtx(), "PUT", "/api/v1/auth/email", body))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "email changed")
}
