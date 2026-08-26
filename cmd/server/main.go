package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gridpermit/internal/config"
	"gridpermit/internal/handler"
	"gridpermit/internal/model"
	"gridpermit/internal/repository"
	"gridpermit/internal/router"
	"gridpermit/internal/service"
	"gridpermit/internal/util"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	logger := util.NewLogger(slog.LevelInfo)
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err.Error())
		os.Exit(1)
	}

	db, err := gorm.Open(mysql.Open(cfg.DBDSN()), &gorm.Config{})
	if err != nil {
		logger.Error("connect database failed", "error", err.Error())
		os.Exit(1)
	}
	if err := db.AutoMigrate(
		&model.User{}, &model.ExecutionAck{}, &model.SwitchingPlan{}, &model.PermitStep{},
		&model.StepTransition{}, &model.Substation{}, &model.OperatorCertification{}, &model.AuditLog{},
	); err != nil {
		logger.Error("auto migrate failed", "error", err.Error())
		os.Exit(1)
	}
	if err := service.NewSeedService(db, logger).Seed(); err != nil {
		logger.Error("seed failed", "error", err.Error())
		os.Exit(1)
	}
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer redisClient.Close()

	userRepo := repository.NewUserRepository(db)
	executionRepo := repository.NewExecutionAckRepository(db)
	planRepo := repository.NewSwitchingPlanRepository(db)
	itemRepo := repository.NewPermitStepRepository(db)
	substationRepo := repository.NewSubstationRepository(db)
	certRepo := repository.NewOperatorCertificationRepository(db)

	userSvc := service.NewUserService(userRepo, logger)
	executionSvc := service.NewExecutionAckService(db, executionRepo, planRepo, itemRepo, logger)
	planSvc := service.NewSwitchingPlanService(db, planRepo, itemRepo, userRepo, logger)
	substationSvc := service.NewSubstationService(substationRepo, userRepo, logger)
	certSvc := service.NewOperatorCertificationService(db, certRepo, userRepo, logger)
	dashboardSvc := service.NewDashboardService(executionSvc, planSvc, substationSvc, certSvc, logger)

	userHandler := handler.NewUserHandler(userSvc, logger)
	executionHandler := handler.NewExecutionAckHandler(executionSvc, logger)
	planHandler := handler.NewSwitchingPlanHandler(planSvc, logger)
	itemHandler := handler.NewPermitStepHandler(planSvc, logger)
	substationHandler := handler.NewSubstationHandler(substationSvc, logger)
	certHandler := handler.NewOperatorCertificationHandler(certSvc, logger)
	dashboardHandler := handler.NewDashboardHandler(dashboardSvc, logger)
	uploadHandler := handler.NewUploadHandler(cfg, logger)
	auditLogHandler := handler.NewAuditLogHandler(db, logger)

	r := router.New(cfg, db, redisClient, logger, userHandler, executionHandler, planHandler, itemHandler,
		substationHandler, certHandler, dashboardHandler, uploadHandler, auditLogHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r.Setup(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("server starting", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server run failed", "error", err.Error())
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("server shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced to shutdown", "error", err.Error())
	}
	logger.Info("server stopped")
}
