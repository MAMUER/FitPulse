// Пакет audit — аудит действий пользователей.
package audit

import (
	"encoding/json"
	"errors"
	"time"

	"go.uber.org/zap"
)

type EventType string

const (
	EventTypePIIAccess   EventType = "pii_access"
	EventTypePIIUpdate   EventType = "pii_update"
	EventTypePIIDelete   EventType = "pii_delete"
	EventTypePIIExport   EventType = "pii_export"
	EventTypeAuthSuccess EventType = "auth_success"
	EventTypeAuthFailure EventType = "auth_failure"
	EventTypeAdminAction EventType = "admin_action"
)

type FieldMask []string

func (f FieldMask) MarshalJSON() ([]byte, error) {
	if f == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(f))
}

type Event struct {
	Timestamp     time.Time              `json:"timestamp"`
	Service       string                 `json:"service"`
	EventType     EventType              `json:"event_type"`
	UserID        string                 `json:"user_id,omitempty"`
	ActorID       string                 `json:"actor_id,omitempty"`
	Action        string                 `json:"action"`
	Resource      string                 `json:"resource"`
	Fields        FieldMask              `json:"fields,omitempty"`
	Success       bool                   `json:"success"`
	Error         string                 `json:"error,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	CorrelationID string                 `json:"correlation_id,omitempty"`
}

type Logger interface {
	Log(event Event)
}

type ConsoleAuditLogger struct {
	logger *zap.Logger
}

func NewConsoleAuditLogger(logger *zap.Logger) *ConsoleAuditLogger {
	return &ConsoleAuditLogger{logger: logger}
}

func (a *ConsoleAuditLogger) Log(event Event) {
	if a.logger == nil {
		return
	}
	a.logger.Info("audit", zap.Any("event", event))
}

func NewEvent(service string, eventType EventType, action, resource string) Event {
	return Event{
		Timestamp: time.Now().UTC(),
		Service:   service,
		EventType: eventType,
		Action:    action,
		Resource:  resource,
		Success:   true,
		Metadata:  make(map[string]interface{}),
	}
}

func (e Event) WithUser(userID string) Event {
	e.UserID = userID
	return e
}

func (e Event) WithActor(actorID string) Event {
	e.ActorID = actorID
	return e
}

func (e Event) WithFields(fields ...string) Event {
	e.Fields = append(e.Fields, fields...)
	return e
}

func (e Event) WithCorrelationID(correlationID string) Event {
	e.CorrelationID = correlationID
	return e
}

func (e Event) WithError(err error) Event {
	if err != nil {
		e.Error = err.Error()
		e.Success = false
	}
	return e
}

func (e Event) WithMetadata(key string, value interface{}) Event {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
	return e
}

func (e Event) Validate() error {
	if e.Service == "" {
		return errors.New("audit event requires service")
	}
	if e.EventType == "" {
		return errors.New("audit event requires event_type")
	}
	if e.Action == "" {
		return errors.New("audit event requires action")
	}
	if e.Resource == "" {
		return errors.New("audit event requires resource")
	}
	return nil
}
