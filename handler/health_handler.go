package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"wechat-callback-service/pkg/database"
)

// HealthHandler 健康检查处理器
type HealthHandler struct{}

// NewHealthHandler 创建健康检查处理器
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// HandleHealth 处理健康检查请求
func (h *HealthHandler) HandleHealth(c *gin.Context) {
	// 检查数据库连接
	dbStatus := "UP"
	if err := database.DB.Ping(); err != nil {
		dbStatus = "DOWN"
	}

	// 返回健康状态
	if dbStatus == "UP" {
		c.JSON(http.StatusOK, HealthResponse{
			Status:   "UP",
			Database: dbStatus,
		})
	} else {
		c.JSON(http.StatusServiceUnavailable, HealthResponse{
			Status:   "DOWN",
			Database: dbStatus,
		})
	}
}
