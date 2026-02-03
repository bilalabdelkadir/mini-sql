package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/bilalabdelkadir/mini-sql/pkg/minisql"
)

const prompt = "mini-sql> "

// REPL runs the read-eval-print loop.
type REPL struct {
	executor *minisql.Executor
	reader   *bufio.Scanner
	writer   io.Writer
}

// NewREPL creates a new REPL with the given executor and I/O.
func NewREPL(exec *minisql.Executor, r io.Reader, w io.Writer) *REPL {
	return &REPL{
		executor: exec,
		reader:   bufio.NewScanner(r),
		writer:   w,
	}
}

// Run starts the REPL loop.
func (r *REPL) Run() error {
	r.print("Mini-SQL\n")
	r.print("Type 'exit' or 'quit' to exit.\n\n")

	for {
		r.print(prompt)

		if !r.reader.Scan() {
			break
		}

		input := strings.TrimSpace(r.reader.Text())
		if input == "" {
			continue
		}

		if r.isExitCommand(input) {
			r.print("Bye!\n")
			break
		}

		r.execute(input)
	}

	return r.reader.Err()
}

func (r *REPL) isExitCommand(input string) bool {
	lower := strings.ToLower(input)
	return lower == "exit" || lower == "quit" || lower == ".exit"
}

func (r *REPL) execute(input string) {
	stmt, err := minisql.Parse(input)
	if err != nil {
		r.printf("Error: %v\n", err)
		return
	}

	rows, err := r.executor.Execute(stmt)
	if err != nil {
		r.printf("Error: %v\n", err)
		return
	}

	switch stmt.(type) {
	case minisql.CreateTableStatement:
		r.print("Table created.\n")
	case minisql.InsertStatement:
		r.print("Row inserted.\n")
	case minisql.SelectStatement:
		r.printRows(rows)
	}
}

func (r *REPL) printRows(rows []minisql.Row) {
	if len(rows) == 0 {
		r.print("(0 rows)\n")
		return
	}

	var cols []string
	for col := range rows[0] {
		cols = append(cols, col)
	}

	widths := make(map[string]int)
	for _, col := range cols {
		widths[col] = len(col)
	}
	for _, row := range rows {
		for _, col := range cols {
			if len(row[col]) > widths[col] {
				widths[col] = len(row[col])
			}
		}
	}

	var header strings.Builder
	var separator strings.Builder
	for i, col := range cols {
		if i > 0 {
			header.WriteString(" | ")
			separator.WriteString("-+-")
		}
		header.WriteString(fmt.Sprintf("%-*s", widths[col], col))
		separator.WriteString(strings.Repeat("-", widths[col]))
	}
	r.printf("%s\n", header.String())
	r.printf("%s\n", separator.String())

	for _, row := range rows {
		var line strings.Builder
		for i, col := range cols {
			if i > 0 {
				line.WriteString(" | ")
			}
			line.WriteString(fmt.Sprintf("%-*s", widths[col], row[col]))
		}
		r.printf("%s\n", line.String())
	}
	r.printf("(%d rows)\n", len(rows))
}

func (r *REPL) print(s string) {
	fmt.Fprint(r.writer, s)
}

func (r *REPL) printf(format string, args ...any) {
	fmt.Fprintf(r.writer, format, args...)
}
