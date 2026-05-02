# 🚀 Go Architecture Boilerplate

Ver 1.0

Boilerplate Untuk Pengembangan Backend Akarsa Solution

## 🛠 Tech Stack

- **Language:** [Go](https://golang.org/) (v1.22+)
- **Web Framework:** [Gin](https://gin-gonic.com/)
- **Database:** PostgreSQL
- **DB Interface & Query Builder:** [SQLC](https://sqlc.dev/) (SQL-First Approach)
- **Migrations:** [golang-migrate](https://github.com/golang-migrate/migrate)
- **Configuration:** [Viper](https://github.com/spf13/viper)
- **Logging:** [Zap](https://github.com/uber-go/zap)
- **Live Reload:** [Air](https://github.com/cosmtrek/air)
- **Infrastructure:** Docker & Docker Compose

## 📁 Project Structure

```text
.
├── cmd/
│   └── api/             # Entry point aplikasi (main.go)
├── config/              # Default configuration file (config.yaml)
├── db/
│   ├── migration/       # File SQL untuk migrasi skema database (up/down)
│   └── query/           # File raw SQL yang akan di-generate oleh SQLC
├── internal/
│   ├── handler/         # Gin HTTP Handlers (Controller)
│   ├── model/           # Domain/Entities structs
│   ├── repository/      # Hasil generate SQLC (Database Operations)
│   ├── router/          # Gin Router setup & middleware (CORS, dll)
│   └── usecase/         # Business logic aplikasi
├── pkg/
│   ├── config/          # Setup Viper config loader
│   └── logger/          # Setup Zap logger
├── .env                 # Environment variables (TIDAK DI-COMMIT!)
├── .air.toml            # Konfigurasi Air live reload
├── docker-compose.yaml  # Setup service database lokal
├── Dockerfile           # Multi-stage build untuk production
└── Makefile             # Task runner
```
