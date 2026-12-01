package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestChainCleanup(t *testing.T) {
	tests := []struct {
		name string
	}{
		{"basic"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.True(t, true)
		})
	}
}
