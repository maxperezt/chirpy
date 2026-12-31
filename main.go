package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/maxperezt/chirpy/internal/database"
)

type apiConfig struct {
	platform       string
	db             *database.Queries
	signingSecret  string
	fileserverHits atomic.Int32
}

func main() {
	const port = ":8080"
	const filepathRoot = "."

	godotenv.Load(".env")

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatalf("PLATFORM env variable must be set")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatalf("DB_URL env variable must be set")
	}

	signingSecret := os.Getenv("SIGNING_SECRET")
	if signingSecret == "" {
		log.Fatalf("SIGNING_SECRET env variable must be set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("couldn't open a connection to the database %v", err)
	}

	config := apiConfig{
		platform:      platform,
		db:            database.New(db),
		signingSecret: signingSecret,
	}

	serveMux := http.NewServeMux()
	serveMux.Handle("/app/", http.StripPrefix("/app", config.middlewareMetricsInc(http.FileServer(http.Dir(filepathRoot)))))

	serveMux.HandleFunc("GET /api/healthz", handlerReadiness)

	serveMux.HandleFunc("POST /api/chirps", config.handlerChirpCreate)
	serveMux.HandleFunc("GET /api/chirps", config.handlerChirpsRetrieve)
	serveMux.HandleFunc("GET /api/chirps/{chirpID}", config.handlerChirpRetrieve)

	serveMux.HandleFunc("POST /api/users", config.handlerUserCreate)

	serveMux.HandleFunc("POST /api/login", config.handlerLogin)

	serveMux.HandleFunc("GET /admin/metrics", config.handlerMetrics)
	serveMux.HandleFunc("POST /admin/reset", config.handlerReset)

	server := http.Server{
		Addr:           port,
		Handler:        serveMux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
