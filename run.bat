@echo off
setlocal

echo ============================================
echo  AI Education Platform - Starting Services
echo ============================================

:: ── 1. Install frontend dependencies if needed ──────────────────────────────
if not exist "frontend\node_modules" (
    echo [frontend] Installing npm dependencies...
    pushd frontend
    call npm install
    popd
)

:: ── 2. Build Go backend ──────────────────────────────────────────────────────
echo [backend] Building Go server...
go build -o server.exe ./cmd/server
if errorlevel 1 (
    echo [ERROR] Go build failed. Aborting.
    exit /b 1
)

:: ── 3. Start backend in a new window ────────────────────────────────────────
echo [backend] Starting Go server on port 8080...
start "Backend - Go/Gin" cmd /k "server.exe"

:: ── 4. Start frontend dev server in a new window ────────────────────────────
echo [frontend] Starting Vite dev server...
start "Frontend - Vite" cmd /k "cd /d %~dp0frontend && npm run dev"

echo.
echo ============================================
echo  Services started:
echo    Backend  : http://localhost:8080
echo    Frontend : http://localhost:5173
echo ============================================
echo  Close the opened terminal windows to stop.
echo ============================================

endlocal
