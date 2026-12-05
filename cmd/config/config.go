package config

import (
	"os"
	"strconv"
	"time"
)

// Config — конфигурация сервера, загружаемая из окружения.
type Config struct {
	// Адрес для прослушивания gRPC (например, ":50051").
	Addr string
	// Режим отладки (включает подробное логирование).
	Debug bool
	// Таймаут graceful shutdown.
	ShutdownTimeout time.Duration
	// Максимальный размер страницы для ListUsers.
	MaxPageSize int
}

func Load() Config {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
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

	return Config{
		Addr:            addr,
		Debug:           debug,
		ShutdownTimeout: shutdownTimeout,
		MaxPageSize:     maxPageSize,
	}
}