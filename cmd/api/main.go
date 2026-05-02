package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jadikuli/go-boilerplate/internal/handler"
	"github.com/jadikuli/go-boilerplate/internal/repository"
	"github.com/jadikuli/go-boilerplate/internal/router"
	"github.com/jadikuli/go-boilerplate/pkg/config"
	"github.com/jadikuli/go-boilerplate/pkg/logger"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	errEnv := godotenv.Load()
	if errEnv != nil {
		fmt.Println("Warning: Tidak bisa memuat file .env (Mungkin karena path salah)")
	}

	cfg, err := config.LoadConfig("./config")
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	log, err := logger.InitLogger(cfg.App.Env)
	if err != nil {
		panic(fmt.Errorf("fatal error initializing logger: %v", err))
	}
	defer log.Sync()

	db, err := sql.Open(cfg.DB.Driver, cfg.DB.Source)
	if err != nil {
		log.Fatal("Cannot connect to database", zap.Error(err))
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Cannot connect to database", zap.Error(err))
	}
	log.Info("Database connection established successfully")

	repo := repository.New(db)
	_ = repo

	healthHandler := handler.NewHealthHandler()
	r := router.SetupRouter(healthHandler)

	serverAddr := fmt.Sprintf(":%d", cfg.App.Port)
	srv := &http.Server{
		Addr:    serverAddr,
		Handler: r,
	}

	go func() {
		log.Info("Server Started!", zap.String("address", serverAddr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Shutdown server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server failed to shutdown", zap.Error(err))
	}

	log.Info("Server successfully shutdown. Bye!")
}
