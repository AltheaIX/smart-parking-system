package repository

import (
	"backend/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type ParkingBayRepo interface {
	FindAll() ([]domain.ParkingBay, error)
	FindByBayId(bayID string) (*domain.ParkingBay, error)
	UpdateByBayId(bay domain.ParkingBay) error
}

type ParkingBay struct {
	db *pgx.Conn
}

func NewParkingBayRepository(db *pgx.Conn) ParkingBayRepo {
	return &ParkingBay{
		db: db,
	}
}

func (p *ParkingBay) FindAll() ([]domain.ParkingBay, error) {
	var parkingBays []domain.ParkingBay

	rows, err := p.db.Query(context.Background(), "SELECT id, bay_id, status FROM parking_bay")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var parkingBay domain.ParkingBay
		err = rows.Scan(&parkingBay.ID, &parkingBay.BayID, &parkingBay.Status)
		if err != nil {
			return nil, err
		}

		parkingBays = append(parkingBays, parkingBay)
	}

	return parkingBays, nil
}

func (p *ParkingBay) FindByBayId(bayID string) (*domain.ParkingBay, error) {
	parkingBay := domain.ParkingBay{}

	err := p.db.QueryRow(
		context.Background(),
		"SELECT id, bay_id, status FROM parking_bay WHERE bay_id=$1",
		bayID,
	).Scan(&parkingBay.ID, &parkingBay.BayID, &parkingBay.Status)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &parkingBay, nil
}

func (p *ParkingBay) UpdateByBayId(bay domain.ParkingBay) error {
	_, err := p.db.Exec(
		context.Background(),
		"UPDATE parking_bay SET status=$1 WHERE bay_id=$2",
		bay.Status,
		bay.BayID,
	)
	return err
}
