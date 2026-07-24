package storage

type Table struct {
	tree      *BTree
	nextRowID uint64
}

type Database struct {
	pager  *Pager
	wal    *WAL
	tables map[string]*Table
}

func OpenDatabase(dataPath, walPath string) (*Database, error) {
	pager, err := Open(dataPath)
	if err != nil {
		return nil, err
	}
	wal, err := OpenWAL(walPath)
	if err != nil {
		return nil, err
	}
	db := &Database{pager: pager, wal: wal, tables: make(map[string]*Table)}

	if err := wal.ReplayInto(db); err != nil {
		return nil, err
	}
	return db, nil
}

func (db *Database) CreateTable(name string) *Table {
	if t, ok := db.tables[name]; ok {
		return t
	}
	t := &Table{tree: NewBTree(db.pager)}
	db.tables[name] = t
	return t
}

func (db *Database) InsertRow(table string, row map[string]string) error {
	t := db.CreateTable(table)
	rowID := t.nextRowID
	t.nextRowID++

	key := encodeRowID(rowID)
	value := EncodeRow(row)

	if err := db.wal.AppendRow(OpInsert, table, key, value); err != nil {
		return err
	}
	return t.tree.Insert(key, value)
}

func (db *Database) ScanTable(table string) []map[string]string {
	t, ok := db.tables[table]
	if !ok {
		return nil
	}
	_, values := t.tree.ScanAll()
	rows := make([]map[string]string, 0, len(values))
	for _, v := range values {
		rows = append(rows, DecodeRow(v))
	}
	return rows
}

func (db *Database) DeleteRow(table string, key []byte) error {
	t, ok := db.tables[table]
	if !ok {
		return nil
	}
	if err := db.wal.AppendRow(OpDelete, table, key, nil); err != nil {
		return err
	}
	return t.tree.Delete(key)
}

func (db *Database) Close() error {
	db.wal.Close()
	return db.pager.Close()
}

func encodeRowID(id uint64) []byte {
	b := make([]byte, 8)
	for i := 0; i < 8; i++ {
		b[7-i] = byte(id >> (8 * i))
	}
	return b
}
func (db *Database) ScanTableWithKeys(table string) ([][]byte, [][]byte) {
	t, ok := db.tables[table]
	if !ok {
		return nil, nil
	}
	return t.tree.ScanAll()
}
