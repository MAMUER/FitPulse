package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func stubDefaultTransport(t *testing.T, fn roundTripFunc) {
	t.Helper()
	original := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: fn}
	t.Cleanup(func() { http.DefaultClient = original })
}
func telegramResponse(status int) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
		Header:     make(http.Header),
	}
}
func TestNotifyOncall_SendsMessage(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("TELEGRAM_CHAT_ID", "4242")
	t.Setenv("TELEGRAM_BOT_TOKEN_FILE", "")
	t.Setenv("TELEGRAM_CHAT_ID_FILE", "")
	var gotURL, gotBody string
	stubDefaultTransport(t, func(r *http.Request) (*http.Response, error) {
		gotURL = r.URL.String()
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		gotBody = string(body)
		return telegramResponse(http.StatusOK), nil
	})
	g := newTestGateway()
	g.notifyOncall("u1", "u2", "spam")
	assert.Contains(t, gotURL, "api.telegram.org/bottest-token/sendMessage")
	decoded, err := url.QueryUnescape(gotBody)
	require.NoError(t, err)
	assert.Contains(t, decoded, "chat_id=4242")
	assert.Contains(t, decoded, "reporter=u1")
	assert.Contains(t, decoded, "reported=u2")
	assert.Contains(t, decoded, "reason=spam")
}
func TestNotifyOncall_TransportError(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("TELEGRAM_CHAT_ID", "4242")
	t.Setenv("TELEGRAM_BOT_TOKEN_FILE", "")
	t.Setenv("TELEGRAM_CHAT_ID_FILE", "")
	stubDefaultTransport(t, func(*http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})
	g := newTestGateway()
	assert.NotPanics(t, func() { g.notifyOncall("u1", "u2", "spam") })
}
func TestNotifyOncall_NoCredentials(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "")
	t.Setenv("TELEGRAM_CHAT_ID", "")
	t.Setenv("TELEGRAM_BOT_TOKEN_FILE", "")
	t.Setenv("TELEGRAM_CHAT_ID_FILE", "")
	called := false
	stubDefaultTransport(t, func(*http.Request) (*http.Response, error) {
		called = true
		return telegramResponse(http.StatusOK), nil
	})
	g := newTestGateway()
	g.notifyOncall("u1", "u2", "spam")
	assert.False(t, called, "при пустых кредах запрос отправляться не должен")
}

func TestNotifyOncall_BuildRequestError(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "bad\ntoken")
	t.Setenv("TELEGRAM_CHAT_ID", "4242")
	t.Setenv("TELEGRAM_BOT_TOKEN_FILE", "")
	t.Setenv("TELEGRAM_CHAT_ID_FILE", "")

	called := false
	stubDefaultTransport(t, func(*http.Request) (*http.Response, error) {
		called = true
		return telegramResponse(http.StatusOK), nil
	})

	g := newTestGateway()
	assert.NotPanics(t, func() { g.notifyOncall("u1", "u2", "spam") })
	assert.False(t, called, "при ошибке сборки запроса отправка не должна выполняться")
}

func TestGetEnvOrFile_FileFallbackAndReadError(t *testing.T) {
	t.Setenv("TEST_NOTIFY_FILE_VALUE", "")
	t.Setenv("TEST_NOTIFY_FILE_VALUE_FILE", "")

	assert.Equal(t, "", getEnvOrFile("TEST_NOTIFY_FILE_VALUE"))

	tokenFile := t.TempDir() + "/token.txt"
	require.NoError(t, os.WriteFile(tokenFile, []byte("secret-token\n"), 0o600))
	t.Setenv("TEST_NOTIFY_FILE_VALUE_FILE", tokenFile)
	assert.Equal(t, "secret-token", getEnvOrFile("TEST_NOTIFY_FILE_VALUE"))

	t.Setenv("TEST_NOTIFY_FILE_VALUE_FILE", tokenFile+"/missing")
	assert.Equal(t, "", getEnvOrFile("TEST_NOTIFY_FILE_VALUE"))
}
