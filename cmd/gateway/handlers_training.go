package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	trainingpb "github.com/MAMUER/project/api/gen/training"
	userpb "github.com/MAMUER/project/api/gen/user"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	dateFormat                   = "2006-01-02"
	errFailedToGetTrainingClient = "Failed to get training client"
	msgUnmarshalPlanData         = "Failed to unmarshal plan data"
)

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		writeErrorPage(w, http.StatusInternalServerError)
	}
}

type completeWorkoutRequest struct {
	PlanID    string `json:"plan_id"`
	WorkoutID string `json:"workout_id"`
	Rating    int32  `json:"rating"`
	Feedback  string `json:"feedback"`
}

// @Summary      Generate training plan
// @Description  Generates a new personalized training plan based on user preferences and biometric classification
// @Tags         Training
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Training plan generation parameters"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/training/generate [post]
type generatePlanPayload struct {
	DurationWeeks int     `json:"duration_weeks"`
	AvailableDays []int   `json:"available_days"`
	Class         string  `json:"class"`
	Confidence    float64 `json:"confidence"`
}

func (g *gateway) generatePlanHandler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if closeErr := r.Body.Close(); closeErr != nil {
			g.log.Warn("Failed to close request body", zap.Error(closeErr))
		}
	}()
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	req, writeErr := parseGeneratePlanRequest(w, r) // nolint:bodyclose
	if writeErr != nil {
		return
	}
	resp, err := g.executeGeneratePlan(r.Context(), userID, req)
	if err != nil {
		writeGeneratePlanError(g, w, err, userID, req.Class)
		_ = g.recordPlanStatus(r.Context(), userID, "failed", "", nil, nil, err.Error())
		return
	}
	nextUpdate := time.Now().Add(24 * time.Hour)
	if err := g.recordPlanStatus(r.Context(), userID, "ready", resp.PlanId, nil, &nextUpdate, ""); err != nil {
		g.log.Warn("Failed to record plan generation status", zap.Error(err), zap.String("user_id", userID))
	}
	writeGeneratePlanResponse(g, w, resp, req)
}
func parseGeneratePlanRequest(w http.ResponseWriter, r *http.Request) (generatePlanPayload, *http.Response) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeErrorPage(w, http.StatusBadRequest)
		return generatePlanPayload{}, &http.Response{StatusCode: http.StatusBadRequest}
	}
	var req generatePlanPayload
	if err := json.Unmarshal(body, &req); err != nil {
		writeErrorPage(w, http.StatusBadRequest)
		return generatePlanPayload{}, &http.Response{StatusCode: http.StatusBadRequest}
	}
	return req, nil
}
func (g *gateway) executeGeneratePlan(ctx context.Context, userID string, req generatePlanPayload) (*trainingpb.GeneratePlanResponse, error) {
	client, err := g.getTrainingClient()
	if err != nil {
		return nil, err
	}
	availableDays := make([]int32, len(req.AvailableDays))
	for i, d := range req.AvailableDays {
		availableDays[i] = safeIntToInt32(d)
	}
	return client.GeneratePlan(ctx, &trainingpb.GeneratePlanRequest{
		UserId:         userID,
		Classification: req.Class,
		Confidence:     req.Confidence,
		DurationWeeks:  safeIntToInt32(req.DurationWeeks),
		AvailableDays:  availableDays,
	})
}
func writeGeneratePlanResponse(g *gateway, w http.ResponseWriter, resp *trainingpb.GeneratePlanResponse, req generatePlanPayload) {
	planDataJSON, err := json.Marshal(resp.PlanData)
	if err != nil {
		g.log.Error("Failed to marshal plan data", zap.Error(err))
		writeErrorPage(w, http.StatusInternalServerError)
		return
	}
	planData := make(map[string]interface{})
	if len(planDataJSON) > 0 && string(planDataJSON) != "null" {
		if err := json.Unmarshal(planDataJSON, &planData); err != nil {
			g.log.Error(msgUnmarshalPlanData, zap.Error(err))
			writeErrorPage(w, http.StatusInternalServerError)
			return
		}
	}
	planData["duration_weeks"] = req.DurationWeeks
	if _, ok := planData["training_goal"]; !ok {
		planData["training_goal"] = req.Class
	}
	response := map[string]interface{}{
		"status":        "ok",
		"plan_id":       resp.PlanId,
		"plan_data":     planData,
		"training_type": req.Class,
	}
	writeJSON(w, response)
}
func writeGeneratePlanError(g *gateway, w http.ResponseWriter, err error, userID, class string) {
	sanitize := func(s string) string {
		return strings.ReplaceAll(strings.ReplaceAll(s, "\n", ""), "\r", "")
	}
	g.log.Error("Failed to generate plan",
		zap.Error(err),
		zap.String("user_id", sanitize(userID)),
		zap.String("class", sanitize(class)),
	)
	httpCode, errMsg := grpcToHTTPStatus(err)
	g.log.Info("gRPC error details",
		zap.Int("httpCode", httpCode),
		zap.String("errMsg", sanitize(errMsg)),
		zap.String("grpc_code", sanitize(err.Error())),
	)
	if httpCode == http.StatusInternalServerError {
		g.log.Error("Training service unavailable during plan generation", zap.Error(err))
		writeErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	g.log.Error("Plan generation failed", zap.Int("http_code", httpCode), zap.String("error", sanitize(errMsg)))
	writeErrorPage(w, httpCode)
}

// @Summary      List training plans
// @Description  Retrieves a paginated list of training plans for the authenticated user
// @Tags         Training
// @Produce      json
// @Param        page      query  int  false  "Page number (default 1)"
// @Param        page_size query  int  false  "Items per page (default 20)"
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/training/plans [get]
func (g *gateway) listPlansHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	page, pageSize := parsePagination(r)
	client, err := g.getTrainingClient()
	if err != nil {
		g.log.Error(errFailedToGetTrainingClient, zap.Error(err))
		writeErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	resp, err := client.ListPlans(r.Context(), &trainingpb.ListPlansRequest{
		UserId:   userID,
		Page:     safeIntToInt32(page),
		PageSize: safeIntToInt32(pageSize),
	})
	if err != nil {
		g.log.Error("Failed to get plans", zap.Error(err))
		httpCode, _ := grpcToHTTPStatus(err)
		writeErrorPage(w, httpCode)
		return
	}
	plans := make([]map[string]interface{}, len(resp.Plans))
	for i, plan := range resp.Plans {
		planData, err := unmarshalPlanData(plan.PlanData)
		if err != nil {
			g.log.Error(msgUnmarshalPlanData, zap.Error(err))
			writeErrorPage(w, http.StatusInternalServerError)
			return
		}
		var durationWeeks float64
		if weeks, ok := planData["duration_weeks"].(float64); ok {
			durationWeeks = weeks
		}
		var trainingGoal string
		if goal, ok := planData["training_goal"].(string); ok {
			trainingGoal = goal
		}
		plans[i] = map[string]interface{}{
			"plan_id":        plan.Id,
			"user_id":        plan.UserId,
			"plan_data":      planData,
			"status":         plan.Status,
			"duration_weeks": durationWeeks,
			"training_goal":  trainingGoal,
			"start_date":     plan.StartDate.AsTime().Format(dateFormat),
			"end_date":       plan.EndDate.AsTime().Format(dateFormat),
		}
	}
	response := map[string]interface{}{
		"status": "ok",
		"plans":  plans,
		"total":  resp.Total,
	}
	writeJSON(w, response)
}
func unmarshalPlanData(planDataProto *trainingpb.PlanData) (map[string]interface{}, error) {
	if planDataProto == nil {
		return map[string]interface{}{}, nil
	}
	planDataJSON, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(planDataProto)
	if err != nil {
		return nil, err
	}
	var planData map[string]interface{}
	if err := json.Unmarshal(planDataJSON, &planData); err != nil {
		return nil, err
	}
	return planData, nil
}

// @Summary      Complete workout
// @Description  Marks a workout as completed with optional rating and feedback
// @Tags         Training
// @Accept       json
// @Produce      json
// @Param        request  body  object  required  "Workout completion data"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/training/complete [post]
func (g *gateway) completeWorkoutHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	var req completeWorkoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.log.Error("Failed to decode complete workout request", zap.Error(err))
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	client, err := g.getTrainingClient()
	if err != nil {
		g.log.Error(errFailedToGetTrainingClient, zap.Error(err))
		writeErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	_, err = client.CompleteWorkout(r.Context(), &trainingpb.CompleteWorkoutRequest{
		UserId:    userID,
		PlanId:    req.PlanID,
		WorkoutId: req.WorkoutID,
		Rating:    req.Rating,
		Feedback:  req.Feedback,
	})
	if err != nil {
		g.log.Error("Failed to complete workout", zap.Error(err))
		httpCode, _ := grpcToHTTPStatus(err)
		writeErrorPage(w, httpCode)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok"})
}

// @Summary      Get training progress
// @Description  Retrieves training progress for the authenticated user
// @Tags         Training
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/training/progress [get]
func (g *gateway) getProgressHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	client, err := g.getTrainingClient()
	if err != nil {
		g.log.Error(errFailedToGetTrainingClient, zap.Error(err))
		writeErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	_, err = client.GetProgress(r.Context(), &trainingpb.GetProgressRequest{
		UserId: userID,
	})
	if err != nil {
		g.log.Error("Failed to get progress", zap.Error(err))
		httpCode, _ := grpcToHTTPStatus(err)
		writeErrorPage(w, httpCode)
		return
	}
	writeJSON(w, map[string]interface{}{"status": "ok"})
}

// @Summary      Get training plan
// @Description  Retrieves a specific training plan by ID
// @Tags         Training
// @Produce      json
// @Param        plan_id  path  string  true  "Training plan ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/training/plans/{plan_id} [get]
func (g *gateway) getPlanHandler(w http.ResponseWriter, r *http.Request) {
	planID := chi.URLParam(r, "plan_id")
	if planID == "" {
		g.log.Error("Missing plan_id in request")
		writeErrorPage(w, http.StatusBadRequest)
		return
	}
	client, err := g.getTrainingClient()
	if err != nil {
		g.log.Error(errFailedToGetTrainingClient, zap.Error(err))
		writeErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	resp, err := client.GetPlan(r.Context(), &trainingpb.GetPlanRequest{
		PlanId: planID,
	})
	if err != nil {
		g.log.Error("Failed to get plan", zap.Error(err))
		httpCode, _ := grpcToHTTPStatus(err)
		writeErrorPage(w, httpCode)
		return
	}
	planDataMap, err := unmarshalPlanData(resp.GetPlanData())
	if err != nil {
		g.log.Error(msgUnmarshalPlanData, zap.Error(err))
		writeErrorPage(w, http.StatusInternalServerError)
		return
	}
	planDataMap["plan_id"] = resp.GetId()
	planDataMap["user_id"] = resp.GetUserId()
	planDataMap["status"] = resp.GetStatus()
	if resp.GetStartDate() != nil {
		planDataMap["start_date"] = resp.GetStartDate().AsTime().Format(dateFormat)
	}
	if resp.GetEndDate() != nil {
		planDataMap["end_date"] = resp.GetEndDate().AsTime().Format(dateFormat)
	}
	writeJSON(w, map[string]interface{}{
		"status":    "ok",
		"plan_id":   resp.GetId(),
		"plan_data": planDataMap,
	})
}

// @Summary      Get user achievements
// @Description  Retrieves achievements for the authenticated user
// @Tags         Training
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/achievements [get]
func (g *gateway) getAchievementsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	resp, err := g.userClient.GetAchievements(r.Context(), &userpb.GetAchievementsRequest{
		UserId: userID,
	})
	if err != nil {
		g.log.Error("Failed to get achievements", zap.Error(err))
		httpCode, _ := grpcToHTTPStatus(err)
		writeErrorPage(w, httpCode)
		return
	}
	writeJSON(w, resp)
}

// @Summary      Get plan generation status
// @Description  Returns the current plan generation status, next update date and whether a manual update is allowed
// @Tags         Plan
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/plan/status [get]
func (g *gateway) getPlanStatusHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	row, err := g.repo.GetPlanGeneration(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to get plan generation status", zap.Error(err), zap.String("user_id", userID))
		writeErrorPage(w, http.StatusInternalServerError)
		return
	}
	canUpdate := false
	var nextUpdate string
	if row != nil {
		if row.NextUpdateAt.Valid {
			nextUpdate = row.NextUpdateAt.Time.Format(time.RFC3339)
			canUpdate = !row.NextUpdateAt.Time.After(time.Now())
		}
		if row.Status == "ready" && row.NextUpdateAt.Valid && row.NextUpdateAt.Time.After(time.Now()) {
			canUpdate = false
		}
	}
	writeJSON(w, map[string]interface{}{
		"status":       "ok",
		"plan_status":  rowStatusOrNil(row),
		"plan_id":      rowPlanIDOrNil(row),
		"generated_at": rowGeneratedAtOrNil(row),
		"next_update":  nextUpdate,
		"can_update":   canUpdate,
	})
}

// @Summary      Request manual plan update
// @Description  Triggers a new plan generation if the 24h cooldown has passed
// @Tags         Plan
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      409  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /api/v1/plan/update [post]
func (g *gateway) requestPlanUpdateHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	can, err := g.repo.CanGeneratePlan(r.Context(), userID)
	if err != nil {
		g.log.Error("Failed to check plan generation cooldown", zap.Error(err), zap.String("user_id", userID))
		writeErrorPage(w, http.StatusInternalServerError)
		return
	}
	if !can {
		writeErrorPage(w, http.StatusTooManyRequests)
		return
	}
	if err := g.recordPlanStatus(r.Context(), userID, "generating", "", nil, nil, ""); err != nil {
		g.log.Warn("Failed to mark plan generation as generating", zap.Error(err), zap.String("user_id", userID))
	}
	client, err := g.getTrainingClient()
	if err != nil {
		g.log.Error(errFailedToGetTrainingClient, zap.Error(err))
		_ = g.recordPlanStatus(r.Context(), userID, "failed", "", nil, nil, "training service unavailable")
		writeErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	resp, err := client.GeneratePlan(r.Context(), &trainingpb.GeneratePlanRequest{
		UserId:         userID,
		Classification: "",
		Confidence:     0.8,
		DurationWeeks:  4,
		AvailableDays:  []int32{1, 3, 5},
	})
	if err != nil {
		g.log.Error("Manual plan generation failed", zap.Error(err), zap.String("user_id", userID))
		_ = g.recordPlanStatus(r.Context(), userID, "failed", "", nil, nil, err.Error())
		writeErrorPage(w, http.StatusServiceUnavailable)
		return
	}
	nextUpdate := time.Now().Add(24 * time.Hour)
	if err := g.recordPlanStatus(r.Context(), userID, "ready", resp.PlanId, nil, &nextUpdate, ""); err != nil {
		g.log.Warn("Failed to record plan generation status", zap.Error(err), zap.String("user_id", userID))
	}
	writeJSON(w, map[string]interface{}{
		"status":  "ok",
		"plan_id": resp.PlanId,
	})
}
func rowStatusOrNil(row *pgrepo.PlanGenerationRow) string {
	if row == nil {
		return ""
	}
	return row.Status
}
func rowPlanIDOrNil(row *pgrepo.PlanGenerationRow) string {
	if row == nil || !row.PlanID.Valid {
		return ""
	}
	return row.PlanID.String
}
func rowGeneratedAtOrNil(row *pgrepo.PlanGenerationRow) string {
	if row == nil || !row.GeneratedAt.Valid {
		return ""
	}
	return row.GeneratedAt.Time.Format(time.RFC3339)
}
func (g *gateway) recordPlanStatus(ctx context.Context, userID, status, planID string, generatedAt, nextUpdateAt *time.Time, errorMessage string) error {
	return g.repo.UpdatePlanGenerationStatus(ctx, userID, status, planID, generatedAt, nextUpdateAt, errorMessage)
}

