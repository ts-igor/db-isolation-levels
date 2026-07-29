package main

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func setUpTestDB(t *testing.T) error {
	t.Helper()
	db, err := sql.Open("pgx", CONN_STR)
	if err != nil {
		return err
	}

	if err := goose.Up(db, "./migrations"); err != nil {
		return err
	}

	t.Cleanup(func() {
		if err := goose.Down(db, "./migrations"); err != nil {
			t.Error(err)
		}
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})

	return nil
}

func openTestTx(t *testing.T, name string, isoLevel pgx.TxIsoLevel) (pgx.Tx, context.Context, func() error, error) {
	ctx := context.WithValue(context.Background(), "txname", name)
	conn, err := openConn(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: isoLevel})
	if err != nil {
		return nil, nil, nil, err
	}

	t.Logf("%s Start", name)
	return tx, ctx, func() error {
		t.Logf("%s End", name)
		return tx.Rollback(ctx)
	}, nil
}

func queryEntities[T any](t *testing.T, ctx context.Context, tx pgx.Tx, query string) ([]*T, error) {
	t.Helper()
	rows, err := tx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	results, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[T])
	if err != nil {
		return nil, err
	}
	return results, nil
}

func sliceString[T interface{ String() string }](t *testing.T, slice []T) string {
	t.Helper()
	var s strings.Builder
	s.WriteString("[\n")
	for _, item := range slice {
		s.WriteString("  ")
		s.WriteString(item.String())
		s.WriteString("\n")
	}
	s.WriteString("]")
	return s.String()
}
