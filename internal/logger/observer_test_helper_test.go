package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"testing"
)

func newObserverCore(t *testing.T) zapcore.Core {
	t.Helper()
	core, recorded := observer.New(zap.InfoLevel)
	t.Cleanup(func() { recorded.TakeAll() })
	return core
}
