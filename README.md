# Mini-SQL

A lightweight SQL database written in Go, powered by an LSM-tree storage engine.

## Features

- **SQL Interface** - CREATE TABLE, INSERT, SELECT
- **LSM-Tree Storage** - Write-optimized with memtable + SSTables
- **Durability** - Write-ahead log for crash recovery
- **Persistence** - Data survives restarts via SSTable files
- **Embeddable** - Use as a library in Go projects

## How It Works

```
Write Path:
  SQL INSERT ──► WAL (durability) ──► Memtable ──► SSTable (when full)

Read Path:
  SQL SELECT ──► Memtable (newest) ──► SSTables (newest to oldest)

Recovery:
  Startup ──► Load SSTables ──► Replay WAL ──► Ready
```

## Installation

### Option 1: Interactive REPL (CLI Tool)

```bash
git clone https://github.com/bilalabdelkadir/mini-sql.git
cd mini-sql
go build -o mini-sql .
./mini-sql
```

### Option 2: As a Library

```bash
go get github.com/bilalabdelkadir/mini-sql/pkg/minisql
```

## Quick Start

### Interactive REPL

```bash
./mini-sql
```

```
Mini-SQL
Type 'exit' or 'quit' to exit.

mini-sql> CREATE TABLE users (id, name, email)
Table created.
mini-sql> INSERT INTO users (id, name, email) VALUES ('1', 'Alice', 'alice@example.com')
Row inserted.
mini-sql> SELECT * FROM users
id | name  | email
---+-------+------------------
1  | Alice | alice@example.com
(1 rows)
mini-sql> exit
Bye!
```

Data persists across restarts:
```bash
./mini-sql
mini-sql> SELECT * FROM users
id | name  | email
---+-------+------------------
1  | Alice | alice@example.com
(1 rows)
```

## Using as a Library

```go
package main

import (
    "fmt"
    "log"

    "github.com/bilalabdelkadir/mini-sql/pkg/minisql"
)

func main() {
    // Create executor with LSM-tree storage
    db, err := minisql.NewExecutor(minisql.Config{
        WalPath:     "data/wal.log",
        DataDir:     "data/sstable",
        MemtableMax: 1000, // Flush to SSTable after 1000 entries
    })
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close() // Flushes remaining data

    // Create table
    stmt, _ := minisql.Parse("CREATE TABLE users (id, name)")
    db.Execute(stmt)

    // Insert
    stmt, _ = minisql.Parse("INSERT INTO users (id, name) VALUES ('1', 'Alice')")
    db.Execute(stmt)

    // Query
    stmt, _ = minisql.Parse("SELECT * FROM users")
    rows, _ := db.Execute(stmt)

    for _, row := range rows {
        fmt.Printf("User: %s - %s\n", row["id"], row["name"])
    }
}
```

## Examples

```bash
# Basic usage with SSTable flush demo
go run ./examples/basic

# HTTP server with persistent storage
go run ./examples/http_server
curl http://localhost:8080/users
```

## SQL Syntax

```sql
CREATE TABLE tablename (column1, column2, column3)

INSERT INTO tablename (column1, column2) VALUES ('value1', 'value2')

SELECT * FROM tablename
SELECT column1, column2 FROM tablename
```

## Project Structure

```
mini-sql/
├── main.go              # REPL entry point
├── repl.go              # Interactive shell
├── pkg/minisql/         # Importable library
│   ├── types.go         # Statement types
│   ├── parser.go        # SQL parser
│   └── executor.go      # Query executor + LSM-tree integration
├── examples/
│   ├── basic/           # Programmatic usage
│   └── http_server/     # REST API example
└── data/                # Created at runtime
    ├── wal.log          # Write-ahead log
    └── sstable/         # SSTable files
        ├── table0.sst
        └── table1.sst
```

## Storage Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Executor                             │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────┐  ┌──────────┐  ┌──────────────────────────┐   │
│  │   WAL   │  │ Memtable │  │ SSTables (newest→oldest) │   │
│  │         │  │          │  │                          │   │
│  │ Append  │  │ Put/Get  │  │ [table2] [table1] [table0]│  │
│  │ only    │  │ in-memory│  │  disk     disk     disk  │   │
│  └─────────┘  └──────────┘  └──────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘

On Write:
  1. Append to WAL (durability)
  2. Put in Memtable
  3. If Memtable full → Flush to new SSTable, clear WAL

On Read:
  1. Check Memtable first
  2. Search SSTables newest to oldest
  3. Return first match

On Startup:
  1. Load all SSTables from disk
  2. Replay WAL to rebuild Memtable
  3. Rebuild row ID counters
```

## Configuration

```go
minisql.Config{
    WalPath:     "data/wal.log",    // Write-ahead log file
    DataDir:     "data/sstable",    // Directory for SSTable files
    MemtableMax: 1000,              // Entries before flush to SSTable
}
```

## Limitations

- No WHERE clause (full table scans only)
- No UPDATE or DELETE
- No JOIN support
- No transactions
- String values only
- No compaction (SSTables accumulate)

## Dependencies

- [go-lsm-tree](https://github.com/bilalabdelkadir/go-lsm-tree) - LSM-tree implementation

## License

MIT
