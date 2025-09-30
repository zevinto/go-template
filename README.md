# Go Template Project

A robust and production-ready template for building RESTful APIs in Go. This project is built with a focus on clean architecture, maintainability, and best practices.

## Features

This template comes with a suite of pre-configured features to accelerate development:

- **Configuration Management**: Powered by [Viper](https://github.com/spf13/viper), supporting YAML files, environment variables, and default values via struct tags.
- **HTTP Server**: Built with [Gin](https://github.com/gin-gonic/gin), a high-performance HTTP web framework.
- **Structured Logging**: Centralized and structured logging using [Zap](https://github.com/uber-go/zap), with log rotation handled by [Lumberjack](https://github.com/natefinch/lumberjack).
- **Centralized Error Handling**: A unified error handling mechanism with custom error types (`pkg/errorsx`) and a Gin middleware to provide consistent JSON error responses.
- **JWT Authentication**: A ready-to-use JWT utility (`pkg/jwtx`) for generating and validating access/refresh tokens, using UUIDv7 for unique token IDs.
- **Robust Middleware Stack**: Includes essential middleware for CORS, Request ID, Trace ID, Rate Limiting, and IP Whitelisting.
- **Database Support**: Pre-configured for connecting to databases like MySQL and PostgreSQL.
- **Code Quality**: Follows best practices like dependency injection, separation of concerns, and a clear package structure.

## Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) version 1.21 or higher.
- A running instance of MySQL/PostgreSQL and Redis (optional, if used).

### Installation & Setup

1.  **Clone the repository:**
    ```sh
    git clone <your-repository-url>
    cd go-template
    ```

2.  **Install dependencies:**
    ```sh
    go mod tidy
    ```

3.  **Configure your environment:**
    -   Copy the environment template file:
        ```sh
        cp .env.example .env
        ```
    -   Edit the `.env` file to set your database password and JWT secret:
        ```
        # .env
        APP_DATABASE_PASSWORD=your_database_password_here
        APP_JWT_SECRET=your_very_long_and_secure_secret_key_here
        ```

4.  **Customize the main configuration (optional):**
    -   The main configuration is located at `config/config.yaml`. You can adjust server port, database details, etc., in this file. Environment variables set in `.env` will always override the values in `config.yaml`.

## Running the Application

To run the application in development mode, use the following command:

```sh
go run ./cmd/http/main.go
```

The server will start, typically on port `8080` (as defined in `config.yaml`).

## Project Structure

```
.
├── cmd/http/         # Main application entry point
├── config/           # Configuration files (e.g., config.yaml)
├── internal/         # Internal application logic (not meant to be imported by other projects)
│   ├── config/       # Configuration loading and validation logic
│   ├── middleware/   # Application-specific middleware (e.g., auth)
│   └── ...           # Other internal packages (e.g., handlers, services)
├── pkg/              # Reusable packages that can be imported by other projects
│   ├── configx/      # Configuration struct definitions
│   ├── errorsx/      # Centralized error types and codes
│   ├── jwtx/         # JWT utilities
│   ├── loggerx/      # Structured logging setup
│   ├── middlewarex/  # Generic, reusable Gin middleware
│   ├── response/     # Standardized API response formatting
│   └── utils/        # Common utility functions
├── .env.example      # Template for environment variables
├── .gitignore        # Git ignore file
├── go.mod            # Go module definition
└── README.md         # This file
```
