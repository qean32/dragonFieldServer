@echo off
setlocal EnableExtensions EnableDelayedExpansion

REM ─── Конфигурация (переопределяется через env) ────────────────────────────
if not defined DB_NAME        set "DB_NAME=dragonfielddb"
if not defined DB_HOST        set "DB_HOST=localhost"
if not defined DB_PORT        set "DB_PORT=5432"
if not defined DB_USER        set "DB_USER=postgres"
if not defined DB_PASSWORD    set "DB_PASSWORD=zxczxc123"
if not defined MIGRATIONS_DIR set "MIGRATIONS_DIR="
if not defined ADMIN_DB       set "ADMIN_DB=postgres"

set "PGPASSWORD=%DB_PASSWORD%"
set "ADMIN_DSN=postgres://%DB_USER%:%DB_PASSWORD%@%DB_HOST%:%DB_PORT%/%ADMIN_DB%?sslmode=disable"
set "APP_DSN=postgres://%DB_USER%:%DB_PASSWORD%@%DB_HOST%:%DB_PORT%/%DB_NAME%?sslmode=disable"

REM ─── Проверки окружения ──────────────────────────────────────────────────
where psql >nul 2>&1
if errorlevel 1 (
    echo [ERR ] psql not found in PATH
    exit /b 1
)

where migrate >nul 2>&1
if errorlevel 1 (
    echo [ERR ] migrate not found in PATH
    exit /b 1
)

if not exist "%MIGRATIONS_DIR%" (
    echo [ERR ] migrations dir "%MIGRATIONS_DIR%" not found
    exit /b 1
)

REM ─── 1. Проверка доступности сервера ─────────────────────────────────────
echo [INFO] Checking PostgreSQL at %DB_HOST%:%DB_PORT%...
psql -h "%DB_HOST%" -p "%DB_PORT%" -U "%DB_USER%" -d "%ADMIN_DB%" -v ON_ERROR_STOP=1 -c "SELECT 1" >nul 2>&1
if errorlevel 1 (
    echo [ERR ] cannot connect to PostgreSQL ^(user=%DB_USER%, db=%ADMIN_DB%^)
    exit /b 1
)

REM ─── 2. Завершаем активные подключения к целевой БД ──────────────────────
echo [INFO] Terminating active connections to "%DB_NAME%" ^(if any^)...
psql -h "%DB_HOST%" -p "%DB_PORT%" -U "%DB_USER%" -d "%ADMIN_DB%" -v ON_ERROR_STOP=1 -c ^
"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '%DB_NAME%' AND pid <> pg_backend_pid();" >nul

REM ─── 3. Удаляем БД, если существует ──────────────────────────────────────
echo [INFO] Dropping database "%DB_NAME%" ^(if exists^)...
psql -h "%DB_HOST%" -p "%DB_PORT%" -U "%DB_USER%" -d "%ADMIN_DB%" -v ON_ERROR_STOP=1 -c ^
"DROP DATABASE IF EXISTS \"%DB_NAME%\";" >nul
if errorlevel 1 (
    echo [ERR ] failed to drop database
    exit /b 1
)

REM ─── 4. Создаём БД заново ────────────────────────────────────────────────
echo [INFO] Creating database "%DB_NAME%"...
psql -h "%DB_HOST%" -p "%DB_PORT%" -U "%DB_USER%" -d "%ADMIN_DB%" -v ON_ERROR_STOP=1 -c ^
"CREATE DATABASE \"%DB_NAME%\";" >nul
if errorlevel 1 (
    echo [ERR ] failed to create database
    exit /b 1
)

REM ─── 5. Применяем миграции ───────────────────────────────────────────────
echo [INFO] Applying migrations from "%MIGRATIONS_DIR%"...
migrate -path "%MIGRATIONS_DIR%" -database "%APP_DSN%" up
if errorlevel 1 (
    echo [ERR ] migration failed
    exit /b 1
)

REM ─── 6. Проверка ─────────────────────────────────────────────────────────
echo [INFO] Migration version:
migrate -path "%MIGRATIONS_DIR%" -database "%APP_DSN%" version

echo [INFO] Done. Database "%DB_NAME%" is ready.
endlocal
exit /b 0
