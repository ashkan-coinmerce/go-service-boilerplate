package main

import (
	"log"

	"github.com/yourorg/coin-service/internal/infrastructure/config"
	"github.com/yourorg/coin-service/internal/infrastructure/db"
	aphttp "github.com/yourorg/coin-service/internal/infrastructure/http"
	infraMw "github.com/yourorg/coin-service/internal/infrastructure/http/middleware"
	"github.com/yourorg/coin-service/internal/infrastructure/logger"

	coinHandler "github.com/yourorg/coin-service/internal/module/coin/handler/http"
	coinRepo "github.com/yourorg/coin-service/internal/module/coin/repository/postgres"
	coinSvc "github.com/yourorg/coin-service/internal/module/coin/service"

	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	zLog, err := logger.New(cfg.LogLevel, cfg.LogEnv)
	if err != nil {
		log.Fatal(err)
	}
	defer func(zLog *zap.Logger) { _ = zLog.Sync() }(zLog)

	pg, err := db.NewPostgres(cfg.PostgresDSN)
	if err != nil {
		zLog.Fatal("db init failed", zap.Error(err))
	}

	e := aphttp.NewEcho()

	// Global middlewares
	e.Use(infraMw.RequestID())
	e.Use(infraMw.Recovery())
	e.Use(infraMw.ZapLogger(zLog))

	repo := coinRepo.New(pg)
	svc := coinSvc.New(repo)
	h := coinHandler.New(svc)

	v1 := e.Group("/v1")
	h.RegisterRoutes(v1)

	zLog.Info("server starting", zap.String("addr", cfg.HTTPAddr))
	if err := e.Start(cfg.HTTPAddr); err != nil {
		zLog.Fatal("server failed", zap.Error(err))
	}
}
