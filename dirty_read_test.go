package main

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

// Doesn't work on PostgreSQL, it does not support read uncommitted isolation level
func TestDirtyRead(t *testing.T) {
	setUpTestDB(t)
	tx1, ctx1 := openTestTx(t, "TX1", pgx.ReadUncommitted)
	tx2, ctx2 := openTestTx(t, "TX2", pgx.ReadUncommitted)

	// TX1 first read
	warehouses := queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse")
	t.Logf("1) TX1: %s", sliceString(t, warehouses))

	// Execute the update in TX2 without committing
	_, err := tx2.Exec(ctx2, "UPDATE warehouse SET name = 'UPDATED' WHERE id = 1")
	if err != nil {
		t.Fatalf("TX2 update error: %v", err)
	}
	t.Logf("2) TX2: update executed without commit")

	// Re-read the warehouse data in TX1
	// In PostgreSQL, read uncommitted isolation level doesn't even work, it behaves like read committed
	// Here, we expect to see the updated data immediately but we don't see it in Postgres until TX2 commits
	warehouses = queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse")
	t.Logf("3) TX1: %s", sliceString(t, warehouses))
}

// To fix dirty read, just use "read committed" isolation level or higher,
// "read committed" is the default level in most databases
