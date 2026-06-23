package database

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kg7825881/clerk-clone/internal/config"
)

// Pool acts as the global concurrency-safe database client reference
var Pool *pgxpool.Pool

func ConnectDB() {
	// Establish an execution timeout context for the startup handshake
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Parse database string metrics from our system environment configuration
	dbConfig, err := pgxpool.ParseConfig(config.Envs.DatabaseURL)
	if err != nil {
		log.Fatalf("CRITICAL CONFIG ERROR: Unable to parse Database URL: %v", err)
	}

	// Tailor connection pool constraints for massive B2B scalability
	dbConfig.MaxConns = 50 // Maximum allocation blocks
	dbConfig.MinConns = 10 // Idle connections kept permanently open
	dbConfig.MaxConnIdleTime = 15 * time.Minute

	// Instantiate the optimized connection pool manager
	pool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		log.Fatalf("DATABASE CONNECTION ERROR: Failed to instantiate pool: %v", err)
	}

	// Send an immediate network validation ping to guarantee PostgreSQL readiness
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("DATABASE HANDSHAKE ERROR: Connection target reached but handshake ping failed: %v", err)
	}

	log.Println("PostgreSQL connection pool initialized safely and connected 🚀")
	Pool = pool
}
