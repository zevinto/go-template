# Go 项目模板

一个强大且生产就绪的 Go RESTful API 项目模板。本项目在构建时专注于清晰的架构、可维护性和最佳实践。

## 功能特性

本模板预置了一整套功能，以加速您的应用开发：

- **配置管理**: 基于 [Viper](https://github.com/spf13/viper)，支持 YAML 文件、环境变量以及通过结构体标签设置默认值。
- **HTTP 服务器**: 基于 [Gin](https://github.com/gin-gonic/gin)，一个高性能的 HTTP Web 框架。
- **结构化日志**: 使用 [Zap](https://github.com/uber-go/zap) 实现集中的结构化日志记录，并由 [Lumberjack](https://github.com/natefinch/lumberjack) 负责日志轮转。
- **统一错误处理**: 通过自定义错误类型 (`pkg/errorsx`) 和 Gin 中间件，提供了一套统一的错误处理机制，以确保一致的 JSON 错误响应。
- **JWT 认证**: 一个开箱即用的 JWT 工具包 (`pkg/jwtx`)，用于生成和验证访问令牌（Access Token）和刷新令牌（Refresh Token），并使用 UUIDv7 确保令牌 ID 的唯一性。
- **健壮的中间件栈**: 包含一系列必要的中间件，如 CORS、请求ID、追踪ID、速率限制和IP白名单等。
- **数据库支持**: 已预先配置好连接 MySQL、PostgreSQL 等数据库。
- **代码质量**: 遵循依赖注入、关注点分离和清晰的包结构等最佳实践。

## 快速开始

### 环境要求

- [Go](https://golang.org/dl/) 版本 1.21 或更高。
- 一个正在运行的 MySQL/PostgreSQL 和 Redis 实例（如果使用的话）。

### 安装与设置

1.  **克隆仓库:**
    ```sh
    git clone <your-repository-url>
    cd go-template
    ```

2.  **安装依赖:**
    ```sh
    go mod tidy
    ```

3.  **配置您的环境:**
    -   复制环境配置文件模板:
        ```sh
        cp .env.example .env
        ```
    -   编辑 `.env` 文件，设置您的数据库密码和 JWT 密钥:
        ```
        # .env
        APP_DATABASE_PASSWORD=your_database_password_here
        APP_JWT_SECRET=your_very_long_and_secure_secret_key_here
        ```

4.  **自定义主配置文件 (可选):**
    -   主配置文件位于 `config/config.yaml`。您可以在此文件中调整服务器端口、数据库详情等。
    -   请注意，在 `.env` 文件中设置的环境变量将始终覆盖 `config.yaml` 中的同名配置。

## 运行应用

在开发模式下运行此应用，请使用以下命令:

```sh
go run ./cmd/http/main.go
```

服务将会启动，通常监听在 `8080` 端口（此端口在 `config.yaml` 中定义）。

## 项目结构

```
.
├── cmd/http/         # 应用主入口
├── config/           # 配置文件 (例如, config.yaml)
├── internal/         # 内部应用逻辑 (不应被其他项目导入)
│   ├── config/       # 配置加载与验证逻辑
│   ├── middleware/   # 应用专属的中间件 (例如, 认证)
│   └── ...           # 其他内部包 (例如, handlers, services)
├── pkg/              # 可被其他项目复用的包
│   ├── configx/      # 配置相关的结构体定义
│   ├── errorsx/      # 统一的错误类型与错误码
│   ├── jwtx/         # JWT 工具
│   ├── loggerx/      # 结构化日志设置
│   ├── middlewarex/  # 通用的、可复用的 Gin 中间件
│   ├── response/     # 标准化的 API 响应格式化工具
│   └── utils/        # 通用工具函数
├── .env.example      # 环境变量模板文件
├── .gitignore        # Git 忽略文件
├── go.mod            # Go 模块定义
├── README.md         # 英文文档
└── README_zh-CN.md   # 中文文档
```
