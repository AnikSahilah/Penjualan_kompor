package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"penjualan_kompor/server/config"
	"penjualan_kompor/server/routes"
)

var db *sql.DB

func main() {
	cfg := config.Load()

	var err error
	db, err = sql.Open("mysql", cfg.DBDSN)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}
	log.Println("Database connected")

	for _, arg := range os.Args[1:] {
		switch arg {
		case "--migrate":
			runMigrations()
		case "--seed":
			runSeeder()
		case "--migrate-fresh":
			runMigrationsFresh()
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"penjualan-kompor-api","version":"1.0.0"}`))
	})

	routes.Setup(mux, db, cfg)

	log.Printf("Server running on %s", cfg.Port)
	log.Fatal(http.ListenAndServe(cfg.Port, mux))
}

func getMigrationFiles(dir string, suffix string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal("Cannot read migrations dir:", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), suffix) {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)
	return files
}

func runMigrations() {
	files := getMigrationFiles("database/migrations", ".up.sql")
	for _, f := range files {
		log.Println("Running migration:", filepath.Base(f))
		content, err := os.ReadFile(f)
		if err != nil {
			log.Fatal("Failed to read migration file:", err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			log.Fatal("Migration failed:", filepath.Base(f), err)
		}
	}
	log.Println("All migrations completed")
}

func runMigrationsFresh() {
	files := getMigrationFiles("database/migrations", ".down.sql")
	for i := len(files) - 1; i >= 0; i-- {
		log.Println("Rolling back:", filepath.Base(files[i]))
		content, err := os.ReadFile(files[i])
		if err != nil {
			log.Fatal("Failed to read migration file:", err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			log.Printf("Rollback warning: %v", err)
		}
	}
	log.Println("All tables dropped, running migrations up...")
	runMigrations()
}

func runSeeder() {
	seedSQL, err := os.ReadFile("database/seeders/seed.sql")
	if err != nil {
		log.Fatal("Seeder file not found:", err)
	}
	statements := strings.Split(string(seedSQL), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		lines := strings.Split(stmt, "\n")
		var cleanLines []string
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "--") {
				continue
			}
			cleanLines = append(cleanLines, line)
		}
		cleanStmt := strings.TrimSpace(strings.Join(cleanLines, "\n"))
		if cleanStmt == "" {
			continue
		}
		if _, err := db.Exec(cleanStmt); err != nil {
			log.Printf("Seeder warning: %v (stmt: %.100s)", err, cleanStmt)
		}
	}
	log.Println("Seeder completed")
}
