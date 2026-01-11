// Package routes
package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RouteConfig 路由配置
type RouteConfig struct {
	Method      string            // HTTP 方法 (GET, POST, PUT, DELETE 等)
	Path        string            // 路由路径
	Handler     gin.HandlerFunc   // 处理函数
	Middlewares []gin.HandlerFunc // 路由级中间件
}

// RouteGroup 路由组配置
type RouteGroup struct {
	Prefix      string            // 路由组前缀
	Routes      []RouteConfig     // 路由列表
	Middlewares []gin.HandlerFunc // 组级中间件
}

// InitHTTPServer 初始化HTTP服务，支持添加路由和路由组
func InitHTTPServer() *gin.Engine {
	engine := gin.Default()

	registerGlobalRoutes(engine)
	return engine
}

// registerRoute 注册单个路由
func registerRoute(engine *gin.Engine, config RouteConfig) {
	// 合并中间件和处理函数
	handlers := append(config.Middlewares, config.Handler)

	switch config.Method {
	case http.MethodGet:
		engine.GET(config.Path, handlers...)
	case http.MethodPost:
		engine.POST(config.Path, handlers...)
	case http.MethodPut:
		engine.PUT(config.Path, handlers...)
	case http.MethodDelete:
		engine.DELETE(config.Path, handlers...)
	case http.MethodPatch:
		engine.PATCH(config.Path, handlers...)
	case http.MethodHead:
		engine.HEAD(config.Path, handlers...)
	case http.MethodOptions:
		engine.OPTIONS(config.Path, handlers...)
	default:
		engine.Handle(config.Method, config.Path, handlers...)
		engine.Handle(config.Method, config.Path, config.Handler)
	}
}

// registerRouteGroup 注册路由组
func registerRouteGroup(engine *gin.Engine, groupConfig RouteGroup) {
	group := engine.Group(groupConfig.Prefix)

	// 应用组级中间件
	if len(groupConfig.Middlewares) > 0 {
		group.Use(groupConfig.Middlewares...)
	}

	// 注册路由组中的所有路由
	for _, route := range groupConfig.Routes {
		registerRouteInGroup(group, route)
	}
}

// registerRouteInGroup 在路由组中注册单个路由
func registerRouteInGroup(group *gin.RouterGroup, config RouteConfig) {
	// 合并中间件和处理函数
	handlers := append(config.Middlewares, config.Handler)

	switch config.Method {
	case http.MethodGet:
		group.GET(config.Path, handlers...)
	case http.MethodPost:
		group.POST(config.Path, handlers...)
	case http.MethodPut:
		group.PUT(config.Path, handlers...)
	case http.MethodDelete:
		group.DELETE(config.Path, handlers...)
	case http.MethodPatch:
		group.PATCH(config.Path, handlers...)
	case http.MethodHead:
		group.HEAD(config.Path, handlers...)
	case http.MethodOptions:
		group.OPTIONS(config.Path, handlers...)
	default:
		group.Handle(config.Method, config.Path, handlers...)
	}
}
