package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"bytes"
	"encoding/json/v2"
	"fmt"
	"sync"
	"testing"
)

type stubParkingBayRepo struct{}

func (s stubParkingBayRepo) FindAll() ([]domain.ParkingBay, error) {
	//TODO implement me
	panic("implement me")
}

func (s stubParkingBayRepo) FindByBayId(bayID string) (*domain.ParkingBay, error) {
	//TODO implement me
	panic("implement me")
}

func (s stubParkingBayRepo) UpdateByBayId(bay domain.ParkingBay) error {
	//TODO implement me
	panic("implement me")
}

func TestSnapshotService_SaveAndJSON(t *testing.T) {
	var repo repository.ParkingBayRepo = &stubParkingBayRepo{}
	svc := NewSnapshotService(repo)

	svc.Save("A1", "occupied")
	svc.Save("A2", "free")

	got, err := svc.JSON()
	if err != nil {
		t.Fatalf("JSON() unexpected error: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("failed to unmarshal JSON output %q: %v", string(got), err)
	}

	want := map[string]string{
		"A1": "occupied",
		"A2": "free",
	}
	if len(decoded) != len(want) {
		t.Fatalf("got %d entries (%v), want %d (%v)", len(decoded), decoded, len(want), want)
	}
	for k, wantVal := range want {
		if gotVal := decoded[k]; gotVal != wantVal {
			t.Errorf("bay %q = %q, want %q", k, gotVal, wantVal)
		}
	}
}

func TestSnapshotService_SaveOverwritesExistingBay(t *testing.T) {
	svc := NewSnapshotService(&stubParkingBayRepo{})

	svc.Save("B1", "free")
	svc.Save("B1", "occupied")

	got, err := svc.JSON()
	if err != nil {
		t.Fatalf("JSON() unexpected error: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("failed to unmarshal JSON output: %v", err)
	}

	if decoded["B1"] != "occupied" {
		t.Errorf("bay B1 = %q, want %q", decoded["B1"], "occupied")
	}
}

func TestSnapshotService_JSONReturnsClonedSlice(t *testing.T) {
	svc := NewSnapshotService(&stubParkingBayRepo{})
	svc.Save("C1", "free")

	first, err := svc.JSON()
	if err != nil {
		t.Fatalf("first JSON() error: %v", err)
	}

	// Mutate the returned byte slice and verify internal cache is unaffected.
	for i := range first {
		first[i] = 'X'
	}

	second, err := svc.JSON()
	if err != nil {
		t.Fatalf("second JSON() error: %v", err)
	}
	if bytes.Contains(second, []byte("X")) {
		t.Fatalf("mutating returned slice corrupted subsequent JSON() output: %s", string(second))
	}
}

func TestSnapshotService_ConcurrentSaveAndJSON(t *testing.T) {
	svc := NewSnapshotService(&stubParkingBayRepo{})

	const goroutines = 16
	const iterations = 100

	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			bayID := fmt.Sprintf("BAY-%d", id)
			for i := range iterations {
				status := "free"
				if i%2 == 0 {
					status = "occupied"
				}
				svc.Save(bayID, status)
				if _, err := svc.JSON(); err != nil {
					t.Errorf("goroutine %d iter %d JSON() error: %v", id, i, err)
				}
			}
		}(g)
	}
	wg.Wait()

	finalBytes, err := svc.JSON()
	if err != nil {
		t.Fatalf("final JSON() error: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(finalBytes, &decoded); err != nil {
		t.Fatalf("final JSON unmarshal failed: %v", err)
	}

	if len(decoded) != goroutines {
		t.Errorf("got %d bays, want %d", len(decoded), goroutines)
	}
}

func TestSnapshotService_ConcurrentHasAndSave(t *testing.T) {
	svc := NewSnapshotService(&stubParkingBayRepo{})
	svc.Save("A1", "free")

	const readers = 8
	const writers = 4
	const iterations = 200

	var wg sync.WaitGroup

	for r := range readers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("A%d", id%4+1)
			for range iterations {
				_ = svc.Has(key)
			}
		}(r)
	}

	for w := range writers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("A%d", id+1)
			for i := range iterations {
				status := "free"
				if i%2 == 0 {
					status = "occupied"
				}
				svc.Save(key, status)
			}
		}(w)
	}

	wg.Wait()
}

func TestSnapshotService_ConcurrentCompareAndSave(t *testing.T) {
	svc := NewSnapshotService(&stubParkingBayRepo{})
	svc.Save("A1", "free")

	const readers = 8
	const writers = 4
	const iterations = 200

	var wg sync.WaitGroup

	for r := range readers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Include "A9" to exercise the missing-key error path alongside existing bays.
			key := "A9"
			if id%4 != 0 {
				key = fmt.Sprintf("A%d", id%4+1)
			}
			for i := range iterations {
				target := domain.BayStatus("free")
				if i%2 == 0 {
					target = domain.BayStatus("occupied")
				}
				_, _ = svc.Compare(key, target)
			}
		}(r)
	}

	for w := range writers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("A%d", id+1)
			for i := range iterations {
				status := "free"
				if i%2 == 0 {
					status = "occupied"
				}
				svc.Save(key, status)
			}
		}(w)
	}

	wg.Wait()
}
