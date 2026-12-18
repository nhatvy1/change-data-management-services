package app

import (
	"context"
	"fmt"
	"time"

	"CDMS/internal/config"
	"CDMS/internal/database"
	"CDMS/internal/handlers"
	"CDMS/internal/logger"
	"CDMS/internal/router"
	"CDMS/internal/services"
	"CDMS/internal/validations"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type App struct {
	router *gin.Engine
	port   int
	db     *pgxpool.Pool
	log    *zap.Logger
}

func Init() (*App, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	if err := validations.InitValidator(); err != nil {
		return nil, fmt.Errorf("init validator: %w", err)
	}

	appLog, err := logger.New(cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.ConnectPostgres(ctx, cfg)
	if err != nil {
		_ = appLog.Sync()
		return nil, fmt.Errorf("connect database: %w", err)
	}

	healthService := services.NewHealthService(cfg.AppEnv)
	orderService := services.NewOrderService(services.NewSQLCOrderRepository(pool))

	healthHandler := handlers.NewHealthHandler(healthService)
	orderHandler := handlers.NewOrderHandler(orderService)

	r := router.NewRouter(router.Dependencies{
		HealthHandler:      healthHandler,
		OrderHandler:       orderHandler,
		Logger:             appLog,
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
	})

	return &App{
		router: r,
		port:   cfg.AppPort,
		db:     pool,
		log:    appLog,
	}, nil
}

func (a *App) Run() error {
	a.log.Info("server starting", zap.Int("port", a.port))

	if err := a.router.Run(fmt.Sprintf(":%d", a.port)); err != nil {
		return fmt.Errorf("run API server: %w", err)
	}
	return nil
}

func (a *App) Close() {
	if a.db != nil {
		a.db.Close()
	}
	if a.log != nil {
		_ = a.log.Sync()
	}
}
