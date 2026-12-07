package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr            string
	Debug           bool
	ShutdownTimeout time.Duration
	MaxPageSize     int
	StorageDir      string
	StorageBaseURL  string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	HTTPAddr        string
}

const (
	minJWTSecretLen  = 32
	defaultJWTSecret = "dev-only-secret-change-me-in-production-32b"
)

func Load() Config {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	debug := os.Getenv("GRPC_DEBUG") == "1"

	shutdownTimeout := 10 * time.Second
	if v := os.Getenv("GRPC_SHUTDOWN_TIMEOUT"); v != "" {
		if d, err := strconv.Atoi(v); err == nil && d > 0 {
			shutdownTimeout = time.Duration(d) * time.Second
		}
	}

	maxPageSize := 100
	if v := os.Getenv("GRPC_MAX_PAGE_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxPageSize = n
		}
	}

	storageDir := os.Getenv("STORAGE_DIR")
	if storageDir == "" {
		storageDir = "./uploads"
	}

	storageBaseURL := os.Getenv("STORAGE_BASE_URL")
	if storageBaseURL == "" {
		storageBaseURL = "/uploads"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = defaultJWTSecret
	}

	accessTTL := 15 * time.Minute
	if v := os.Getenv("JWT_ACCESS_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			accessTTL = d
		}
	}

	return Config{
		Addr:            addr,
		Debug:           debug,
		ShutdownTimeout: shutdownTimeout,
		MaxPageSize:     maxPageSize,
		StorageDir:      storageDir,
		StorageBaseURL:  storageBaseURL,
		JWTSecret:       jwtSecret,
		AccessTokenTTL:  accessTTL,
		HTTPAddr:        httpAddr,
	}
}

func (c Config) Validate() error {
	if len(c.JWTSecret) < minJWTSecretLen {
		return errors.New("config: JWT_SECRET must be at least 32 bytes")
	}
	if c.Addr == "" {
		return errors.New("config: GRPC_ADDR is empty")
	}
	if c.StorageDir == "" {
		return errors.New("config: STORAGE_DIR is empty")
	}
	if c.ShutdownTimeout <= 0 {
		return errors.New("config: SHUTDOWN_TIMEOUT must be positive")
	}
	return nil
}
