package sql

import "testing"

func TestParseInsert(t *testing.T) {
	tokens := Tokenize("INSERT INTO users (name, age) VALUES ('bob', 25)")
	stmt, err := NewParser(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	ins, ok := stmt.(*InsertStmt)
	if !ok || ins.Table != "users" || ins.Columns[0] != "name" || ins.Values[1] != "25" {
		t.Fatalf("bad parse: %+v", ins)
	}
}

func TestParseSelect(t *testing.T) {
	tokens := Tokenize("SELECT name, age FROM users WHERE age > 20 AND name = 'bob'")
	stmt, err := NewParser(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	sel, ok := stmt.(*SelectStmt)
	if !ok || sel.Table != "users" || sel.Where.Column != "age" || sel.Where.And.Value != "bob" {
		t.Fatalf("bad parse: %+v", sel)
	}
}

func TestParseDelete(t *testing.T) {
	tokens := Tokenize("DELETE FROM users WHERE name = 'bob'")
	stmt, err := NewParser(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	del, ok := stmt.(*DeleteStmt)
	if !ok || del.Table != "users" || del.Where.Value != "bob" {
		t.Fatalf("bad parse: %+v", del)
	}
}
func TestScanAll(t *testing.T) {
	p, err := Open("scan_test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	tree := NewBTree(p)
	tree.Insert([]byte("a"), []byte("1"))
	tree.Insert([]byte("b"), []byte("2"))
	tree.Insert([]byte("c"), []byte("3"))

	keys, values := tree.ScanAll()
	if len(keys) != 3 || string(values[1]) != "2" {
		t.Fatalf("scan mismatch: %v %v", keys, values)
	}
}
