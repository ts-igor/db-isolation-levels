package main

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestNonRepeatableRead(t *testing.T) {
	if err := setUpTestDB(t); err != nil {
		t.Fatal(err)
	}

	tx1, ctx1, rollback1, err := openTestTx(t, "TX1", pgx.ReadCommitted)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback1()
	tx2, ctx2, rollback2, err := openTestTx(t, "TX2", pgx.ReadCommitted)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback2()

	// TX1 first read
	warehouses, err := queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("1) TX1: %s", sliceString(t, warehouses))

	// Execute the update in TX2 and commit it
	_, err = tx2.Exec(ctx2, "UPDATE warehouse SET name = 'UPDATED' WHERE id = 1")
	if err != nil {
		t.Fatal(err)
	}
	if err := tx2.Commit(ctx2); err != nil {
		t.Fatal(err)
	}
	t.Logf("2) TX2: update executed and committed")

	// Re-read the warehouse data in TX1 after TX2 commits and see the updated value
	warehouses, err = queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("3) TX1: %s", sliceString(t, warehouses))
}

func TestNonRepeatableRead_FixWithRepeatableReadIsolationLevel(t *testing.T) {
	if err := setUpTestDB(t); err != nil {
		t.Fatal(err)
	}

	tx1, ctx1, rollback1, err := openTestTx(t, "TX1", pgx.RepeatableRead)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback1()
	tx2, ctx2, rollback2, err := openTestTx(t, "TX2", pgx.ReadCommitted)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback2()

	// TX1 first read
	warehouses, err := queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("1) TX1: %s", sliceString(t, warehouses))

	// Execute the update in TX2 and commit it
	_, err = tx2.Exec(ctx2, "UPDATE warehouse SET name = 'CW Updated' WHERE id = 1")
	if err != nil {
		t.Fatal(err)
	}
	if err := tx2.Commit(ctx2); err != nil {
		t.Fatal(err)
	}
	t.Logf("2) TX2: update executed (ID 1 Name -> CW Updated) and committed")

	// Re-read the warehouse data in TX1 after TX2 commits and see the initial value from the first read
	warehouses, err = queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("3) TX1: %s", sliceString(t, warehouses))

	// Try to update the warehouse data in TX1
	_, err = tx1.Exec(ctx1, "UPDATE warehouse SET name = 'CW Updated TX1' WHERE id = 1")
	if err == nil {
		t.Fatal("TX1: update should fail due to Repeatable Read isolation level")
	}
	t.Logf("4) TX1: tried update (ID 1 Name -> CW Updated TX1) but failed due to concurrent update error: %v", err)

}

func TestNonRepeatableRead_FixWithLockForUpdate(t *testing.T) {
	if err := setUpTestDB(t); err != nil {
		t.Fatal(err)
	}

	tx1, ctx1, rollback1, err := openTestTx(t, "TX1", pgx.RepeatableRead)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback1()
	tx2, ctx2, rollback2, err := openTestTx(t, "TX2", pgx.ReadCommitted)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback2()

	// TX1 first read
	// Not good to lock the whole table but for this test it's okay
	warehouses, err := queryEntities[Warehouse](t, ctx1, tx1, "SELECT * FROM warehouse ORDER BY id FOR UPDATE")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("1) TX1: %s", sliceString(t, warehouses))

	// TX2 update in parallel, will be blocked until TX1 commits
	tx2Result := make(chan error)
	go func() {
		// Execute the update in TX2 and commit it
		_, err = tx2.Exec(ctx2, "UPDATE warehouse SET name = 'CW Updated' WHERE id = 1")
		if err != nil {
			tx2Result <- err
			return
		}
		if err := tx2.Commit(ctx2); err != nil {
			tx2Result <- err
			return
		}
		t.Logf("3) TX2: update executed (ID 1 Name -> CW Updated) and committed")
		tx2Result <- nil
	}()

	// Try to update the warehouse data in TX1
	_, err = tx1.Exec(ctx1, "UPDATE warehouse SET name = 'CW Updated TX1' WHERE id = 1")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("2) TX1: update executed (ID 1 Name -> CW Updated TX1) and committed")
	if err := tx1.Commit(ctx1); err != nil {
		t.Fatal(err)
	}
	if err := <-tx2Result; err != nil {
		t.Fatal(err)
	}
}
