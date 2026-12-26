package model

import (
	"time"

	"github.com/google/uuid"
)

// Notificator represents a notification template.
type Notificator struct {
	ID        uuid.UUID
	Name      string
	Channel   string
	Template  string
	Subject   string
	Status    NotificatorStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NotificatorStatus represents the status of a notification template.
type NotificatorStatus int

const (
	NotificatorStatusUnspecified NotificatorStatus = iota
	NotificatorStatusActive
	NotificatorStatusInactive
	NotificatorStatusDeleted
)

// HealthStatus represents health check status.
type HealthStatus struct {
	Status string
}
