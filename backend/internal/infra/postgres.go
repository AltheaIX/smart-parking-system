package infra

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

func NewPostgresConn(pgdsn string) *pgx.Conn {
	db, err := pgx.Connect2(context.Background(), pgdsn, pgx.ConnectOptions2{})
	if err != nil {
		log.Fatal(err)
		return nil
	}

	return db
}
