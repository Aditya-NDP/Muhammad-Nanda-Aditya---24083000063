package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func init() {
	// Attempt to load .env file if it exists, otherwise ignore
	_ = godotenv.Load()
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		dbUrl = "postgres://postgres:postgres@db:5432/appdb"
	}

	// Just checking DB connection at startup for demo purpose.
	// In production, you'd use a connection pool (pgxpool).
	conn, err := pgx.Connect(context.Background(), dbUrl)
	var dbStatus = "Connected"
	if err != nil {
		log.Printf("Unable to connect to database: %v\n", err)
		dbStatus = "Disconnected"
	} else {
		defer conn.Close(context.Background())
		// Ensure table exists
		_, err = conn.Exec(context.Background(), `CREATE TABLE IF NOT EXISTS records (id SERIAL PRIMARY KEY, message VARCHAR(255))`)
		if err == nil {
			// Insert dummy data once
			var count int
			conn.QueryRow(context.Background(), `SELECT count(*) FROM records`).Scan(&count)
			if count == 0 {
				conn.Exec(context.Background(), `INSERT INTO records (message) VALUES ('Hello from PostgreSQL!')`)
			}
		}
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(map[string]string{
			"status":   "OK",
			"database": dbStatus,
		})
	})

	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		
		if dbStatus == "Connected" && conn != nil {
			var msg string
			err := conn.QueryRow(context.Background(), "SELECT message FROM records LIMIT 1").Scan(&msg)
			if err != nil {
				msg = fmt.Sprintf("Error reading from DB: %v", err)
			}
			json.NewEncoder(w).Encode(map[string]string{
				"message": fmt.Sprintf("Backend OK, DB Response: %s", msg),
			})
		} else {
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Backend OK, DB Disconnected",
			})
		}
	})

	log.Printf("Backend listening on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
