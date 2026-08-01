package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func setUpTestDB(t *testing.T) {
	t.Helper()
	db, err := sql.Open("pgx", CONN_STR)
	if err != nil {
		t.Fatalf("goose db open error: %v", err)
	}

	if err := goose.Up(db, "./migrations"); err != nil {
		t.Fatalf("goose up error: %v", err)
	}

	t.Cleanup(func() {
		if err := goose.Down(db, "./migrations"); err != nil {
			t.Errorf("goose down error: %v", err)
		}
		if err := db.Close(); err != nil {
			t.Errorf("goose db close error: %v", err)
		}
	})
}

const CTX_TX_NAME = "txname"

func openTestTx(t *testing.T, name string, isoLevel pgx.TxIsoLevel) (pgx.Tx, context.Context) {
	ctx := context.WithValue(context.Background(), CTX_TX_NAME, name)
	conn, err := openConn(ctx)
	if err != nil {
		t.Fatalf("%s open conn error: %v", name, err)
	}
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: isoLevel})
	if err != nil {
		t.Fatalf("%s begin tx error: %v", name, err)
	}

	t.Logf("%s Start", name)
	t.Cleanup(func() {
		t.Logf("%s End", name)
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			t.Errorf("%s rollback error: %v", name, err)
		}
		if err := conn.Close(ctx); err != nil {
			t.Errorf("%s close error: %v", name, err)
		}
	})

	return tx, ctx
}

func queryEntities[T any](t *testing.T, ctx context.Context, tx pgx.Tx, query string) []*T {
	t.Helper()
	txName := ctx.Value(CTX_TX_NAME).(string)
	rows, err := tx.Query(ctx, query)
	if err != nil {
		t.Fatalf("%s query error: %v", txName, err)
	}
	results, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[T])
	if err != nil {
		t.Fatalf("%s collect rows error: %v", txName, err)
	}
	return results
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
