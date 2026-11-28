package middleware

import (
	"testing"

	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func newObserverCore(t *testing.T, level zapcore.Level) zapcore.Core {
	t.Helper()
	core, recorded := observer.New(level)
	t.Cleanup(func() { recorded.TakeAll() })
	return core
}
