package main

import (
	"CRMSystem/config"
	"CRMSystem/handlers"
	"CRMSystem/migrations"
	"CRMSystem/pkg/logger"
	"CRMSystem/pkg/postgres"
	"context"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"net/http"
)

func main() {
	ctx := context.Background()

	ctx, err := logger.New(ctx)
	if err != nil {
		logger.GetLoggerFromContext(ctx).Fatal(ctx, "failed to create logger", zap.Error(err))
	}
	logger.GetLoggerFromContext(ctx).Info(ctx, "Logger initialized")

	cfg, err := config.New()
	if err != nil {
		logger.GetLoggerFromContext(ctx).Fatal(ctx, "failed to load config", zap.Error(err))
	}
	logger.GetLoggerFromContext(ctx).Info(ctx, "Config loaded")

	db, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		logger.GetLoggerFromContext(ctx).Fatal(ctx, "failed to connect to database", zap.Error(err))
	}
	if err = db.Ping(ctx); err != nil {
		logger.GetLoggerFromContext(ctx).Fatal(ctx, "failed to ping database", zap.Error(err))
	}
	logger.GetLoggerFromContext(ctx).Info(ctx, "Database connected")

	defer db.Close()

	migrations.Init()
	logger.GetLoggerFromContext(ctx).Info(ctx, "Migrations enabled")

	handlers.InitHandlers(db, ctx)
	logger.GetLoggerFromContext(ctx).Info(ctx, "Handlers initialized")

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(logger.Middleware(ctx))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Get("/get_customer", handlers.GetCustomer)
	router.Post("/insert_customer", handlers.InsertCustomer)
	router.Put("/update_customer", handlers.UpdateCustomer)
	router.Delete("/delete_customer", handlers.DeleteCustomer)

	if err = http.ListenAndServe(fmt.Sprintf("%s:%d", cfg.RESTHost, cfg.RESTPort), router); err != nil {
		logger.GetLoggerFromContext(ctx).Fatal(ctx, "failed to start server", zap.Error(err))
		return
	}
}
