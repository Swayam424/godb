package engine

import (
	"fmt"
	"strconv"

	"godb/sql"
	"godb/storage"
)

func Execute(db *storage.Database, stmt interface{}) (interface{}, error) {
	switch s := stmt.(type) {
	case *sql.InsertStmt:
		row := make(map[string]string)
		for i, col := range s.Columns {
			row[col] = s.Values[i]
		}
		return nil, db.InsertRow(s.Table, row)

	case *sql.SelectStmt:
		rows := db.ScanTable(s.Table)
		var result []map[string]string
		for _, row := range rows {
			if s.Where == nil || matchCondition(row, s.Where) {
				result = append(result, projectColumns(row, s.Columns))
			}
		}
		return result, nil

	case *sql.DeleteStmt:
		// naive: full table isn't row-ID indexed here, so we need row IDs.
		// ScanTable doesn't return keys, so we re-scan via ScanAll on the tree directly.
		return nil, deleteMatching(db, s.Table, s.Where)

	default:
		return nil, fmt.Errorf("unsupported statement type")
	}
}

func matchCondition(row map[string]string, cond *sql.Condition) bool {
	val, ok := row[cond.Column]
	if !ok {
		return false
	}
	if !compare(val, cond.Operator, cond.Value) {
		return false
	}
	if cond.And != nil {
		return matchCondition(row, cond.And)
	}
	return true
}

func compare(a, op, b string) bool {
	// try numeric compare first
	af, aerr := strconv.ParseFloat(a, 64)
	bf, berr := strconv.ParseFloat(b, 64)
	if aerr == nil && berr == nil {
		switch op {
		case "=":
			return af == bf
		case ">":
			return af > bf
		case "<":
			return af < bf
		case ">=":
			return af >= bf
		case "<=":
			return af <= bf
		}
	}
	// fallback string compare
	switch op {
	case "=":
		return a == b
	}
	return false
}

func projectColumns(row map[string]string, cols []string) map[string]string {
	if len(cols) == 1 && cols[0] == "*" {
		return row
	}
	out := make(map[string]string)
	for _, c := range cols {
		out[c] = row[c]
	}
	return out
}

func deleteMatching(db *storage.Database, table string, where *sql.Condition) error {
	keys, values := db.ScanTableWithKeys(table)
	for i, v := range values {
		row := storage.DecodeRow(v)
		if where == nil || matchCondition(row, where) {
			if err := db.DeleteRow(table, keys[i]); err != nil {
				return err
			}
		}
	}
	return nil
}
