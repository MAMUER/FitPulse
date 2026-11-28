package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConstants(t *testing.T) {
	assert.Equal(t, 5*time.Second, DefaultTimeout)

	assert.Equal(t, 100, MaxBatchSize)

	assert.Equal(t, 3600, ValkeyTTLSeconds)

	assert.Equal(t, 24, JWTExpirationHours)

	assert.Equal(t, 30, MinHeartRate)
	assert.Equal(t, 220, MaxHeartRate)

	assert.Equal(t, 70, MinSpO2)
	assert.Equal(t, 100, MaxSpO2)

	assert.Equal(t, "X-Correlation-ID", CorrelationIDHeader)
}

func TestConstantRelationships(t *testing.T) {
	assert.Less(t, MinHeartRate, MaxHeartRate)
	assert.Less(t, MinSpO2, MaxSpO2)

	assert.GreaterOrEqual(t, DefaultTimeout, 1*time.Second)
	assert.LessOrEqual(t, DefaultTimeout, 1*time.Minute)

	assert.Greater(t, MaxBatchSize, 0)
	assert.LessOrEqual(t, MaxBatchSize, 1000)

	assert.GreaterOrEqual(t, ValkeyTTLSeconds, 60)
	assert.LessOrEqual(t, ValkeyTTLSeconds, 86400)

	assert.GreaterOrEqual(t, JWTExpirationHours, 1)
	assert.LessOrEqual(t, JWTExpirationHours, 168)
}

func TestConstantTypes(t *testing.T) {
	assert.IsType(t, time.Duration(0), DefaultTimeout)
	assert.IsType(t, 0, MaxBatchSize)
	assert.IsType(t, 0, ValkeyTTLSeconds)
	assert.IsType(t, 0, JWTExpirationHours)
	assert.IsType(t, 0, MinHeartRate)
	assert.IsType(t, 0, MaxHeartRate)
	assert.IsType(t, 0, MinSpO2)
	assert.IsType(t, 0, MaxSpO2)
	assert.IsType(t, "", CorrelationIDHeader)
}
