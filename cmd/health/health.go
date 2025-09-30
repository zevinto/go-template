package health

import (
	"context"
	"fmt"
	"go-template/internal/config"
	"go-template/pkg/cachex"
	"go-template/pkg/databasex"
	"time"

	"github.com/urfave/cli/v3"
)

// HealthCommand 健康检查命令
var HealthCommand = &cli.Command{
	Name:    "health",
	Aliases: []string{"check", "status"},
	Usage:   "系统健康检查和诊断",
	Commands: []*cli.Command{
		{
			Name:   "check",
			Usage:  "执行完整的健康检查",
			Action: runHealthCheck,
		},
		{
			Name:   "database",
			Usage:  "检查数据库连接",
			Action: checkDatabase,
		},
		{
			Name:   "redis",
			Usage:  "检查 Redis 连接",
			Action: checkRedis,
		},
		{
			Name:   "info",
			Usage:  "显示系统信息",
			Action: showSystemInfo,
		},
	},
}

// runHealthCheck 执行完整的健康检查
func runHealthCheck(ctx context.Context, cmd *cli.Command) error {
	fmt.Println("🏥 Running comprehensive health check...")
	fmt.Println()

	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}

	var allHealthy = true

	// 检查数据库
	fmt.Print("📊 Database connection... ")
	if err := testDatabaseConnection(cfg); err != nil {
		fmt.Printf("❌ FAILED: %v\n", err)
		allHealthy = false
	} else {
		fmt.Println("✅ OK")
	}

	// 检查 Redis
	fmt.Print("🔴 Redis connection... ")
	if err := testRedisConnection(cfg); err != nil {
		fmt.Printf("❌ FAILED: %v\n", err)
		allHealthy = false
	} else {
		fmt.Println("✅ OK")
	}

	// 检查配置
	fmt.Print("⚙️  Configuration... ")
	if _, err := config.LoadConfig(getConfigPath(cmd)); err != nil {
		fmt.Printf("❌ FAILED: %v\n", err)
		allHealthy = false
	} else {
		fmt.Println("✅ OK")
	}

	fmt.Println()
	if allHealthy {
		fmt.Println("🎉 All systems are healthy!")
		return nil
	} else {
		fmt.Println("⚠️  Some systems have issues. Please check the details above.")
		return fmt.Errorf("health check failed")
	}
}

// checkDatabase 检查数据库连接
func checkDatabase(ctx context.Context, cmd *cli.Command) error {
	fmt.Println("📊 Checking database connection...")

	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}

	start := time.Now()
	err = testDatabaseConnection(cfg)
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("❌ Database connection failed: %v\n", err)
		return err
	}

	fmt.Printf("✅ Database connection successful!\n")
	fmt.Printf("   Driver: %s\n", cfg.Database.Driver)
	fmt.Printf("   Host: %s:%d\n", cfg.Database.Host, cfg.Database.Port)
	fmt.Printf("   Database: %s\n", cfg.Database.Database)
	fmt.Printf("   Response time: %v\n", duration)

	return nil
}

// checkRedis 检查 Redis 连接
func checkRedis(ctx context.Context, cmd *cli.Command) error {
	fmt.Println("🔴 Checking Redis connection...")

	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}

	start := time.Now()
	err = testRedisConnection(cfg)
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("❌ Redis connection failed: %v\n", err)
		return err
	}

	fmt.Printf("✅ Redis connection successful!\n")
	fmt.Printf("   Host: %s:%d\n", cfg.Redis.Host, cfg.Redis.Port)
	fmt.Printf("   Database: %d\n", cfg.Redis.DB)
	fmt.Printf("   Response time: %v\n", duration)

	return nil
}

// showSystemInfo 显示系统信息
func showSystemInfo(ctx context.Context, cmd *cli.Command) error {
	fmt.Println("💻 System Information:")
	fmt.Println()

	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}

	fmt.Printf("📋 Application:\n")
	fmt.Printf("   Name: %s\n", cfg.Server.Name)
	fmt.Printf("   Environment: %s\n", cfg.Server.Env)
	fmt.Printf("   Port: %d\n", cfg.Server.Port)
	fmt.Printf("   Address: %s\n", cfg.Server.GetAddress())
	fmt.Println()

	fmt.Printf("📊 Database:\n")
	fmt.Printf("   Driver: %s\n", cfg.Database.Driver)
	fmt.Printf("   Host: %s:%d\n", cfg.Database.Host, cfg.Database.Port)
	fmt.Printf("   Database: %s\n", cfg.Database.Database)
	fmt.Printf("   Max Open Connections: %d\n", cfg.Database.MaxOpenConns)
	fmt.Printf("   Max Idle Connections: %d\n", cfg.Database.MaxIdleConns)
	fmt.Println()

	fmt.Printf("🔴 Redis:\n")
	fmt.Printf("   Host: %s:%d\n", cfg.Redis.Host, cfg.Redis.Port)
	fmt.Printf("   Database: %d\n", cfg.Redis.DB)
	fmt.Printf("   Pool Size: %d\n", cfg.Redis.PoolSize)
	fmt.Printf("   Min Idle Connections: %d\n", cfg.Redis.MinIdleConns)
	fmt.Println()

	fmt.Printf("📝 Logger:\n")
	fmt.Printf("   Level: %s\n", cfg.Logger.Level)
	fmt.Printf("   Format: %s\n", cfg.Logger.Format)
	fmt.Printf("   File Path: %s\n", cfg.Logger.FilePath)
	fmt.Printf("   Development Mode: %v\n", cfg.Logger.Development)

	return nil
}

// testDatabaseConnection 测试数据库连接
func testDatabaseConnection(cfg *config.Config) error {
	dbConn, err := databasex.NewDatabase(&cfg.Database)
	if err != nil {
		return err
	}
	defer dbConn.Close()

	// 执行简单的 ping 测试
	return dbConn.Ping()
}

// testRedisConnection 测试 Redis 连接
func testRedisConnection(cfg *config.Config) error {
	redisClient, err := cachex.NewRedis(&cfg.Redis)
	if err != nil {
		return err
	}
	defer redisClient.Close()

	// 执行简单的 ping 测试
	ctx := context.Background()
	return redisClient.Ping(ctx).Err()
}

// loadConfig 加载配置的辅助函数
func loadConfig(cmd *cli.Command) (*config.Config, error) {
	configPath := getConfigPath(cmd)
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return cfg, nil
}

// getConfigPath 获取配置文件路径
func getConfigPath(cmd *cli.Command) string {
	configPath := cmd.String("config")
	if configPath == "" {
		configPath = "config/config.yaml"
	}
	return configPath
}
