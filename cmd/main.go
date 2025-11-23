package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	httpApi "github.com/Guram-Gurych/ReviewerService/internal/api/http"
	"github.com/Guram-Gurych/ReviewerService/internal/config"
	"github.com/Guram-Gurych/ReviewerService/internal/logger"
	"github.com/Guram-Gurych/ReviewerService/internal/repository"
	"github.com/Guram-Gurych/ReviewerService/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	cfg := config.InitConfig()

	if err := logger.Initialize(cfg.LogLevel); err != nil {
		panic(err)
	}
	defer logger.Log.Sync()

	logger.Log.Info("Starting Reviewer Service",
		zap.String("address", cfg.ServerAddress),
		zap.String("log_level", cfg.LogLevel))

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ContextTimeout)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseDSN)
	if err != nil {
		logger.Log.Fatal("Unable to parse db config", zap.Error(err))
	}

	dbPool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		logger.Log.Fatal("Unable to connect to database", zap.Error(err))
	}

	if err := dbPool.Ping(ctx); err != nil {
		logger.Log.Fatal("Database ping failed", zap.Error(err))
	}
	logger.Log.Info("Connected to PostgreSQL")

	repo := repository.NewRepository(dbPool)
	svc := service.NewService(repo)
	handlers := httpApi.NewHandler(svc)
	router := handlers.InitRoutes()

	srv := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      router,
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  cfg.HTTPIdleTimeout,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	logger.Log.Info("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ContextTimeout)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Log.Error("Server forced to shutdown", zap.Error(err))
	}

	dbPool.Close()
	logger.Log.Info("Resources released, exiting")
}
