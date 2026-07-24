package engine

import (
	"testing"

	"godb/sql"
	"godb/storage"
)

func run(db *storage.Database, query string) (interface{}, error) {
	tokens := sql.Tokenize(query)
	stmt, err := sql.NewParser(tokens).Parse()
	if err != nil {
		return nil, err
	}
	return Execute(db, stmt)
}

func TestEndToEnd(t *testing.T) {
	db, err := storage.OpenDatabase("e2e.db", "e2e.wal")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := run(db, "INSERT INTO users (name, age) VALUES ('bob', 25)"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(db, "INSERT INTO users (name, age) VALUES ('amy', 30)"); err != nil {
		t.Fatal(err)
	}

	result, err := run(db, "SELECT * FROM users WHERE age > 26")
	if err != nil {
		t.Fatal(err)
	}
	rows := result.([]map[string]string)
	if len(rows) != 1 || rows[0]["name"] != "amy" {
		t.Fatalf("bad select: %v", rows)
	}

	if _, err := run(db, "DELETE FROM users WHERE name = 'amy'"); err != nil {
		t.Fatal(err)
	}
	result2, _ := run(db, "SELECT * FROM users")
	rows2 := result2.([]map[string]string)
	if len(rows2) != 1 || rows2[0]["name"] != "bob" {
		t.Fatalf("bad after delete: %v", rows2)
	}
}
