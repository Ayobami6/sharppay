package api

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sharppay/internal/controller"
	"sharppay/internal/middleware"
	"sharppay/internal/repository"
	"sharppay/internal/service"
	"sharppay/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type APIServer struct {
	addr string
	db   *sql.DB
}

func NewAPIServer(addr string, db *sql.DB) *APIServer {
	return &APIServer{addr: addr, db: db}
}

func (s *APIServer) Start() {
	router := gin.New()

	// Global Middleware
	router.Use(middleware.LoggerMiddleware())
	router.Use(gin.Recovery())

	// Initialize Repositories
	userRepo := repository.NewUserRepository(s.db)
	walletRepo := repository.NewWalletRepository(s.db)
	txRepo := repository.NewTransactionRepository(s.db)

	// Initialize Services
	walletService := service.NewWalletService(walletRepo, txRepo)
	authService := service.NewAuthService(userRepo, walletService)
	transferService := service.NewTransferService(userRepo, walletRepo, txRepo)
	txService := service.NewTransactionService(walletRepo, txRepo)
	systemService := service.NewSystemService("app.log")

	// Initialize Controllers
	authCtrl := controller.NewAuthController(authService)
	walletCtrl := controller.NewWalletController(walletService)
	transferCtrl := controller.NewTransferController(transferService)
	txCtrl := controller.NewTransactionController(txService, userRepo)
	systemCtrl := controller.NewSystemController(systemService)

	// Public Routes
	api := router.Group("/api/v1")
	authCtrl.RegisterRoutes(api.Group("/auth"))
	systemCtrl.RegisterRoutes(api.Group("/system"))

	// Protected Routes
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		walletCtrl.RegisterRoutes(protected.Group("/wallet"))
		transferCtrl.RegisterRoutes(protected.Group("/transfer"))
		txCtrl.RegisterRoutes(protected.Group("/transactions"))
	}

	srv := &http.Server{
		Addr:    s.addr,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Listen and serve error", zap.Error(err))
		}
	}()

	logger.Log.Info("Server started", zap.String("addr", s.addr))

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Log.Info("Server exiting")
}
