package engine

import (
	"testing"

	"godb/storage"
)

func TestTransactionCommit(t *testing.T) {
	db, err := storage.OpenDatabase("tx1.db", "tx1.wal")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	tx := BeginTx(db)
	tx.InsertRow("users", map[string]string{"name": "carl"})
	tx.InsertRow("users", map[string]string{"name": "dana"})

	rows := db.ScanTable("users")
	if len(rows) != 0 {
		t.Fatal("rows should not exist before commit")
	}

	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	rows = db.ScanTable("users")
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows after commit, got %d", len(rows))
	}
}

func TestTransactionRollback(t *testing.T) {
	db, err := storage.OpenDatabase("tx2.db", "tx2.wal")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	tx := BeginTx(db)
	tx.InsertRow("users", map[string]string{"name": "eve"})
	tx.Rollback()

	rows := db.ScanTable("users")
	if len(rows) != 0 {
		t.Fatalf("expected 0 rows after rollback, got %d", len(rows))
	}
}
