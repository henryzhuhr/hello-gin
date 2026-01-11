# Hello-Gin

## 项目结构

项目结构参考 [go-backend-clean-architecture](https://github.com/amitshekhariitbhu/go-backend-clean-architecture)

```bash
.
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── domain/                # 纯业务核心（无任何外部依赖）
│   │   ├── user.go            # 实体
│   │   └── user_repository.go # 接口：type UserRepository interface { ... }
│   │
│   ├── app/                   # 应用服务（用例/Use Cases）
│   │   └── user_service.go    # 实现业务流程，依赖 domain 接口
│   │
│   ├── interfaces/            # ✅ 入站适配器（HTTP/gRPC 入口）
│   │   ├── http/              # Gin handlers、路由、中间件
│   │   │   ├── handlers/
│   │   │   │   └── user_handler.go
│   │   │   └── routes.go
│   │   │
│   │   └── rpc/               # gRPC 服务实现（调用 app 层）
│   │       └── user_service.go  # 实现 .proto 生成的接口，只做协议转换
│   │
│   └── infra/                 # ✅ 出站适配器（技术实现）
│       ├── database/          # 实现 domain.UserRepository
│       │   └── user_repository_impl.go
│       ├── cache/             # Redis 实现（如果 domain 有 Cache 接口）
│       └── mq/                # Kafka/RabbitMQ 客户端等
├── pkg/                       # 可复用的公共包（如果项目拆成多个微服务可放这里）
│   └── someutil/
├── api/                       # .proto 文件（gRPC 接口定义）
│   └── user/
│       └── user.proto
├── scripts/                   # 脚本（如 protoc 生成、数据库迁移）
│   └── generate.sh
├── go.mod
├── go.sum
└── README.md
```


