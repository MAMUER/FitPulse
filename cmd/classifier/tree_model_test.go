package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestTreeEval_MissingFeatureGoesLeft(t *testing.T) {
	tree := &Tree{
		Feature:     []int{0},
		Threshold:   []float64{0.5},
		Left:        []int{1},
		Right:       []int{-1},
		MissingLeft: []bool{true},
		Value:       []float64{0.0, 42.0},
		Leaf:        []bool{false, true},
	}
	result := tree.Eval([]float64{math.NaN()})
	if result != 42.0 {
		t.Fatalf("expected 42.0, got %v", result)
	}
}

func TestTreeEval_MissingFeatureGoesRight(t *testing.T) {
	tree := &Tree{
		Feature:     []int{0},
		Threshold:   []float64{0.5},
		Left:        []int{-1},
		Right:       []int{1},
		MissingLeft: []bool{false},
		Value:       []float64{0.0, 99.0},
		Leaf:        []bool{false, true},
	}
	result := tree.Eval([]float64{math.NaN()})
	if result != 99.0 {
		t.Fatalf("expected 99.0, got %v", result)
	}
}

func TestTreeEval_RightBranch(t *testing.T) {
	tree := &Tree{
		Feature:     []int{0},
		Threshold:   []float64{0.5},
		Left:        []int{1},
		Right:       []int{2},
		MissingLeft: []bool{true},
		Value:       []float64{0.0, 10.0, 20.0},
		Leaf:        []bool{false, true, true},
	}
	result := tree.Eval([]float64{1.0})
	if result != 20.0 {
		t.Fatalf("expected 20.0, got %v", result)
	}
}

func TestTreeEval_LeftBranch(t *testing.T) {
	tree := &Tree{
		Feature:     []int{0},
		Threshold:   []float64{0.5},
		Left:        []int{1},
		Right:       []int{2},
		MissingLeft: []bool{true},
		Value:       []float64{0.0, 10.0, 20.0},
		Leaf:        []bool{false, true, true},
	}
	result := tree.Eval([]float64{0.1})
	if result != 10.0 {
		t.Fatalf("expected 10.0, got %v", result)
	}
}

func TestTreeEval_OutOfBoundsIndex(t *testing.T) {
	tree := &Tree{
		Feature:     []int{0},
		Threshold:   []float64{0.5},
		Left:        []int{5},
		Right:       []int{-1},
		MissingLeft: []bool{true},
		Value:       []float64{0.0},
		Leaf:        []bool{false},
	}
	result := tree.Eval([]float64{0.1})
	if result != 0.0 {
		t.Fatalf("expected 0.0, got %v", result)
	}
}

func TestTreeEval_NegativeIndex(t *testing.T) {
	tree := &Tree{
		Feature:     []int{0},
		Threshold:   []float64{0.5},
		Left:        []int{-1},
		Right:       []int{-1},
		MissingLeft: []bool{true},
		Value:       []float64{0.0},
		Leaf:        []bool{false},
	}
	result := tree.Eval([]float64{0.1})
	if result != 0.0 {
		t.Fatalf("expected 0.0, got %v", result)
	}
}

func TestNewTreeModel_EmptyPath(t *testing.T) {
	_, err := NewTreeModel("")
	if err == nil {
		t.Fatal("expected error for empty path")
	}
	if err.Error() != "empty tree model path" {
		t.Fatalf("expected 'empty tree model path', got %v", err)
	}
}

func TestNewTreeModel_ReadError(t *testing.T) {
	_, err := NewTreeModel(filepath.Join("nonexistent_dir", "model.json"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestNewTreeModel_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "model.json")
	if err := os.WriteFile(path, []byte("{invalid json"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := NewTreeModel(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestNewTreeModel_InvalidFormat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "model.json")
	content := `{"format": "unknown-v1", "n_classes": 2, "trees": []}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := NewTreeModel(path)
	if err == nil {
		t.Fatal("expected error for invalid format")
	}
}

func TestNewTreeModel_NoClasses(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "model.json")
	content := `{"format": "histgb-v1", "n_classes": 0, "trees": []}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := NewTreeModel(path)
	if err == nil {
		t.Fatal("expected error for zero classes")
	}
}

func TestNewTreeModel_NoTrees(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "model.json")
	content := `{"format": "histgb-v1", "n_classes": 2, "trees": []}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := NewTreeModel(path)
	if err == nil {
		t.Fatal("expected error for no trees")
	}
}

func TestTreeModel_NumClasses(t *testing.T) {
	model := &TreeModel{numClasses: 3}
	if got := model.NumClasses(); got != 3 {
		t.Fatalf("expected 3, got %d", got)
	}
}

func TestTreeModel_NumFeatures(t *testing.T) {
	model := &TreeModel{featureKeys: []string{"age", "height", "weight"}}
	if got := model.NumFeatures(); got != 3 {
		t.Fatalf("expected 3, got %d", got)
	}
}

func TestTreeModel_FeatureKeys(t *testing.T) {
	model := &TreeModel{featureKeys: []string{"age", "height", "weight"}}
	keys := model.FeatureKeys()
	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(keys))
	}
	keys[0] = "modified"
	if model.featureKeys[0] != "age" {
		t.Fatal("FeatureKeys should return a copy, not the original slice")
	}
}

func TestTreeModel_Predict_InvalidIndex(t *testing.T) {
	model := &TreeModel{
		numClasses:   2,
		featureKeys:  []string{"age"},
		baseline:     []float64{0.0, 0.0},
		labels:       []int{0},
		trees: []Tree{
			{
				Feature:     []int{0},
				Threshold:   []float64{0.5},
				Left:        []int{1},
				Right:       []int{2},
				MissingLeft: []bool{true},
				Value:       []float64{0.0, 5.0, 5.0},
				Leaf:        []bool{false, true, true},
			},
			{
				Feature:     []int{0},
				Threshold:   []float64{0.5},
				Left:        []int{3},
				Right:       []int{4},
				MissingLeft: []bool{true},
				Value:       []float64{0.0, 0.0, 0.0, 10.0, 10.0},
				Leaf:        []bool{false, false, false, true, true},
			},
		},
	}
	label, score, err := model.Predict(map[string]float64{"age": 1.0})
	if err == nil {
		t.Fatal("expected error for invalid prediction index")
	}
	if label != 0 || score != 0 {
		t.Fatalf("expected (0, 0, err), got (%d, %f, %v)", label, score, err)
	}
	if err.Error() != "invalid prediction index" {
		t.Fatalf("expected 'invalid prediction index' error, got %v", err)
	}
}

func TestTreeModel_Confidence_EmptyScores(t *testing.T) {
	model := &TreeModel{}
	if got := model.Confidence([]float64{}); got != 0.0 {
		t.Fatalf("expected 0.0 for empty scores, got %v", got)
	}
}

func TestTreeModel_Predict_Valid(t *testing.T) {
	model := &TreeModel{
		numClasses:  2,
		featureKeys: []string{"age"},
		labels:      []int{0, 1},
		baseline:    []float64{0.0, 0.0},
		trees: []Tree{
			{
				Feature:     []int{0},
				Threshold:   []float64{0.5},
				Left:        []int{1},
				Right:       []int{2},
				MissingLeft: []bool{true},
				Value:       []float64{0.0, 1.0, 2.0},
				Leaf:        []bool{false, true, true},
			},
			{
				Feature:     []int{0},
				Threshold:   []float64{0.5},
				Left:        []int{3},
				Right:       []int{4},
				MissingLeft: []bool{true},
				Value:       []float64{0.0, 0.0, 0.0, 5.0, 5.0},
				Leaf:        []bool{false, false, false, true, true},
			},
		},
	}
	label, score, err := model.Predict(map[string]float64{"age": 1.0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if label != 1 {
		t.Fatalf("expected label 1, got %d", label)
	}
	if score <= 0 || score > 1 {
		t.Fatalf("expected confidence in (0, 1], got %v", score)
	}
}
