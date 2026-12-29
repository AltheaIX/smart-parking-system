package domain

type ParkingBay struct {
	ID     int64  `db:"id" json:"-"`
	BayID  string `db:"bay_id" json:"bay_id"`
	Status string `db:"status" json:"status"`
}
