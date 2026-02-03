package main

import (
	"log"
	"os"

	"github.com/bilalabdelkadir/mini-sql/pkg/minisql"
)

func main() {
	exec, err := minisql.NewExecutor(minisql.Config{
		WalPath:     "data/wal.log",
		DataDir:     "data/sstable",
		MemtableMax: 100,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer exec.Close()

	repl := NewREPL(exec, os.Stdin, os.Stdout)
	if err := repl.Run(); err != nil {
		log.Fatal(err)
	}
}
