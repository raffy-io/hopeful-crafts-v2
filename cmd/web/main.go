package main

import (
	"hopefulcraftsv2/internal/assets"
	"hopefulcraftsv2/internal/db"
	"hopefulcraftsv2/internal/handler"
	"hopefulcraftsv2/internal/routes"
	"hopefulcraftsv2/internal/sqlitedb"
	"log"
	"net/http"
	"os"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/joho/godotenv"
)

func main() {
	// ENV
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Database Connection
	dsn := os.Getenv("DB_URL")
	conn, err := sqlitedb.Connect(dsn)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer conn.Close()

	// Initialize Cloudinary
	cldURL := os.Getenv("CLOUDINARY_URL")
	cld, err := cloudinary.NewFromURL(cldURL)
	if err != nil {
		log.Fatalf("Failed to initialize Cloudinary: %v", err)
	}

	// Setup Dependencies
	queries := db.New(conn)
	home := &handler.HomeHandler{Queries: queries, Cloud: cld}

	// Mux
	mux := http.NewServeMux()

	// Serve static files
  	staticHandler,err := assets.Handler()
	if err != nil {
        log.Fatal(err) // Main is the right place to panic/fatal
    }
	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler))

	// routes
	routes.HomeRoutes(mux,home)


	// Port and Serve
	port := os.Getenv("PORT")
	addr := ":" + port
	log.Printf("Server is running on port %v\n", addr)
	err = http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatal(err)
	}
}
