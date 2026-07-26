# Go Backend Boilerplate (Starter Kit)

A clean, modular starter skeleton for building web backend applications in Go. This boilerplate provides a base structure that can be easily customized as you build more projects.

## Project Structure

```text
go-boilerplate/
├── apps/backend/
│   ├── cmd/go-boilerplate/main.go  # Application entry point
│   ├── internal/
│   │   ├── config/                 # Config loader & validation (koanf + validator)
│   │   ├── database/               # Database connection (GORM + PostgreSQL)
│   │   ├── errs/                   # Custom API error definitions
│   │   ├── logger/                 # Structured log setup (zerolog)
│   │   ├── server/                 # HTTP Server orchestrator & shutdown (Gin)
│   │   └── lib/                    # Shared libraries (email client, task queues)
│   ├── .env.example                # Example environment variables file
│   └── go.mod                      # Go dependencies
├── package.json                    # Workspace scripts
└── README.md                       # This file
```

## Features

- **Config Loader:** Loads environment variables dynamically using `koanf` and validates required fields using `validator`.
- **Database Connection:** Pre-configured `GORM` connection pool for PostgreSQL.
- **Structured Logging:** Unified `zerolog` interface for pretty development logs and production-ready JSON logs.
- **HTTP Server Wrapper:** Standard library `http.Server` wrapper to handle port binding, timeouts, and graceful shutdown cleanly.
- **Error Handling:** Standardized custom application error structs (`HTTPError`) ready to map to clean HTTP responses.

## Getting Started

### Prerequisites

- Go installed (1.21+ recommended)
- PostgreSQL running locally (port 5432)

### Run the App

1. Create a `.env` file in the root of the backend folder:
   ```bash
   cp apps/backend/.env.example apps/backend/.env
   ```
2. Populate the required environment variables in `.env`.
3. Start the server:
   ```bash
   go run ./apps/backend/cmd/go-boilerplate
   ```
4. Test the health check endpoint in your browser:
   ```text
   http://localhost:8080/health
   ```