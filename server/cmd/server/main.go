package main

import (
	"class-management/internal/config"
	"class-management/internal/model"
	"class-management/internal/router"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化数据库
	model.InitDB()

	// 设置运行模式
	if config.AppConfig.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 设置路由
	r := router.SetupRouter()

	// 启动服务器
	port := config.AppConfig.Server.Port
	log.Printf("服务器启动成功，监听端口: %d", port)
	log.Printf("访问地址: http://localhost:%d", port)
	log.Printf("API文档: http://localhost:%d/api", port)

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
