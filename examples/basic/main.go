package main

import (
	"fmt"
	"log"
	"os"

	"github.com/bilalabdelkadir/mini-sql/pkg/minisql"
)

func main() {
	// Clean up for demo
	os.RemoveAll("data")

	// Create executor with LSM-tree storage
	db, err := minisql.NewExecutor(minisql.Config{
		WalPath:     "data/wal.log",
		DataDir:     "data/sstable",
		MemtableMax: 5, // Small size to trigger flushes
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create table
	fmt.Println("Creating table...")
	stmt, _ := minisql.Parse("CREATE TABLE products (id, name, price)")
	db.Execute(stmt)

	// Insert data (will trigger SSTable flush due to small memtable)
	fmt.Println("Inserting products...")
	inserts := []string{
		"INSERT INTO products (id, name, price) VALUES ('1', 'Keyboard', '99')",
		"INSERT INTO products (id, name, price) VALUES ('2', 'Mouse', '49')",
		"INSERT INTO products (id, name, price) VALUES ('3', 'Monitor', '299')",
		"INSERT INTO products (id, name, price) VALUES ('4', 'Headphones', '79')",
		"INSERT INTO products (id, name, price) VALUES ('5', 'Webcam', '89')",
		"INSERT INTO products (id, name, price) VALUES ('6', 'Speakers', '149')",
	}
	for _, sql := range inserts {
		stmt, _ := minisql.Parse(sql)
		db.Execute(stmt)
	}

	// Query - reads from both memtable and SSTables
	fmt.Println("\nAll products (from memtable + SSTables):")
	stmt, _ = minisql.Parse("SELECT * FROM products")
	rows, _ := db.Execute(stmt)
	for _, row := range rows {
		fmt.Printf("  %s: %s ($%s)\n", row["id"], row["name"], row["price"])
	}

	fmt.Println("\nData files created:")
	printFiles("data")
}

func printFiles(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		path := dir + "/" + e.Name()
		if e.IsDir() {
			printFiles(path)
		} else {
			info, _ := e.Info()
			fmt.Printf("  %s (%d bytes)\n", path, info.Size())
		}
	}
}
