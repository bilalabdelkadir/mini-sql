package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/bilalabdelkadir/mini-sql/pkg/minisql"
)

type Server struct {
	db *minisql.Executor
	mu sync.RWMutex
}

func main() {
	db, err := minisql.NewExecutor(minisql.Config{
		WalPath:     "data/wal.log",
		DataDir:     "data/sstable",
		MemtableMax: 1000,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	server := &Server{db: db}

	// Create table
	stmt, _ := minisql.Parse("CREATE TABLE users (id, name, email)")
	server.db.Execute(stmt)

	http.HandleFunc("GET /users", server.listUsers)
	http.HandleFunc("POST /users", server.createUser)

	fmt.Println("Server running on http://localhost:8080")
	fmt.Println("  GET  /users  - List users")
	fmt.Println("  POST /users  - Create user")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stmt, _ := minisql.Parse("SELECT * FROM users")
	rows, err := s.db.Execute(stmt)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rows)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	sql := fmt.Sprintf(
		"INSERT INTO users (id, name, email) VALUES ('%s', '%s', '%s')",
		input.ID, input.Name, input.Email,
	)
	stmt, err := minisql.Parse(sql)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	if _, err := s.db.Execute(stmt); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}
