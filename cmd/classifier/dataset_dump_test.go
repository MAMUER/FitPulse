package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCanonicalHeartRate(t *testing.T) {
	assert.InDelta(t, 100, canonicalHeartRate(100, 0), 1e-9)
	assert.InDelta(t, 100, canonicalHeartRate(100, 30), 1e-9)

	assert.InDelta(t, 190, canonicalHeartRate(180, 40), 1e-9)

	assert.InDelta(t, 90, canonicalHeartRate(90, 500), 1e-9)
}

func TestDumpDatasetFlag(t *testing.T) {
	assert.Equal(t, "out.csv", dumpDatasetFlag([]string{"-dump-dataset", "out.csv"}))
	assert.Equal(t, "out.csv", dumpDatasetFlag([]string{"-dump-dataset=out.csv"}))
	assert.Empty(t, dumpDatasetFlag([]string{"--serve"}))
	assert.Empty(t, dumpDatasetFlag(nil))
}
