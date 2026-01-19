package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"wechat-callback-service/config"
	"wechat-callback-service/handler"
	"wechat-callback-service/logger"
	"wechat-callback-service/pkg/database"
	"wechat-callback-service/pkg/middleware"
)

var (
	configFile = flag.String("config", "config.yaml", "配置文件路径")
)

func main() {
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	if err := logger.Init(
		cfg.Logging.Level,
		cfg.Logging.FilePath,
		cfg.Logging.MaxSize,
		cfg.Logging.MaxBackups,
		cfg.Logging.MaxAge,
		cfg.Logging.Compress,
	); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	logger.Info("Logger initialized", "level", cfg.Logging.Level)

	// 初始化数据库
	if err := database.Init(&cfg.Database); err != nil {
		logger.Error("Failed to init database", "error", err.Error())
		log.Fatalf("Failed to init database: %v", err)
	}
	defer database.Close()
	logger.Info("Database connected")

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由
	router := gin.New()
	router.Use(middleware.Recovery())
	router.Use(middleware.RequestLogger())

	// 创建处理器
	callbackHandler := handler.NewCallbackHandler(cfg.WeChat.Token, cfg.WeChat.EncodingAESKey)
	healthHandler := handler.NewHealthHandler()

	// 注册路由
	router.GET("/callback", callbackHandler.HandleURLVerification)
	router.POST("/callback", callbackHandler.HandleCallback)
	router.GET("/health", healthHandler.HandleHealth)

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	// 启动服务器
	go func() {
		logger.Info("Server started",
			"port", cfg.Server.Port,
			"mode", cfg.Server.Mode,
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed to start", "error", err.Error())
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// 等待中断信号优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Server is shutting down...")

	// 设置5秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err.Error())
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited")
}
