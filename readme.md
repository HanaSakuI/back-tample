# golang-back-template
go 项目后端框架模板 （用于初始搭建新的golang-web项目）

# 包含
## jwt鉴权
## logger中间件
## mysql连接
## gin 路由

# 项目结构

``` txt 
project/                  # 项目根目录
├── cmd/                    # 程序入口
│   └── api/                # API服务入口
│       └── main.go         # 主函数，初始化并启动服务
├── config/                 # 配置相关
│   ├── config.go           # 配置结构体定义
│   └── config.yaml         # 配置文件（数据库、JWT、日志等）
├── internal/               # 内部代码（不对外暴露）
│   ├── handler/            # 路由处理器（控制器）
│   │   └── user_handler.go # 用户相关接口
│   ├── service/            # 业务逻辑层
│   │   ├── user_service.go
│   │   └── record_service.go
│   ├── repository/         # 数据访问层（与数据库交互）
│   │   ├── user_repo.go
│   │   └── record_repo.go
│   ├── model/              # 数据模型（数据库表映射）
│   │   ├── user.go
│   │   └── record.go
│   ├── middleware/         # 中间件
│   │   ├── jwt_middleware.go # JWT认证中间件
│   └──   └── log_middleware.go # 日志中间件
├── utils/
│       ├── jwt.go          # JWT生成与解析
│       └── logger.go       # 日志工具
├── pkg/                    # 可复用公共包（可对外暴露）
│   ├── db/                 # 数据库连接
│   │   └── mysql.go
│   └── resp/               # 统一响应格式
│       └── response.go
├── router/                 # 路由定义
│   └── router.go           # 注册所有路由
├── go.mod                  # 依赖管理
└── README.md               # 项目说明
```
