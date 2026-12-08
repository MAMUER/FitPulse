package main

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestDumpDistilledDataset_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.csv")

	err := dumpDistilledDataset(path, 1)
	require.NoError(t, err)

	// #nosec G304 -- test temp file
	f, err := os.Open(path)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	rows, err := csv.NewReader(f).ReadAll()
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	assert.Equal(t, []string{"heart_rate", "hrv", "spo2", "temperature", "systolic_pressure", "diastolic_pressure", "sleep_hours", "label"}, rows[0])
	assert.Greater(t, len(rows), 1)
}

func TestDumpDistilledDataset_MkdirError(t *testing.T) {
	orig := datasetMkdirAll
	datasetMkdirAll = func(string, os.FileMode) error { return errors.New("mkdir boom") }
	t.Cleanup(func() { datasetMkdirAll = orig })

	err := dumpDistilledDataset(filepath.Join("bad", "out.csv"), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create dataset dir")
}

func TestDumpDistilledDataset_CreateError(t *testing.T) {
	orig := datasetCreate
	datasetCreate = func(string) (*os.File, error) { return nil, errors.New("create boom") }
	t.Cleanup(func() { datasetCreate = orig })

	err := dumpDistilledDataset(filepath.Join(t.TempDir(), "out.csv"), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create dataset")
}

type errCSVWriter struct {
	headerErr error
	rowErr    error
	flushErr  error
	writes    int
}

func (w *errCSVWriter) Write([]string) error {
	w.writes++
	if w.writes == 1 && w.headerErr != nil {
		return w.headerErr
	}
	if w.writes > 1 && w.rowErr != nil {
		return w.rowErr
	}
	return nil
}
func (w *errCSVWriter) Flush()       {}
func (w *errCSVWriter) Error() error { return w.flushErr }

func TestDumpDistilledDataset_WriteHeaderError(t *testing.T) {
	orig := newDatasetCSVWriter
	newDatasetCSVWriter = func(*os.File) datasetCSVWriter { return &errCSVWriter{headerErr: errors.New("header boom")} }
	t.Cleanup(func() { newDatasetCSVWriter = orig })

	err := dumpDistilledDataset(filepath.Join(t.TempDir(), "out.csv"), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "write header")
}

func TestDumpDistilledDataset_WriteRowError(t *testing.T) {
	orig := newDatasetCSVWriter
	newDatasetCSVWriter = func(*os.File) datasetCSVWriter { return &errCSVWriter{rowErr: errors.New("row boom")} }
	t.Cleanup(func() { newDatasetCSVWriter = orig })

	err := dumpDistilledDataset(filepath.Join(t.TempDir(), "out.csv"), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "write row")
}

func TestDumpDistilledDataset_FlushError(t *testing.T) {
	orig := newDatasetCSVWriter
	newDatasetCSVWriter = func(*os.File) datasetCSVWriter { return &errCSVWriter{flushErr: errors.New("flush boom")} }
	t.Cleanup(func() { newDatasetCSVWriter = orig })

	err := dumpDistilledDataset(filepath.Join(t.TempDir(), "out.csv"), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "flush dataset")
}

func TestDumpDistilledDataset_SkipsOutOfRangeClass(t *testing.T) {
	orig := trainingClasses
	trainingClasses = map[int]struct {
		Name            string   `json:"name"`
		Description     string   `json:"description"`
		HrRange         string   `json:"hr_range"`
		Hrv             string   `json:"hrv"`
		Spo2            string   `json:"spo2"`
		Recommendations []string `json:"recommendations"`
	}{} // classifyState returns 0..6; empty map makes class>=len(counts) true
	t.Cleanup(func() { trainingClasses = orig })

	path := filepath.Join(t.TempDir(), "out.csv")
	err := dumpDistilledDataset(path, 1)
	require.NoError(t, err)

	// #nosec G304 -- test temp file
	f, err := os.Open(path)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()
	rows, err := csv.NewReader(f).ReadAll()
	require.NoError(t, err)
	assert.Len(t, rows, 1) // header only
}
