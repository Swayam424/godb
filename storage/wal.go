package storage

import (
	"encoding/binary"
	"os"
)

const (
	OpInsert = 1
	OpDelete = 2
)

type WAL struct {
	file *os.File
}

func OpenWAL(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &WAL{file: f}, nil
}

// AppendRow logs: op, tableLen+table, keyLen+key, valueLen+value
func (w *WAL) AppendRow(op byte, table string, key, value []byte) error {
	buf := make([]byte, 0, 8+len(table)+len(key)+len(value))
	buf = append(buf, op)

	buf = appendLenPrefixed(buf, []byte(table))
	buf = appendLenPrefixed(buf, key)
	buf = appendLenPrefixed(buf, value)

	if _, err := w.file.Write(buf); err != nil {
		return err
	}
	return w.file.Sync()
}

func appendLenPrefixed(buf, data []byte) []byte {
	lenBuf := make([]byte, 2)
	binary.LittleEndian.PutUint16(lenBuf, uint16(len(data)))
	buf = append(buf, lenBuf...)
	buf = append(buf, data...)
	return buf
}

// ReplayInto reads the WAL and rebuilds all tables inside db.
func (w *WAL) ReplayInto(db *Database) error {
	data, err := os.ReadFile(w.file.Name())
	if err != nil {
		return err
	}
	offset := 0
	for offset < len(data) {
		op := data[offset]
		offset++

		table, n := readLenPrefixed(data, offset)
		offset = n
		key, n2 := readLenPrefixed(data, offset)
		offset = n2
		value, n3 := readLenPrefixed(data, offset)
		offset = n3

		t := db.CreateTable(string(table))
		if op == OpInsert {
			t.tree.Insert(key, value)
			// keep nextRowID ahead of replayed rows
			if len(key) == 8 {
				id := decodeRowID(key)
				if id+1 > t.nextRowID {
					t.nextRowID = id + 1
				}
			}
		} else if op == OpDelete {
			t.tree.Delete(key)
		}
	}
	return nil
}

func readLenPrefixed(data []byte, offset int) ([]byte, int) {
	l := binary.LittleEndian.Uint16(data[offset:])
	offset += 2
	val := data[offset : offset+int(l)]
	offset += int(l)
	return val, offset
}

func decodeRowID(b []byte) uint64 {
	var id uint64
	for i := 0; i < 8; i++ {
		id = (id << 8) | uint64(b[i])
	}
	return id
}

func (w *WAL) Close() error {
	return w.file.Close()
}
