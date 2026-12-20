package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	trainingpb "github.com/MAMUER/project/api/gen/training"
	"github.com/MAMUER/project/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestTraining_GeneratePlanHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/training/plans/generate", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	g.generatePlanHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestTraining_GeneratePlanHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/plans/generate", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.generatePlanHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestTraining_GeneratePlanHandler_Success(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"duration_weeks":4,"available_days":[1,3,5],"class":"endurance_basic"}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/plans/generate", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.generatePlanHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "status")
}
func TestTraining_GeneratePlanHandler_EmptyClass(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"duration_weeks":4,"available_days":[1,3,5]}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/plans/generate", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.generatePlanHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	mock := g.trainingClient.(*mockTrainingClient)
	if assert.NotNil(t, mock.lastGenerateReq) {
		assert.Empty(t, mock.lastGenerateReq.Classification)
	}
}
func TestTraining_GeneratePlanHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.generateErr = grpcError(codes.Internal, "internal error")
	w := httptest.NewRecorder()
	reqBody := []byte(`{"duration_weeks":4,"available_days":[1,3,5]}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/plans/generate", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.generatePlanHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestTraining_ListPlansHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/training/plans", nil)
	g.listPlansHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestTraining_ListPlansHandler_Success(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.listResp = &trainingpb.ListPlansResponse{
		Plans: []*trainingpb.TrainingPlan{
			{
				Id:       "plan-1",
				UserId:   "user-123",
				Status:   "active",
				PlanData: &trainingpb.PlanData{Name: "plan"},
			},
		},
		Total: 1,
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/plans?page=1&page_size=10", nil)
	g.listPlansHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "plans")
}
func TestTraining_CompleteWorkoutHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/training/workouts/complete", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	g.completeWorkoutHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestTraining_CompleteWorkoutHandler_Success(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"plan_id":"plan-1","workout_id":"workout-1","rating":5,"feedback":"Great!"}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/workouts/complete", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.completeWorkoutHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}
func TestTraining_GetProgressHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/training/progress", nil)
	g.getProgressHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestTraining_GetProgressHandler_Success(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/progress", nil)
	g.getProgressHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}
func TestTraining_GetPlanHandler_MissingPlanID(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/training/plans/", nil)
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestTraining_GetPlanHandler_Success(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.plans["plan-1"] = &trainingpb.TrainingPlan{
		Id:       "plan-1",
		UserId:   "user-123",
		Status:   "active",
		PlanData: &trainingpb.PlanData{Name: "plan"},
	}
	w := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("plan_id", "plan-1")
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/training/plans/plan-1", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "plan_id")
}
func TestTraining_GetPlanHandler_NotFound(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	w := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("plan_id", "nonexistent")
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/training/plans/nonexistent", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestTraining_GetAchievementsHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/training/achievements", nil)
	g.getAchievementsHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestTraining_GetAchievementsHandler_Success(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/achievements", nil)
	g.getAchievementsHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
func TestTraining_UnmarshalPlanData_Nil(t *testing.T) {
	result, err := unmarshalPlanData(nil)
	assert.NoError(t, err)
	assert.NotNil(t, result)
}
func TestTraining_UnmarshalPlanData_ValidStruct(t *testing.T) {
	planData := &trainingpb.PlanData{DurationWeeks: 4}
	result, err := unmarshalPlanData(planData)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, float64(4), result["duration_weeks"])
}
func TestTraining_ListPlansHandler_GetTrainingClientError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/plans", nil)
	g.listPlansHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestTraining_ListPlansHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.listErr = grpcError(codes.NotFound, "not found")
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/plans", nil)
	g.listPlansHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestTraining_CompleteWorkoutHandler_GetTrainingClientError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/workouts/complete", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	g.completeWorkoutHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestTraining_CompleteWorkoutHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.completeErr = grpcError(codes.Internal, "internal error")
	w := httptest.NewRecorder()
	reqBody := []byte(`{"plan_id":"plan-1","workout_id":"workout-1","rating":5,"feedback":"Great!"}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/workouts/complete", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.completeWorkoutHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestTraining_GetProgressHandler_GetTrainingClientError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/progress", nil)
	g.getProgressHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestTraining_GetPlanHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.getErr = grpcError(codes.Internal, "internal error")
	w := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("plan_id", "plan-1")
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/training/plans/plan-1", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestTraining_GeneratePlanHandler_GetTrainingClientError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	reqBody := []byte(`{"duration_weeks":4,"available_days":[1,3,5]}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/plans/generate", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.generatePlanHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestTraining_WriteGeneratePlanError_NonServiceUnavailable(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	err := grpcError(codes.NotFound, "plan not found")
	writeGeneratePlanError(g, w, err, "user-123", "endurance_basic")
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTraining_WriteGeneratePlanResponse_MarshalError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	resp := &trainingpb.GeneratePlanResponse{
		PlanId:   "plan-1",
		PlanData: &trainingpb.PlanData{GanVector: []float64{math.NaN()}},
	}
	req := generatePlanPayload{DurationWeeks: 4, Class: "endurance_basic"}
	writeGeneratePlanResponse(g, w, resp, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestTraining_UnmarshalPlanData_InvalidUTF8(t *testing.T) {
	bad := string([]byte{0xff, 0xfe, 0xfd})
	_, err := unmarshalPlanData(&trainingpb.PlanData{Name: bad})
	require.Error(t, err)
}

func TestTraining_ListPlansHandler_PlanDataError(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	tc := g.trainingClient.(*mockTrainingClient)
	tc.listResp = &trainingpb.ListPlansResponse{
		Plans: []*trainingpb.TrainingPlan{
			{Id: "plan-1", PlanData: &trainingpb.PlanData{Name: string([]byte{0xff, 0xfe})}},
		},
		Total: 1,
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/plans", nil)
	g.listPlansHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestTraining_GetPlanHandler_PlanDataError(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	tc := g.trainingClient.(*mockTrainingClient)
	tc.plans["plan-1"] = &trainingpb.TrainingPlan{
		Id:       "plan-1",
		UserId:   "user-123",
		Status:   "active",
		PlanData: &trainingpb.PlanData{Name: string([]byte{0xff, 0xfe})},
	}
	w := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("plan_id", "plan-1")
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/training/plans/plan-1", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

type errCloseReader struct {
	io.Reader
}

func (errCloseReader) Close() error { return errors.New("close failed") }

type errReadReader struct{}

func (errReadReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func (errReadReader) Close() error             { return nil }
func TestTraining_WriteJSON_EncodeError(_ *testing.T) {
	w := &failingHW{ResponseWriter: httptest.NewRecorder()}
	writeJSON(w, map[string]string{"a": "b"})
}
func TestTraining_GeneratePlanHandler_BodyCloseError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/plans/generate", bytes.NewReader([]byte(`{}`)))
	req.Body = errCloseReader{Reader: bytes.NewReader([]byte(`{}`))}
	req.Header.Set("Content-Type", "application/json")
	g.generatePlanHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestTraining_ParseGeneratePlanRequest_ReadError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/training/plans/generate", nil)
	req.Body = errReadReader{}
	payload, resp := parseGeneratePlanRequest(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.NotNil(t, resp)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	_ = payload
	_ = g
}
func TestTraining_WriteGeneratePlanResponse_TypedPlanData(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	resp := &trainingpb.GeneratePlanResponse{
		PlanId: "plan-1",
		PlanData: &trainingpb.PlanData{
			Name:          "План",
			Class:         "endurance_basic",
			DurationWeeks: 4,
			Weeks: []*trainingpb.PlanWeekData{{
				Week: 1,
				Days: []*trainingpb.PlanDayData{{
					DayOfWeek:    1,
					TrainingType: "run",
					Exercises: []*trainingpb.PlanExerciseData{
						{Name: "Приседания", Sets: 4, Reps: 12, RestSeconds: 60},
					},
				}},
			}},
			GanVector: []float64{0.1, 0.2},
		},
	}
	req := generatePlanPayload{DurationWeeks: 4, Class: "endurance_basic"}
	writeGeneratePlanResponse(g, w, resp, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	planData, ok := body["plan_data"].(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "endurance_basic", planData["class"])
	assert.Len(t, planData["weeks"], 1)
}
func TestTraining_ListPlansHandler_TypedPlanData(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.listResp = &trainingpb.ListPlansResponse{
		Plans: []*trainingpb.TrainingPlan{
			{
				Id:       "plan-1",
				UserId:   "user-123",
				Status:   "active",
				PlanData: &trainingpb.PlanData{Name: "plan", DurationWeeks: 4},
			},
		},
		Total: 1,
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/plans", nil)
	g.listPlansHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
func TestTraining_ListPlansHandler_PlanDataFields(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.listResp = &trainingpb.ListPlansResponse{
		Plans: []*trainingpb.TrainingPlan{
			{
				Id:        "plan-1",
				UserId:    "user-123",
				Status:    "active",
				StartDate: timestamppb.Now(),
				EndDate:   timestamppb.Now(),
				PlanData: &trainingpb.PlanData{
					DurationWeeks: 4,
					TrainingGoal:  "goal",
				},
			},
		},
		Total: 1,
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/plans", nil)
	g.listPlansHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "plans")
}
func TestTraining_UnmarshalPlanData_Typed(t *testing.T) {
	planData := &trainingpb.PlanData{Name: "plan", TrainingGoal: "goal"}
	result, err := unmarshalPlanData(planData)
	assert.NoError(t, err)
	assert.Equal(t, "plan", result["name"])
	assert.Equal(t, "goal", result["training_goal"])
}
func TestTraining_CompleteWorkoutHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/training/workouts/complete", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.completeWorkoutHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestTraining_GetProgressHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.progressErr = grpcError(codes.Internal, "internal error")
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/progress", nil)
	g.getProgressHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestTraining_GetPlanHandler_GetTrainingClientError(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("plan_id", "plan-1")
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/training/plans/plan-1", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestTraining_GetPlanHandler_WithDates(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.plans["plan-1"] = &trainingpb.TrainingPlan{
		Id:        "plan-1",
		UserId:    "user-123",
		Status:    "active",
		PlanData:  &trainingpb.PlanData{Name: "plan"},
		StartDate: timestamppb.Now(),
		EndDate:   timestamppb.Now(),
	}
	w := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("plan_id", "plan-1")
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/training/plans/plan-1", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "plan_id")
}
func TestTraining_GetPlanHandler_NilPlanData(t *testing.T) {
	g := newTestGateway()
	withTrainingClient(g)
	trainingClient := g.trainingClient.(*mockTrainingClient)
	trainingClient.plans["plan-1"] = &trainingpb.TrainingPlan{
		Id:        "plan-1",
		UserId:    "user-123",
		Status:    "active",
		PlanData:  nil,
		StartDate: timestamppb.Now(),
		EndDate:   timestamppb.Now(),
	}
	w := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("plan_id", "plan-1")
	ctx := context.WithValue(context.Background(), middleware.UserIDKey, "user-123")
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/training/plans/plan-1", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	g.getPlanHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
func TestTraining_GetAchievementsHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	g.userClient = &errorUserServiceClient{err: grpcError(codes.Internal, "internal error")}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/training/achievements", nil)
	g.getAchievementsHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
