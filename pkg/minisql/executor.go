package minisql

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bilalabdelkadir/go-lsm-tree/memtable"
	"github.com/bilalabdelkadir/go-lsm-tree/sstable"
	"github.com/bilalabdelkadir/go-lsm-tree/wal"
)

const schemaPrefix = "_schema:"

// Executor handles SQL statement execution against the storage layer.
type Executor struct {
	memtable   *memtable.Memtable
	wal        *wal.Wal
	sstables   []*sstable.SsTable
	tableIDs   map[string]int
	dataDir    string
	maxSize    int
	sstableSeq int
}

// Config holds executor configuration.
type Config struct {
	WalPath     string
	DataDir     string
	MemtableMax int
}

// NewExecutor creates a new executor with the given storage.
func NewExecutor(cfg Config) (*Executor, error) {
	// Ensure data directory exists
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	// Open WAL
	w, err := wal.NewWal(cfg.WalPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL: %w", err)
	}

	// Create memtable
	m := memtable.NewMemtable(cfg.MemtableMax)

	e := &Executor{
		memtable: m,
		wal:      w,
		sstables: make([]*sstable.SsTable, 0),
		tableIDs: make(map[string]int),
		dataDir:  cfg.DataDir,
		maxSize:  cfg.MemtableMax,
	}

	// Load existing SSTables
	if err := e.loadSSTables(); err != nil {
		return nil, fmt.Errorf("failed to load SSTables: %w", err)
	}

	// Replay WAL to recover memtable state
	if err := e.replayWAL(); err != nil {
		return nil, fmt.Errorf("failed to replay WAL: %w", err)
	}

	// Rebuild table ID counters from existing data
	e.rebuildTableIDs()

	return e, nil
}

// loadSSTables loads all existing SSTables from disk.
func (e *Executor) loadSSTables() error {
	pattern := filepath.Join(e.dataDir, "table*.sst")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}

	// Sort by name to maintain order (oldest to newest)
	sort.Strings(files)

	for _, file := range files {
		sst, err := sstable.OpenSSTable(file)
		if err != nil {
			return fmt.Errorf("failed to open %s: %w", file, err)
		}
		e.sstables = append(e.sstables, sst)
		e.sstableSeq++
	}

	return nil
}

// replayWAL rebuilds memtable state from WAL entries.
func (e *Executor) replayWAL() error {
	entries, err := e.wal.ReadAll()
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsTombstone {
			e.memtable.Delete(entry.Key)
		} else {
			e.memtable.Put(entry.Key, entry.Value)
		}
	}

	return nil
}

// rebuildTableIDs scans all data to find max row IDs per table.
func (e *Executor) rebuildTableIDs() {
	// Check SSTables (oldest to newest)
	for _, sst := range e.sstables {
		for _, entry := range sst.Entries {
			e.updateTableID(entry.Key)
		}
	}

	// Check memtable (newest)
	for _, entry := range e.memtable.GetAll() {
		e.updateTableID(entry.Key)
	}
}

func (e *Executor) updateTableID(key string) {
	if strings.HasPrefix(key, schemaPrefix) {
		return
	}

	parts := strings.SplitN(key, ":", 2)
	if len(parts) != 2 {
		return
	}

	table := parts[0]
	var rowID int
	fmt.Sscanf(parts[1], "%d", &rowID)

	if rowID > e.tableIDs[table] {
		e.tableIDs[table] = rowID
	}
}

// Execute runs any statement and returns the result.
func (e *Executor) Execute(stmt Statement) ([]Row, error) {
	switch s := stmt.(type) {
	case CreateTableStatement:
		return nil, e.ExecuteCreate(s)
	case InsertStatement:
		return nil, e.ExecuteInsert(s)
	case SelectStatement:
		return e.ExecuteSelect(s)
	default:
		return nil, fmt.Errorf("unknown statement type: %T", stmt)
	}
}

// ExecuteCreate creates a new table schema.
func (e *Executor) ExecuteCreate(stmt CreateTableStatement) error {
	key := schemaPrefix + stmt.TableName
	value := strings.Join(stmt.Columns, ",")

	if err := e.put(key, value); err != nil {
		return fmt.Errorf("failed to create table %s: %w", stmt.TableName, err)
	}

	e.tableIDs[stmt.TableName] = 0
	return nil
}

// ExecuteInsert inserts a new row into a table.
func (e *Executor) ExecuteInsert(stmt InsertStatement) error {
	rowID := e.tableIDs[stmt.TableName] + 1
	e.tableIDs[stmt.TableName] = rowID

	key := fmt.Sprintf("%s:%d", stmt.TableName, rowID)

	data := make(map[string]string)
	for i, col := range stmt.Columns {
		val := strings.TrimSpace(stmt.Values[i])
		val = strings.Trim(val, "'\"")
		data[col] = val
	}

	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to encode row: %w", err)
	}

	if err := e.put(key, string(jsonBytes)); err != nil {
		return fmt.Errorf("failed to insert row: %w", err)
	}

	return nil
}

// ExecuteSelect retrieves rows from a table.
func (e *Executor) ExecuteSelect(stmt SelectStatement) ([]Row, error) {
	prefix := stmt.TableName + ":"
	seen := make(map[string]bool)
	var rows []Row

	// Check memtable first (newest data)
	for _, entry := range e.memtable.GetAll() {
		if entry.Entry.IsTombstone {
			seen[entry.Key] = true
			continue
		}
		if strings.HasPrefix(entry.Key, schemaPrefix) {
			continue
		}
		if !strings.HasPrefix(entry.Key, prefix) {
			continue
		}

		row, err := e.decodeRow(entry.Entry.Value, stmt.Columns)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
		seen[entry.Key] = true
	}

	// Check SSTables from newest to oldest
	for i := len(e.sstables) - 1; i >= 0; i-- {
		for _, entry := range e.sstables[i].Entries {
			if seen[entry.Key] {
				continue
			}
			if entry.IsTombstone {
				seen[entry.Key] = true
				continue
			}
			if strings.HasPrefix(entry.Key, schemaPrefix) {
				continue
			}
			if !strings.HasPrefix(entry.Key, prefix) {
				continue
			}

			row, err := e.decodeRow(entry.Value, stmt.Columns)
			if err != nil {
				return nil, err
			}
			rows = append(rows, row)
			seen[entry.Key] = true
		}
	}

	return rows, nil
}

func (e *Executor) decodeRow(value string, columns []string) (Row, error) {
	var row Row
	if err := json.Unmarshal([]byte(value), &row); err != nil {
		return nil, fmt.Errorf("failed to decode row: %w", err)
	}

	if len(columns) > 0 {
		filtered := make(Row)
		for _, col := range columns {
			if val, ok := row[col]; ok {
				filtered[col] = val
			}
		}
		row = filtered
	}

	return row, nil
}

// put writes to WAL and memtable, flushing if needed.
func (e *Executor) put(key, value string) error {
	// Write to WAL first
	entry := wal.WalEntry{
		Key:         key,
		Value:       value,
		IsTombstone: false,
	}
	if err := e.wal.Append(entry); err != nil {
		return err
	}

	// Write to memtable
	e.memtable.Put(key, value)

	// Check if flush needed
	if e.memtable.IsFull() {
		if err := e.flush(); err != nil {
			return fmt.Errorf("failed to flush: %w", err)
		}
	}

	return nil
}

// flush writes memtable to SSTable and clears WAL.
func (e *Executor) flush() error {
	entries := e.memtable.GetAll()
	if len(entries) == 0 {
		return nil
	}

	// Convert to SSTable entries
	sstEntries := make([]sstable.SsTableEntry, len(entries))
	for i, entry := range entries {
		sstEntries[i] = sstable.SsTableEntry{
			Key:         entry.Key,
			Value:       entry.Entry.Value,
			IsTombstone: entry.Entry.IsTombstone,
		}
	}

	// Write SSTable
	filename := filepath.Join(e.dataDir, fmt.Sprintf("table%d.sst", e.sstableSeq))
	if err := sstable.WriteSSTable(filename, sstEntries); err != nil {
		return err
	}

	// Load the new SSTable
	sst, err := sstable.OpenSSTable(filename)
	if err != nil {
		return err
	}
	e.sstables = append(e.sstables, sst)
	e.sstableSeq++

	// Clear memtable and WAL
	e.memtable.Clear()
	if err := e.wal.Clear(); err != nil {
		return err
	}

	return nil
}

// Close flushes any remaining data and closes the WAL.
func (e *Executor) Close() error {
	// Flush remaining memtable data
	if err := e.flush(); err != nil {
		return err
	}
	return e.wal.Close()
}
