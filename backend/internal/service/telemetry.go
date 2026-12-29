package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"errors"
)

type Broadcaster interface {
	Broadcast(msg domain.Message)
}

type TelemetryService struct {
	parkingBayRepo repository.ParkingBayRepo
	snapshotSvc    *SnapshotService
	Broadcaster    Broadcaster
}

func NewTelemetryService(
	parkingBayRepo repository.ParkingBayRepo,
	snapshotSvc *SnapshotService,
	broadcaster Broadcaster,
) *TelemetryService {
	return &TelemetryService{
		parkingBayRepo: parkingBayRepo,
		snapshotSvc:    snapshotSvc,
		Broadcaster:    broadcaster,
	}
}

var ErrNotExistBayID = errors.New("bay_id not exist")

func (t *TelemetryService) processInCache(msg *domain.Message) (*domain.ParkingBay, error) {
	parkingBay := &domain.ParkingBay{
		BayID:  msg.BayID,
		Status: string(msg.Status),
	}

	if err := t.parkingBayRepo.UpdateByBayId(*parkingBay); err != nil {
		return nil, err
	}

	msg.EventType = "message"
	return parkingBay, nil
}

func (t *TelemetryService) processOutCache(msg *domain.Message) (*domain.ParkingBay, error) {
	var err error

	parkingBay, err := t.parkingBayRepo.FindByBayId(msg.BayID)
	if err != nil {
		return nil, err
	}

	if parkingBay == nil {
		return nil, ErrNotExistBayID
	}

	parkingBay.Status = string(msg.Status)
	if err = t.parkingBayRepo.UpdateByBayId(*parkingBay); err != nil {
		return nil, err
	}

	msg.EventType = "add"
	return parkingBay, nil
}

func (t *TelemetryService) Ingest(msg domain.Message) error {
	var inCache bool
	var err error
	var parkingBay = new(domain.ParkingBay)

	if t.snapshotSvc.Has(msg.BayID) {
		inCache = true
	}

	if inCache {
		bayStatus, err := t.snapshotSvc.Compare(msg.BayID, msg.Status)
		if err != nil {
			return err
		}

		if bayStatus {
			return nil
		}

		parkingBay, err = t.processInCache(&msg)
		if err != nil {
			return err
		}
	} else {
		parkingBay, err = t.processOutCache(&msg)
		if err != nil {
			if errors.Is(err, ErrNotExistBayID) {
				return nil
			}

			return err
		}
	}

	t.snapshotSvc.Save(parkingBay.BayID, parkingBay.Status)

	t.Broadcaster.Broadcast(msg)
	return nil
}
