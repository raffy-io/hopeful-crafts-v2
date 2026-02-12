package sqlitedb

import (
	"database/sql"
	"hopefulcraftsv2/internal/schema"
	"log"
	"time"

	_ "modernc.org/sqlite"
)



func Connect(dsn string) (*sql.DB, error){
	// Database connection
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatalf("Critical: failed to open db: %v", err)
	}
	// Configure Pool
	conn.SetMaxOpenConns(1) // Best for SQLite writes to avoid "database is locked"
	conn.SetMaxIdleConns(1)
	conn.SetConnMaxLifetime(time.Hour)
	if err := conn.Ping(); err != nil {
		log.Fatalf("Critical: database unreachable: %v", err)
	}


	// Run Schema Files
	schema.InitSchema(conn)
	
	return conn,nil
}
