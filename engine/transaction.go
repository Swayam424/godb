package engine

import (
	"errors"
	"godb/storage"
)

var errTxClosed = errors.New("transaction already committed or rolled back")

type opRecord struct {
	op    byte // storage.OpInsert or storage.OpDelete
	table string
	row   map[string]string
	key   []byte // used for delete
}

type Transaction struct {
	db      *storage.Database
	pending []opRecord
	active  bool
}

func BeginTx(db *storage.Database) *Transaction {
	return &Transaction{db: db, active: true}
}

func (tx *Transaction) InsertRow(table string, row map[string]string) error {
	if !tx.active {
		return errTxClosed
	}
	tx.pending = append(tx.pending, opRecord{op: storage.OpInsert, table: table, row: row})
	return nil
}

func (tx *Transaction) DeleteRow(table string, key []byte) error {
	if !tx.active {
		return errTxClosed
	}
	tx.pending = append(tx.pending, opRecord{op: storage.OpDelete, table: table, key: key})
	return nil
}

func (tx *Transaction) Commit() error {
	if !tx.active {
		return errTxClosed
	}
	for _, rec := range tx.pending {
		var err error
		if rec.op == storage.OpInsert {
			err = tx.db.InsertRow(rec.table, rec.row)
		} else {
			err = tx.db.DeleteRow(rec.table, rec.key)
		}
		if err != nil {
			return err // partial commit possible here — real DBs fix this with a 2-phase WAL marker, noted below
		}
	}
	tx.active = false
	return nil
}

func (tx *Transaction) Rollback() error {
	tx.pending = nil
	tx.active = false
	return nil
}
