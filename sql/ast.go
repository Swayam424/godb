package sql

type InsertStmt struct {
	Table   string
	Columns []string
	Values  []string
}

type SelectStmt struct {
	Table   string
	Columns []string
	Where   *Condition
}

type DeleteStmt struct {
	Table string
	Where *Condition
}

type Condition struct {
	Column   string
	Operator string
	Value    string
	And      *Condition // chained AND condition, nil if none
}
