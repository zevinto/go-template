package http

import (
	"context"
	"go-template/cmd/common"
	"go-template/internal/repository"
	"go-template/internal/router"
	"go-template/pkg/cachex"
	"go-template/pkg/databasex"
	"go-template/pkg/loggerx"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/urfave/cli/v3"
	"go.uber.org/zap"
)

// ServeCommand HTTP 服务器命令
var ServeCommand = &cli.Command{
	Name:    "serve",
	Aliases: []string{"server", "s"},
	Usage:   "启动 HTTP 服务器",
	Action:  runServer,
	Flags: []cli.Flag{
		&cli.IntFlag{
			Name:    "port",
			Aliases: []string{"p"},
			Value:   0,
			Usage:   "服务器监听端口 (覆盖配置文件)",
		},
		&cli.StringFlag{
			Name:  "host",
			Value: "",
			Usage: "服务器监听地址 (如果支持的话)",
		},
	},
}

// runServer 启动 HTTP 服务器
func runServer(ctx context.Context, cmd *cli.Command) error {
	// 1. 设置通用配置和日志
	cfg, err := common.SetupCommand(cmd)
	if err != nil {
		return err
	}
	defer loggerx.Sync()

	// 覆盖配置中的服务器设置（如果提供了命令行参数）
	if port := cmd.Int("port"); port > 0 {
		cfg.Server.Port = port
	}

	loggerx.Info("HTTP Server starting",
		zap.String("env", cmd.String("env")),
		zap.String("config", cmd.String("config")),
		zap.String("address", cfg.Server.GetAddress()),
	)

	// 3. 初始化数据库连接
	dbConn, err := databasex.NewDatabase(&cfg.Database)
	if err != nil {
		loggerx.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer dbConn.Close()
	loggerx.Info("Database connection established successfully")

	// 4. 初始化 GORM
	gormDB, err := repository.NewGorm(dbConn, cfg.Database.Driver)
	if err != nil {
		loggerx.Fatal("Failed to initialize GORM", zap.Error(err))
	}
	loggerx.Info("GORM initialized successfully")

	// 5. 初始化 Redis 客户端
	redisClient, err := cachex.NewRedis(&cfg.Redis)
	if err != nil {
		loggerx.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()
	loggerx.Info("Redis connection established successfully")

	// 6. 初始化 Gin 路由
	ginRouter := router.NewRouter(gormDB, redisClient)
	loggerx.Info("Router initialized successfully")

	// 7. 启动 HTTP 服务器
	server := &http.Server{
		Addr:         cfg.Server.GetAddress(),
		Handler:      ginRouter,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// 启动服务器（非阻塞）
	go func() {
		loggerx.Info("HTTP server listening", zap.String("address", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			loggerx.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()

	// 8. 实现优雅关闭
	return gracefulShutdown(server)
}

// gracefulShutdown 实现优雅关闭
func gracefulShutdown(server *http.Server) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	loggerx.Info("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		loggerx.Error("Server forced to shutdown", zap.Error(err))
		return err
	}

	loggerx.Info("Server exited gracefully")
	return nil
}
