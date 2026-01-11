package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/handler/user"
)

func registerUserRoutes(engine *gin.Engine) {
	// 使用路由组方式，更易于管理和添加中间件
	userGroup := RouteGroup{
		Prefix: "/v1/user",
		Routes: []RouteConfig{
			{
				Method:  http.MethodPost,
				Path:    "/register",
				Handler: user.RegisterHandler,
				// 为单个路由添加中间件
				Middlewares: []gin.HandlerFunc{
					LoggerMiddleware(),    // 日志中间件
					RateLimitMiddleware(), // 限流中间件
				},
			},
			// 后续可以添加更多用户相关路由
			// {
			//     Method:  http.MethodPost,
			//     Path:    "/login",
			//     Handler: user.LoginHandler,
			//     Middlewares: []gin.HandlerFunc{
			//         LoggerMiddleware(),
			//     },
			// },
			// {
			//     Method:  http.MethodGet,
			//     Path:    "/profile",
			//     Handler: user.GetProfileHandler,
			//     Middlewares: []gin.HandlerFunc{
			//         AuthMiddleware(), // 需要认证才能访问
			//     },
			// },
		},
		Middlewares: []gin.HandlerFunc{
			// 可以在这里添加用户路由组级别的中间件
			// 这些中间件会应用到组内所有路由
		},
	}

	// 注册路由组
	registerRouteGroup(engine, userGroup)
}
