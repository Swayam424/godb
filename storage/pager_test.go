package storage

import "testing"

func TestPager(t *testing.T) {
	p, err := Open("test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	pn := p.Allocate()
	data := make([]byte, PageSize)
	copy(data, []byte("hello page"))

	if err := p.WritePage(pn, data); err != nil {
		t.Fatal(err)
	}
	read, err := p.ReadPage(pn)
	if err != nil {
		t.Fatal(err)
	}
	if string(read[:10]) != "hello page" {
		t.Fatal("data mismatch")
	}
}
func TestLeafSerialize(t *testing.T) {
	keys := [][]byte{[]byte("a"), []byte("b")}
	values := [][]byte{[]byte("1"), []byte("2")}

	data := SerializeLeaf(keys, values)
	k2, v2 := DeserializeLeaf(data)

	if string(k2[0]) != "a" || string(v2[1]) != "2" {
		t.Fatal("leaf round-trip failed")
	}
}
func TestBTreeBasic(t *testing.T) {
	p, err := Open("bt_test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	tree := NewBTree(p)
	tree.Insert([]byte("apple"), []byte("fruit1"))
	tree.Insert([]byte("banana"), []byte("fruit2"))

	v, ok := tree.Get([]byte("apple"))
	if !ok || string(v) != "fruit1" {
		t.Fatal("apple lookup failed")
	}
	v, ok = tree.Get([]byte("banana"))
	if !ok || string(v) != "fruit2" {
		t.Fatal("banana lookup failed")
	}
	_, ok = tree.Get([]byte("cherry"))
	if ok {
		t.Fatal("expected cherry to be absent")
	}
}
func TestBTreeSplit(t *testing.T) {
	p, err := Open("split_test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	tree := NewBTree(p)
	words := []string{"apple", "banana", "cherry", "date", "egg", "fig", "grape", "honey"}
	for i, w := range words {
		tree.Insert([]byte(w), []byte{byte(i)})
	}

	for i, w := range words {
		v, ok := tree.Get([]byte(w))
		if !ok || v[0] != byte(i) {
			t.Fatalf("lookup failed for %s", w)
		}
	}
}
func TestBTreeDelete(t *testing.T) {
	p, err := Open("del_test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	tree := NewBTree(p)
	tree.Insert([]byte("apple"), []byte("1"))
	tree.Insert([]byte("banana"), []byte("2"))

	tree.Delete([]byte("apple"))

	if _, ok := tree.Get([]byte("apple")); ok {
		t.Fatal("apple should be deleted")
	}
	if v, ok := tree.Get([]byte("banana")); !ok || string(v) != "2" {
		t.Fatal("banana should still exist")
	}
}
func TestMultiTableDatabase(t *testing.T) {
	db, err := OpenDatabase("mt.db", "mt.wal")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.InsertRow("users", map[string]string{"name": "bob", "age": "25"})
	db.InsertRow("users", map[string]string{"name": "amy", "age": "30"})
	db.InsertRow("products", map[string]string{"title": "phone"})

	users := db.ScanTable("users")
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	products := db.ScanTable("products")
	if len(products) != 1 || products[0]["title"] != "phone" {
		t.Fatalf("bad products: %v", products)
	}
}
