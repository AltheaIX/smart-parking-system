package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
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

func (t *TelemetryService) Ingest(msg domain.Message) error {
	parkingBay, err := t.parkingBayRepo.FindByBayId(msg.BayID)
	if err != nil {
		return err
	}

	if parkingBay == nil {
		return nil
	}

	parkingBay.Status = string(msg.Status)
	if err = t.parkingBayRepo.UpdateByBayId(*parkingBay); err != nil {
		return err
	}

	t.snapshotSvc.Save(parkingBay.BayID, parkingBay.Status)

	t.Broadcaster.Broadcast(msg)
	return nil
}
