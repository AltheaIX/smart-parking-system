package domain

import "errors"

type BayStatus string

const (
	StatusFree     BayStatus = "free"
	StatusOccupied BayStatus = "occupied"
)

var ErrInvalidStatus = errors.New("invalid bay status")

type Message struct {
	EventType string    `json:"event_type"`
	BayID     string    `json:"bay_id"`
	Status    BayStatus `json:"status"`
}

func (s BayStatus) Validate() error {
	switch s {
	case StatusFree, StatusOccupied:
		return nil
	default:
		return ErrInvalidStatus
	}
}

func (m Message) Validate() error {
	if m.BayID == "" {
		return errors.New("bay_id is required")
	}
	return m.Status.Validate()
}
