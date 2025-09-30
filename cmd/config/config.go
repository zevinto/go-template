package config

import (
	"context"
	"fmt"
	"go-template/internal/config"
	"os"

	"github.com/urfave/cli/v3"
	"gopkg.in/yaml.v3"
)

// ConfigCommand 配置管理命令
var ConfigCommand = &cli.Command{
	Name:    "config",
	Aliases: []string{"cfg"},
	Usage:   "配置文件管理",
	Commands: []*cli.Command{
		{
			Name:   "show",
			Usage:  "显示当前配置",
			Action: showConfig,
		},
		{
			Name:   "validate",
			Usage:  "验证配置文件",
			Action: validateConfig,
		},
		{
			Name:   "example",
			Usage:  "生成示例配置文件",
			Action: generateExampleConfig,
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:    "output",
					Aliases: []string{"o"},
					Value:   "config/config.example.yaml",
					Usage:   "输出文件路径",
				},
			},
		},
	},
}

// showConfig 显示当前配置
func showConfig(ctx context.Context, cmd *cli.Command) error {
	configPath := cmd.String("config")
	if configPath == "" {
		configPath = "config/config.yaml"
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// 将配置转换为 YAML 格式输出
	yamlData, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config to YAML: %w", err)
	}

	fmt.Printf("📋 Current Configuration (from %s):\n", configPath)
	fmt.Println("---")
	fmt.Print(string(yamlData))
	fmt.Println("---")

	return nil
}

// validateConfig 验证配置文件
func validateConfig(ctx context.Context, cmd *cli.Command) error {
	configPath := cmd.String("config")
	if configPath == "" {
		configPath = "config/config.yaml"
	}

	fmt.Printf("🔍 Validating configuration file: %s\n", configPath)

	_, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Printf("❌ Configuration validation failed: %v\n", err)
		return err
	}

	fmt.Println("✅ Configuration is valid!")
	return nil
}

// generateExampleConfig 生成示例配置文件
func generateExampleConfig(ctx context.Context, cmd *cli.Command) error {
	outputPath := cmd.String("output")

	fmt.Println("Generating example configuration file...", outputPath)

	exampleConfig := `# Go Template 应用配置示例
server:
  name: "go-template"
  port: 8080
  env: "development"
  read_timeout: "30s"
  write_timeout: "30s"
  idle_timeout: "60s"

database:
  driver: "mysql"
  host: "127.0.0.1"
  port: 3306
  database: "go_template"
  username: "root"
  password: "your_password"
  charset: "utf8mb4"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime: "1h"
  conn_max_idle_time: "10m"
  ssl_mode: "disable"

redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  db: 0
  pool_size: 10
  min_idle_conns: 2
  idle_timeout: "5m"

jwt:
  secret: "your-secret-key-here"
  issuer: "go-template"
  access_ttl: "24h"
  refresh_ttl: "168h"

logger:
  level: "debug"
  format: "json"
  file_path: "logs"
  file_name: "app.log"
  max_size: 50
  max_backups: 5
  max_age: 7
  compress: true
  enable_console: true
  enable_caller: true
  enable_stacktrace: false
  development: true
`

	err := os.WriteFile(outputPath, []byte(exampleConfig), 0644)
	if err != nil {
		return fmt.Errorf("failed to write example config: %w", err)
	}

	fmt.Printf("📝 Example configuration file generated: %s\n", outputPath)
	fmt.Println("✅ You can copy and modify this file for your environment")

	return nil
}
