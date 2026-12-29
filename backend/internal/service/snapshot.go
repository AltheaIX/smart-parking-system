package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"bytes"
	"encoding/json/v2"
	"fmt"
	"sync"
)

type SnapshotService struct {
	parkingBayRepo repository.ParkingBayRepo

	cache   map[domain.BayID]domain.BayStatus
	mu      sync.RWMutex
	rawJSON []byte
	dirty   bool
}

func NewSnapshotService(parkingBayRepo repository.ParkingBayRepo) *SnapshotService {
	return &SnapshotService{
		parkingBayRepo: parkingBayRepo,
	}
}

func (s *SnapshotService) populate() error {
	parkingBays, err := s.parkingBayRepo.FindAll()
	if err != nil {
		return fmt.Errorf("fetch parking bays: %w", err)
	}

	nextCache := make(map[domain.BayID]domain.BayStatus, len(parkingBays))
	for _, parkingBay := range parkingBays {
		nextCache[domain.BayID(parkingBay.BayID)] = domain.BayStatus(parkingBay.Status)
	}

	s.mu.Lock()
	s.cache = nextCache
	s.dirty = true
	s.mu.Unlock()

	return nil
}

func (s *SnapshotService) Populate() error {
	err := s.populate()
	if err != nil {
		return fmt.Errorf("populate: %w", err)
	}
	_, err = s.JSON()
	if err != nil {
		return fmt.Errorf("JSON: %w", err)
	}

	return nil
}

func (s *SnapshotService) Save(bayId string, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cache == nil {
		s.cache = make(map[domain.BayID]domain.BayStatus)
	}

	s.cache[domain.BayID(bayId)] = domain.BayStatus(status)
	s.dirty = true
}

func (s *SnapshotService) Has(bayId string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.cache[domain.BayID(bayId)]
	return ok
}

func (s *SnapshotService) Compare(bayId string, compareStatus domain.BayStatus) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bayStatus, ok := s.cache[domain.BayID(bayId)]
	if !ok {
		return false, fmt.Errorf("parking bay %s not found", bayId)
	}

	return bayStatus == compareStatus, nil
}

func (s *SnapshotService) JSON() ([]byte, error) {
	s.mu.RLock()
	if !s.dirty && s.cache != nil {
		out := bytes.Clone(s.rawJSON)
		s.mu.RUnlock()
		return out, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.dirty && s.cache != nil {
		return bytes.Clone(s.rawJSON), nil
	}

	b, err := json.Marshal(s.cache)
	if err != nil {
		return nil, err
	}
	s.rawJSON = b
	s.dirty = false
	return bytes.Clone(b), nil
}
