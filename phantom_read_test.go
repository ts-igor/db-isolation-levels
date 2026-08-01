package main

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestPhantomRead(t *testing.T) {
	setUpTestDB(t)
	tx1, ctx1 := openTestTx(t, "TX1", pgx.ReadCommitted)
	tx2, ctx2 := openTestTx(t, "TX2", pgx.ReadCommitted)

	warehouses := queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	t.Logf("1) TX1 read: %s", sliceString(t, warehouses))

	tx2.Exec(ctx2, "INSERT INTO warehouse (name, location) VALUES ('New Warehouse', 'Berlin')")
	if err := tx2.Commit(ctx2); err != nil {
		t.Fatal(err)
	}
	t.Logf("2) TX2 inserted new warehouse and committed")

	warehouses = queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	t.Logf("3) TX1 read: %s", sliceString(t, warehouses))
}

// "repeatable read" works not with every DB, Postgres and MySQL do not allow phantom reads
// even on that isolation level. With other DBs, use "serializable"
func TestPhantomRead_FixWithHigherIsolationLevel(t *testing.T) {
	setUpTestDB(t)
	tx1, ctx1 := openTestTx(t, "TX1", pgx.RepeatableRead)
	tx2, ctx2 := openTestTx(t, "TX2", pgx.ReadCommitted)

	warehouses := queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	t.Logf("1) TX1 read: %s", sliceString(t, warehouses))

	tx2.Exec(ctx2, "INSERT INTO warehouse (name, location) VALUES ('New Warehouse', 'Berlin')")
	if err := tx2.Commit(ctx2); err != nil {
		t.Fatal(err)
	}
	t.Logf("2) TX2 inserted new warehouse and committed")

	warehouses = queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	t.Logf("3) TX1 read: %s", sliceString(t, warehouses))
}
