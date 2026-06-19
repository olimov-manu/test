package main

import (
	"log/slog"
	"os"

	"awesomeProject2/internal/cache"
	"awesomeProject2/internal/config"
	"awesomeProject2/internal/database"
	"awesomeProject2/internal/handler"
	"awesomeProject2/internal/logger"
	"awesomeProject2/internal/repository"
	"awesomeProject2/internal/server"
	"awesomeProject2/internal/service"
)

func main() {
	cfgPath := "config/config.yaml"
	if v := os.Getenv("CONFIG_PATH"); v != "" {
		cfgPath = v
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	logger.Setup(cfg.Log)

	db, err := database.Connect(cfg.Database)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.RunMigrations(db, "migrations/001_init.sql"); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	rdb := cache.NewRedisClient(cfg.Redis)
	defer rdb.Close()

	redisCache := cache.NewRedisCache(rdb)

	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	analyticsRepo := repository.NewAnalyticsRepository(db)

	authSvc := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	emailSvc := service.NewEmailService()
	teamSvc := service.NewTeamService(teamRepo, userRepo, emailSvc)
	taskSvc := service.NewTaskService(taskRepo, teamRepo, redisCache)

	router := handler.NewRouter(
		authSvc,
		teamSvc,
		taskSvc,
		redisCache,
		handler.NewAnalyticsHandler(analyticsRepo),
		cfg.RateLimit.RequestsPerMinute,
	)

	if err := server.Run(cfg.Server, router); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
