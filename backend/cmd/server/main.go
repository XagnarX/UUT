package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bsc-erc20-monitor/internal/api/handlers"
	"bsc-erc20-monitor/internal/api/middleware"
	"bsc-erc20-monitor/internal/blockchain"
	"bsc-erc20-monitor/internal/config"
	"bsc-erc20-monitor/internal/repository"
	"bsc-erc20-monitor/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Failed to load config: %v", err)
	}

	logrus.SetLevel(cfg.LogLevel)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	db, err := repository.NewDatabase(cfg.Database)
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	tokenRepo := repository.NewTokenRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	suspiciousRepo := repository.NewSuspiciousActivityRepository(db)
	configRepo := repository.NewConfigRepository(db)

	tokenService := service.NewTokenService(tokenRepo)
	transactionService := service.NewTransactionService(transactionRepo)
	analyzerService := service.NewAnalyzerService(transactionRepo, suspiciousRepo)
	configService := service.NewConfigService(configRepo)

	blockchainClient, err := blockchain.NewClient(cfg.Blockchain.RPCURL)
	if err != nil {
		logrus.Fatalf("Failed to create blockchain client: %v", err)
	}

	monitorService := service.NewMonitorService(
		blockchainClient,
		tokenService,
		transactionService,
		analyzerService,
		cfg,
	)

	go func() {
		if err := monitorService.Start(); err != nil {
			logrus.Errorf("Monitor service failed: %v", err)
		}
	}()

	router := setupRouter(
		tokenService,
		transactionService,
		analyzerService,
		configService,
		monitorService,
	)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	go func() {
		logrus.Infof("Server starting on port %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	monitorService.Stop()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server exited")
}

func setupRouter(
	tokenService *service.TokenService,
	transactionService *service.TransactionService,
	analyzerService *service.AnalyzerService,
	configService *service.ConfigService,
	monitorService *service.MonitorService,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(middleware.Logger())
	router.Use(middleware.CORS())
	router.Use(middleware.Recovery())

	api := router.Group("/api/v1")
	{
		tokenHandler := handlers.NewTokenHandler(tokenService)
		api.GET("/tokens", tokenHandler.GetTokens)
		api.POST("/tokens", tokenHandler.CreateToken)
		api.PUT("/tokens/:id", tokenHandler.UpdateToken)
		api.DELETE("/tokens/:id", tokenHandler.DeleteToken)

		transactionHandler := handlers.NewTransactionHandler(transactionService)
		api.GET("/transactions", transactionHandler.GetTransactions)
		api.GET("/transactions/:hash", transactionHandler.GetTransaction)

		analyzerHandler := handlers.NewAnalyzerHandler(analyzerService)
		api.GET("/suspicious", analyzerHandler.GetSuspiciousActivities)
		api.PUT("/suspicious/:id", analyzerHandler.UpdateSuspiciousActivity)
		api.GET("/analytics", analyzerHandler.GetAnalytics)

		configHandler := handlers.NewConfigHandler(configService)
		api.GET("/config", configHandler.GetConfigs)
		api.PUT("/config", configHandler.UpdateConfig)

		systemHandler := handlers.NewSystemHandler(monitorService)
		api.GET("/status", systemHandler.GetStatus)
		api.POST("/control/start", systemHandler.StartMonitoring)
		api.POST("/control/stop", systemHandler.StopMonitoring)
	}

	return router
}