package minisql

// Statement represents any SQL statement.
type Statement interface {
	statementType() string
}

// CreateTableStatement represents a CREATE TABLE query.
type CreateTableStatement struct {
	TableName string
	Columns   []string
}

func (s CreateTableStatement) statementType() string { return "CREATE" }

// InsertStatement represents an INSERT INTO query.
type InsertStatement struct {
	TableName string
	Columns   []string
	Values    []string
}

func (s InsertStatement) statementType() string { return "INSERT" }

// SelectStatement represents a SELECT query.
type SelectStatement struct {
	TableName string
	Columns   []string // empty means SELECT *
}

func (s SelectStatement) statementType() string { return "SELECT" }

// Row represents a single row of data.
type Row map[string]string
