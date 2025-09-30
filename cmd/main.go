package main

import (
	"context"
	"fmt"
	"os"

	"go-template/cmd/config"
	"go-template/cmd/health"
	"go-template/cmd/http"
	"go-template/cmd/migrate"

	"github.com/urfave/cli/v3"
)

const (
	// AppName 应用名称
	AppName = "go-template"
	// AppVersion 应用版本
	AppVersion = "1.0.0"
	// AppUsage 应用描述
	AppUsage = "A modern Go web application template with CLI interface"
)

func main() {
	app := &cli.Command{
		Name:    AppName,
		Version: AppVersion,
		Usage:   AppUsage,
		Authors: []any{
			map[string]any{
				"Name":  "zevinto",
				"Email": "zevinto.im@gmail.com",
			},
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Value:   "config/config.yaml",
				Usage:   "配置文件路径",
			},
			&cli.StringFlag{
				Name:    "env",
				Aliases: []string{"e"},
				Value:   "development",
				Usage:   "运行环境 (development, test, production)",
			},
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"vv"},
				Usage:   "启用详细输出",
			},
		},
		Commands: []*cli.Command{
			http.ServeCommand,
			migrate.MigrateCommand,
			config.ConfigCommand,
			health.HealthCommand,
			{
				Name:    "version",
				Aliases: []string{"v"},
				Usage:   "显示版本信息",
				Action:  showVersion,
			},
		},
		DefaultCommand: "serve", // 默认执行 serve 命令
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// showVersion 显示版本信息
func showVersion(ctx context.Context, cmd *cli.Command) error {
	fmt.Printf("%s version %s\n", AppName, AppVersion)
	fmt.Printf("Built with Go %s\n", "1.21+")
	return nil
}
