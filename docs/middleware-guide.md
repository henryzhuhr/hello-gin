# 路由中间件使用指南

## 为单个路由添加中间件

### 方式一：在 RouteConfig 中使用 Middlewares 字段

现在 `RouteConfig` 支持 `Middlewares` 字段，可以为每个路由单独配置中间件：

```go
Routes: []RouteConfig{
    {
        Method:  http.MethodPost,
        Path:    "/register",
        Handler: user.RegisterHandler,
        Middlewares: []gin.HandlerFunc{
            LoggerMiddleware(),    // 日志中间件
            RateLimitMiddleware(), // 限流中间件
        },
    },
}
```

### 方式二：直接使用 Gin 的链式调用

也可以直接在 Gin Engine 上使用中间件：

```go
engine.POST("/v1/user/register", 
    LoggerMiddleware(),
    AuthMiddleware(),
    user.RegisterHandler,
)
```

## 中间件的三个层级

### 1. 全局中间件

应用于所有路由：

```go
engine := gin.Default() // 已包含 Logger 和 Recovery 中间件
engine.Use(CustomGlobalMiddleware())
```

### 2. 路由组级别中间件

应用于某个路由组的所有路由：

```go
userGroup := RouteGroup{
    Prefix: "/v1/user",
    Middlewares: []gin.HandlerFunc{
        AuthMiddleware(), // 组内所有路由都需要认证
    },
    Routes: []RouteConfig{...},
}
```

### 3. 路由级别中间件

只应用于特定路由：

```go
{
    Method:  http.MethodPost,
    Path:    "/register",
    Handler: user.RegisterHandler,
    Middlewares: []gin.HandlerFunc{
        RateLimitMiddleware(), // 只对注册接口限流
    },
}
```

## 中间件执行顺序

中间件的执行顺序为：**全局中间件 → 路由组中间件 → 路由级中间件 → Handler**

```
请求 → 全局中间件 → 路由组中间件 → 路由中间件 → Handler → 响应
```

## 示例场景

### 场景 1：公开的注册接口，只需要日志和限流

```go
{
    Method:  http.MethodPost,
    Path:    "/register",
    Handler: user.RegisterHandler,
    Middlewares: []gin.HandlerFunc{
        LoggerMiddleware(),
        RateLimitMiddleware(),
    },
}
```

### 场景 2：需要认证的用户资料接口

```go
{
    Method:  http.MethodGet,
    Path:    "/profile",
    Handler: user.GetProfileHandler,
    Middlewares: []gin.HandlerFunc{
        AuthMiddleware(), // 必须登录
    },
}
```

### 场景 3：管理员接口，需要认证和权限检查

```go
{
    Method:  http.MethodDelete,
    Path:    "/user/:id",
    Handler: admin.DeleteUserHandler,
    Middlewares: []gin.HandlerFunc{
        AuthMiddleware(),
        AdminOnlyMiddleware(),
    },
}
```

## 编写自定义中间件

中间件就是一个返回 `gin.HandlerFunc` 的函数：

```go
func CustomMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 请求处理前的逻辑
        log.Println("Before request")
        
        // 调用下一个中间件或 Handler
        c.Next()
        
        // 请求处理后的逻辑
        log.Println("After request")
    }
}
```

### 中止请求链

如果验证失败，可以使用 `c.Abort()` 中止后续处理：

```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "unauthorized"})
            c.Abort() // 中止，不会执行后续的中间件和 Handler
            return
        }
        c.Next()
    }
}
```

## 可用的中间件

项目中已经提供了一些示例中间件（在 `internal/routes/middlewares.go`）：

- `LoggerMiddleware()` - 记录请求日志
- `AuthMiddleware()` - 认证检查
- `RateLimitMiddleware()` - 限流（需实现具体逻辑）

可以根据需要扩展更多中间件。
