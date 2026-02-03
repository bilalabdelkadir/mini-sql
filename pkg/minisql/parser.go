package minisql

import (
	"fmt"
	"strings"
)

// Parse takes a raw SQL string and returns the appropriate statement.
func Parse(input string) (Statement, error) {
	input = strings.TrimSpace(input)
	upper := strings.ToUpper(input)

	switch {
	case strings.HasPrefix(upper, "CREATE TABLE"):
		return ParseCreateTable(input)
	case strings.HasPrefix(upper, "INSERT INTO"):
		return ParseInsert(input)
	case strings.HasPrefix(upper, "SELECT"):
		return ParseSelect(input)
	default:
		return nil, fmt.Errorf("unknown statement: %s", firstWord(input))
	}
}

// ParseCreateTable parses: CREATE TABLE tablename (col1, col2, ...)
func ParseCreateTable(input string) (CreateTableStatement, error) {
	upper := strings.ToUpper(input)
	if !strings.HasPrefix(upper, "CREATE TABLE") {
		return CreateTableStatement{}, fmt.Errorf("expected CREATE TABLE")
	}

	rest := strings.TrimSpace(input[len("CREATE TABLE"):])

	parenIdx := strings.Index(rest, "(")
	if parenIdx == -1 {
		return CreateTableStatement{}, fmt.Errorf("missing column list in CREATE TABLE")
	}

	tableName := strings.TrimSpace(rest[:parenIdx])
	if tableName == "" {
		return CreateTableStatement{}, fmt.Errorf("missing table name")
	}

	columns, err := extractParenList(rest[parenIdx:])
	if err != nil {
		return CreateTableStatement{}, fmt.Errorf("invalid column list: %w", err)
	}

	return CreateTableStatement{
		TableName: tableName,
		Columns:   columns,
	}, nil
}

// ParseInsert parses: INSERT INTO tablename (col1, col2) VALUES (val1, val2)
func ParseInsert(input string) (InsertStatement, error) {
	upper := strings.ToUpper(input)
	if !strings.HasPrefix(upper, "INSERT INTO") {
		return InsertStatement{}, fmt.Errorf("expected INSERT INTO")
	}

	rest := strings.TrimSpace(input[len("INSERT INTO"):])

	valuesIdx := strings.Index(strings.ToUpper(rest), "VALUES")
	if valuesIdx == -1 {
		return InsertStatement{}, fmt.Errorf("missing VALUES keyword")
	}

	leftPart := strings.TrimSpace(rest[:valuesIdx])
	rightPart := strings.TrimSpace(rest[valuesIdx+len("VALUES"):])

	parenIdx := strings.Index(leftPart, "(")
	if parenIdx == -1 {
		return InsertStatement{}, fmt.Errorf("missing column list")
	}

	tableName := strings.TrimSpace(leftPart[:parenIdx])
	if tableName == "" {
		return InsertStatement{}, fmt.Errorf("missing table name")
	}

	columns, err := extractParenList(leftPart[parenIdx:])
	if err != nil {
		return InsertStatement{}, fmt.Errorf("invalid column list: %w", err)
	}

	values, err := extractParenList(rightPart)
	if err != nil {
		return InsertStatement{}, fmt.Errorf("invalid value list: %w", err)
	}

	if len(columns) != len(values) {
		return InsertStatement{}, fmt.Errorf("column count (%d) does not match value count (%d)", len(columns), len(values))
	}

	return InsertStatement{
		TableName: tableName,
		Columns:   columns,
		Values:    values,
	}, nil
}

// ParseSelect parses: SELECT * FROM tablename or SELECT col1, col2 FROM tablename
func ParseSelect(input string) (SelectStatement, error) {
	upper := strings.ToUpper(input)
	if !strings.HasPrefix(upper, "SELECT") {
		return SelectStatement{}, fmt.Errorf("expected SELECT")
	}

	rest := strings.TrimSpace(input[len("SELECT"):])

	fromIdx := strings.Index(strings.ToUpper(rest), "FROM")
	if fromIdx == -1 {
		return SelectStatement{}, fmt.Errorf("missing FROM keyword")
	}

	columnPart := strings.TrimSpace(rest[:fromIdx])
	tablePart := strings.TrimSpace(rest[fromIdx+len("FROM"):])

	if tablePart == "" {
		return SelectStatement{}, fmt.Errorf("missing table name")
	}

	var columns []string
	if columnPart != "*" {
		for _, col := range strings.Split(columnPart, ",") {
			col = strings.TrimSpace(col)
			if col != "" {
				columns = append(columns, col)
			}
		}
	}

	return SelectStatement{
		TableName: tablePart,
		Columns:   columns,
	}, nil
}

func extractParenList(s string) ([]string, error) {
	s = strings.TrimSpace(s)

	if !strings.HasPrefix(s, "(") {
		return nil, fmt.Errorf("expected '('")
	}

	endIdx := strings.LastIndex(s, ")")
	if endIdx == -1 {
		return nil, fmt.Errorf("expected ')'")
	}

	inside := s[1:endIdx]
	parts := strings.Split(inside, ",")

	var items []string
	for _, p := range parts {
		item := strings.TrimSpace(p)
		if item != "" {
			items = append(items, item)
		}
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("empty list")
	}

	return items, nil
}

func firstWord(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}
