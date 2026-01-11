package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRequest 用户注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6,max=128"`
	Email    string `json:"email" binding:"required,email"`
}

// RegisterResponse 用户注册响应
type RegisterResponse struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Message  string `json:"message"`
}

// RegisterHandler 处理用户注册请求
//
// @router /v1/user/register [POST]
func RegisterHandler(c *gin.Context) {
	var req RegisterRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	// TODO: 实现用户注册逻辑
	// 1. 检查用户名是否已存在
	// 2. 加密密码
	// 3. 保存用户到数据库
	// 4. 返回注册结果

	// 示例响应
	c.JSON(http.StatusCreated, RegisterResponse{
		UserID:   12345,
		Username: req.Username,
		Message:  "User registered successfully",
	})
}
