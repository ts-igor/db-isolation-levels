package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

const (
	CONN_STR = "postgres://postgres:postgres@localhost:5432/db_isolation_levels"
)

func openConn(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, CONN_STR)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func main() {
	ctx := context.Background()
	conn, err := openConn(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	if err := conn.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to the database")
}
