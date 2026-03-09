// Package main is the entry point for the Nephro-Detect API server
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"

	httphandler "github.com/partayasa/nephro-detect/internal/delivery/http"
	"github.com/partayasa/nephro-detect/internal/repository"
	"github.com/partayasa/nephro-detect/internal/usecase"
	"github.com/partayasa/nephro-detect/pkg/security"
)

/*
================================================================================
NEPHRO-DETECT API SERVER
================================================================================

Medical IoT System for Early Detection of Nephrolithiasis (Kidney Stones)
via μPADs-based Calcium Detection

Architecture: Clean Architecture (Hexagonal)
- Delivery Layer: HTTP REST API (Gorilla Mux)
- Use Case Layer: Business Logic (Calcium Calculator)
- Repository Layer: Data Access (PostgreSQL)
- Package Layer: Utilities (Crypto, Color Converter, Image Processing)

Security:
- JWT with RSA-256 for authentication
- AES-256-CBC for data encryption at rest
- Audit trail for HIPAA compliance

================================================================================
*/

const (
	defaultPort     = ":8080"
	defaultDBConn   = "postgres://nephro:nephro@localhost:5432/nephro_detect?sslmode=disable"
	readTimeout     = 15 * time.Second
	writeTimeout    = 15 * time.Second
	shutdownTimeout = 30 * time.Second
)

func main() {
	// Load configuration from environment
	config := loadConfig()

	// Initialize database connection
	db, err := initDatabase(config.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize RSA key pair for JWT
	privateKey, publicKey, err := security.GenerateRSAKeyPair(4096)
	if err != nil {
		log.Fatalf("Failed to generate RSA keys: %v", err)
	}

	// Initialize JWT manager
	jwtManager := security.NewJWTManagerWithKeys(privateKey, publicKey, "nephro-key-1")

	// Initialize repositories
	testResultRepo := repository.NewTestResultRepository(db)
	calibrationRepo := repository.NewCalibrationRepository(db)

	// Initialize usecases
	calciumUsecase := usecase.NewCalciumCalculator(
		testResultRepo,
		calibrationRepo,
		config.EncryptionKey,
	)

	// Initialize HTTP handler
	handler := httphandler.NewHandler(calciumUsecase, jwtManager, config.EncryptionKey)

	// Setup router
	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	// Create HTTP server
	srv := &http.Server{
		Addr:         config.Port,
		Handler:      router,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting Nephro-Detect API server on %s", config.Port)
		log.Printf("Environment: %s", config.Environment)
		log.Printf("Database: connected")
		log.Printf("Security: JWT RSA-256, AES-256-CBC")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}

// Config holds application configuration
type Config struct {
	Port          string
	DatabaseURL   string
	EncryptionKey string
	Environment   string
}

// loadConfig loads configuration from environment variables
func loadConfig() *Config {
	config := &Config{
		Port:          getEnv("PORT", defaultPort),
		DatabaseURL:   getEnv("DATABASE_URL", defaultDBConn),
		EncryptionKey: getEnv("ENCRYPTION_KEY", generateSecureKey()),
		Environment:   getEnv("ENVIRONMENT", "development"),
	}

	// Validate encryption key length (must be 32 bytes for AES-256)
	if len(config.EncryptionKey) < 32 {
		log.Println("Warning: Encryption key is shorter than recommended. Using SHA-256 derivation.")
	}

	return config
}

// initDatabase initializes the database connection
func initDatabase(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// generateSecureKey generates a secure random key for encryption
func generateSecureKey() string {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		// Fallback to a default key (NOT recommended for production)
		return "default-encryption-key-change-in-production"
	}
	return string(key)
}
