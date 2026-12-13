package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConnectClassifierDB_NoEnv(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("POSTGRES_USER", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	t.Setenv("POSTGRES_DB", "")
	assert.Nil(t, connectClassifierDB())
}
func TestConnectClassifierDB_MissingCredentials(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("POSTGRES_USER", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	t.Setenv("POSTGRES_DB", "")
	assert.Nil(t, connectClassifierDB())
}
func TestConnectClassifierDB_Unreachable(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "1")
	t.Setenv("POSTGRES_USER", "u")
	t.Setenv("POSTGRES_PASSWORD", "p")
	t.Setenv("POSTGRES_DB", "d")
	t.Setenv("DB_SSLMODE", "disable")
	assert.Nil(t, connectClassifierDB())
}

func TestConnectClassifierDB_OpenError(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("POSTGRES_USER", "u")
	t.Setenv("POSTGRES_PASSWORD", "p")
	t.Setenv("POSTGRES_DB", "d")
	t.Setenv("DB_SSLMODE", "not-a-valid-sslmode")
	assert.Nil(t, connectClassifierDB())
}
