package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/MAMUER/project/api/gen/biometric"
	"github.com/MAMUER/project/internal/apperrors"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/domain/port"
	"github.com/MAMUER/project/internal/domain/service"
	"github.com/MAMUER/project/internal/logger"
)

// mockBiometricRepo — реализация port.BiometricRepository для тестов.
type mockBiometricRepo struct {
	createFn      func(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error)
	batchCreateFn func(ctx context.Context, records []*entity.BiometricRecord) (int, error)
	getByUserFn   func(ctx context.Context, userID, metricType string, limit, offset int) ([]*entity.BiometricRecord, error)
	getLatestFn   func(ctx context.Context, userID, metricType string) (*entity.BiometricRecord, error)
	updateFn      func(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error)
	deleteFn      func(ctx context.Context, id string) error
}

func (m *mockBiometricRepo) Create(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error) {
	if m.createFn != nil {
		return m.createFn(ctx, record)
	}
	return record, nil
}

func (m *mockBiometricRepo) BatchCreate(ctx context.Context, records []*entity.BiometricRecord) (int, error) {
	if m.batchCreateFn != nil {
		return m.batchCreateFn(ctx, records)
	}
	return len(records), nil
}

func (m *mockBiometricRepo) GetByUserID(ctx context.Context, userID, metricType string, limit, offset int) ([]*entity.BiometricRecord, error) {
	if m.getByUserFn != nil {
		return m.getByUserFn(ctx, userID, metricType, limit, offset)
	}
	return nil, nil
}

func (m *mockBiometricRepo) GetLatest(ctx context.Context, userID, metricType string) (*entity.BiometricRecord, error) {
	if m.getLatestFn != nil {
		return m.getLatestFn(ctx, userID, metricType)
	}
	return nil, apperrors.NotFound("record not found")
}

func (m *mockBiometricRepo) Update(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, record)
	}
	return record, nil
}

func (m *mockBiometricRepo) Delete(ctx context.Context, id string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

// mockProfileRepo — реализация port.ProfileRepository для тестов.
type mockProfileRepo struct {
	exists bool
	err    error
}

func (m *mockProfileRepo) GetProfile(ctx context.Context, userID string) (*entity.User, error) {
	return &entity.User{ID: userID}, nil
}

func (m *mockProfileRepo) UpdateProfile(ctx context.Context, userID, fullName string, goals, contraindications []string, nutrition string, sleepHours float32) error {
	return nil
}

func (m *mockProfileRepo) UserExists(ctx context.Context, userID string) (bool, error) {
	return m.exists, m.err
}

func (m *mockProfileRepo) CreateProfile(ctx context.Context, userID string) error { return nil }

func (m *mockProfileRepo) UpsertProfile(ctx context.Context, userID string, data *port.ProfileData) error {
	return nil
}

func (m *mockProfileRepo) SaveSurvey(ctx context.Context, userID string, survey map[string]interface{}, completed bool, completedAt *time.Time) error {
	return nil
}

func (m *mockProfileRepo) LoadSurvey(ctx context.Context, userID string) (map[string]interface{}, bool, *time.Time, error) {
	return nil, false, nil, nil
}

func newTestServer(repo port.BiometricRepository, profileRepo port.ProfileRepository, log *zap.Logger) *biometricServer {
	return &biometricServer{
		biometricSvc: service.NewBiometricService(repo),
		profileRepo:  profileRepo,
		log:          &logger.Logger{Logger: log},
		rabbitQueue:  nil,
	}
}

func TestBiometricServer_AddRecord_InvalidRequest(t *testing.T) {
	t.Run("empty user_id", func(t *testing.T) {
		log, err := zap.NewDevelopment()
		require.NoError(t, err)
		s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: true}, log)

		_, err = s.AddRecord(context.Background(), &pb.AddRecordRequest{
			UserId:     "",
			MetricType: "heart_rate",
			Value:      75.0,
		})
		require.Error(t, err)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})

	t.Run("negative value", func(t *testing.T) {
		log, err := zap.NewDevelopment()
		require.NoError(t, err)
		s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: true}, log)

		_, err = s.AddRecord(context.Background(), &pb.AddRecordRequest{
			UserId:     "user-123",
			MetricType: "heart_rate",
			Value:      -10.0,
		})
		require.Error(t, err)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})

	t.Run("heart_rate out of range", func(t *testing.T) {
		log, err := zap.NewDevelopment()
		require.NoError(t, err)
		s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: true}, log)

		_, err = s.AddRecord(context.Background(), &pb.AddRecordRequest{
			UserId:     "user-123",
			MetricType: "heart_rate",
			Value:      300.0,
		})
		require.Error(t, err)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})

	t.Run("spo2 out of range", func(t *testing.T) {
		log, err := zap.NewDevelopment()
		require.NoError(t, err)
		s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: true}, log)

		_, err = s.AddRecord(context.Background(), &pb.AddRecordRequest{
			UserId:     "user-123",
			MetricType: "spo2",
			Value:      60.0,
		})
		require.Error(t, err)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})
}

func TestBiometricServer_AddRecord_Success(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	repo := &mockBiometricRepo{
		createFn: func(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error) {
			record.ID = "generated-record-id"
			return record, nil
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	resp, err := s.AddRecord(context.Background(), &pb.AddRecordRequest{
		UserId:     "user-123",
		MetricType: "heart_rate",
		Value:      75.0,
		Timestamp:  &timestamppb.Timestamp{Seconds: 1700000000},
		DeviceType: "test",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Id)
}

func TestBiometricServer_AddRecord_RepoError(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	repo := &mockBiometricRepo{
		createFn: func(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error) {
			return nil, errors.New("db down")
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	_, err = s.AddRecord(context.Background(), &pb.AddRecordRequest{
		UserId:     "user-123",
		MetricType: "heart_rate",
		Value:      75.0,
		Timestamp:  &timestamppb.Timestamp{Seconds: 1700000000},
	})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
}

func TestBiometricServer_GetRecords_Success(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	repo := &mockBiometricRepo{
		getByUserFn: func(ctx context.Context, userID, metricType string, limit, offset int) ([]*entity.BiometricRecord, error) {
			return []*entity.BiometricRecord{
				{ID: "record-1", UserID: "user-123", MetricType: "heart_rate", Value: 75.0, Timestamp: time.Now(), DeviceType: "test"},
			}, nil
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	resp, err := s.GetRecords(context.Background(), &pb.GetRecordsRequest{
		UserId:     "user-123",
		MetricType: "heart_rate",
		Limit:      50,
		Offset:     0,
	})
	require.NoError(t, err)
	assert.Len(t, resp.Records, 1)
	assert.Equal(t, "record-1", resp.Records[0].Id)
}

func TestBiometricServer_GetRecords_QueryError(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	repo := &mockBiometricRepo{
		getByUserFn: func(ctx context.Context, userID, metricType string, limit, offset int) ([]*entity.BiometricRecord, error) {
			return nil, errors.New("query failed")
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	_, err = s.GetRecords(context.Background(), &pb.GetRecordsRequest{
		UserId:     "user-123",
		MetricType: "heart_rate",
	})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
}

func TestBiometricServer_GetLatest_Success(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	now := time.Now()
	repo := &mockBiometricRepo{
		getByUserFn: func(ctx context.Context, userID, metricType string, limit, offset int) ([]*entity.BiometricRecord, error) {
			return []*entity.BiometricRecord{
				{ID: "record-1", UserID: "user-123", MetricType: "heart_rate", Value: 75.0, Timestamp: now, DeviceType: "test"},
			}, nil
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	resp, err := s.GetLatest(context.Background(), &pb.GetLatestRequest{
		UserId:     "user-123",
		MetricType: "heart_rate",
	})
	require.NoError(t, err)
	assert.Equal(t, "record-1", resp.Id)
	assert.Equal(t, "heart_rate", resp.MetricType)
}

func TestBiometricServer_GetLatest_NotFound(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: true}, log)

	_, err = s.GetLatest(context.Background(), &pb.GetLatestRequest{
		UserId:     "user-123",
		MetricType: "heart_rate",
	})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}

func TestBiometricServer_BatchAddRecords_Success(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: true}, log)

	resp, err := s.BatchAddRecords(context.Background(), &pb.BatchAddRecordsRequest{
		UserId: "user-123",
		Records: []*pb.AddRecordRequest{
			{MetricType: "heart_rate", Value: 75.0, Timestamp: timestamppb.New(time.Now()), DeviceType: "test"},
			{MetricType: "spo2", Value: 98.0, Timestamp: timestamppb.New(time.Now()), DeviceType: "test"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int32(2), resp.Count)
}

func TestBiometricServer_BatchAddRecords_UserNotFound(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: false}, log)

	_, err = s.BatchAddRecords(context.Background(), &pb.BatchAddRecordsRequest{
		UserId:  "missing",
		Records: []*pb.AddRecordRequest{{MetricType: "heart_rate", Value: 75.0, Timestamp: timestamppb.New(time.Now())}},
	})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}

func TestBiometricServer_UpdateRecord_Success(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	now := time.Now()
	ts := timestamppb.New(now)
	repo := &mockBiometricRepo{
		updateFn: func(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error) {
			return record, nil
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	resp, err := s.UpdateRecord(context.Background(), &pb.UpdateRecordRequest{
		Id:         "record-1",
		Value:      80.0,
		DeviceType: "new-device",
		Timestamp:  ts,
	})
	require.NoError(t, err)
	assert.Equal(t, "record-1", resp.Id)
	assert.Equal(t, 80.0, resp.Value)
}

func TestBiometricServer_UpdateRecord_NotFound(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	repo := &mockBiometricRepo{
		updateFn: func(ctx context.Context, record *entity.BiometricRecord) (*entity.BiometricRecord, error) {
			return nil, apperrors.NotFound("record not found")
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	_, err = s.UpdateRecord(context.Background(), &pb.UpdateRecordRequest{
		Id:    "missing",
		Value: 80.0,
	})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}

func TestBiometricServer_DeleteRecord_Success(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	s := newTestServer(&mockBiometricRepo{}, &mockProfileRepo{exists: true}, log)

	_, err = s.DeleteRecord(context.Background(), &pb.DeleteRecordRequest{Id: "record-1"})
	require.NoError(t, err)
}

func TestBiometricServer_DeleteRecord_NotFound(t *testing.T) {
	log, err := zap.NewDevelopment()
	require.NoError(t, err)

	repo := &mockBiometricRepo{
		deleteFn: func(ctx context.Context, id string) error {
			return apperrors.NotFound("record not found")
		},
	}
	s := newTestServer(repo, &mockProfileRepo{exists: true}, log)

	_, err = s.DeleteRecord(context.Background(), &pb.DeleteRecordRequest{Id: "missing"})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}
