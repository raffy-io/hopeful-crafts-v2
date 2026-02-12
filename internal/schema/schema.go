package schema

import (
	"context"
	"database/sql"
	_ "embed"
	"log"
	"time"
)

//go:embed migrations.sql
var DDL string

// InitSchema ensures the tables exist.
func InitSchema(db *sql.DB) {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

     _, err := db.ExecContext(ctx, DDL)
     if err != nil {
        log.Fatalf("Critical: Could not initialize database schema: %v", err)
    }
    
    log.Println("Database schema is up to date.")
}

