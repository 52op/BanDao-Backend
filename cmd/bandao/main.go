package main

import (
	"fmt"
	"os"
	"path/filepath"

	"bandao-backend/internal/config"
	"bandao-backend/internal/db"
	"bandao-backend/internal/handlers"
	"bandao-backend/internal/middleware"
	"bandao-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load("config.toml")

	database, err := db.Open(cfg.Database.Path)
	if err != nil {
		fmt.Printf("数据库初始化失败: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// 种子数据
	if err := db.SeedCategories(database); err != nil {
		fmt.Printf("插入默认分类失败: %v\n", err)
	}
	if err := db.SeedTools(database); err != nil {
		fmt.Printf("插入默认工具失败: %v\n", err)
	}
	if err := db.SeedSettings(database); err != nil {
		fmt.Printf("插入默认设置失败: %v\n", err)
	}

	// 创建任务队列和清理服务
	queue := services.NewTaskQueue(cfg.Convert.MaxConcurrent)
	services.StartCleanup(cfg.Convert.TempDir, cfg.Convert.CleanupAgeHours)

	h := handlers.New(database, cfg, queue)

	// 根据配置设置 GIN 模式
	if cfg.Log.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	if cfg.Log.Level == "debug" {
		r.Use(gin.Logger())
	}
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.Security.AllowedOrigins))

	// 服务转换后的文件
	os.MkdirAll(cfg.Convert.TempDir, 0755)
	r.Static("/convert/output", filepath.Join(cfg.Convert.TempDir, "output"))

	// === 公开 API（浏览器直接访问，无认证） ===
	api := r.Group("/api")
	{
		api.GET("/tools", h.ListTools)
		api.GET("/tools/:slug", h.GetTool)
		api.GET("/categories", h.ListCategories)
		api.GET("/settings", h.GetSettings)
		api.POST("/usage/track", h.TrackUsage)
		api.POST("/unlock-codes/verify", h.VerifyUnlockCode)
	}

	// === 内部管理 API（Next.js 验证 session 后转发，需 internal secret） ===
	internal := r.Group("/internal")
	internal.Use(middleware.InternalAuth(cfg.Security.InternalSecret))
	{
		// 工具管理
		internal.GET("/tools", h.AdminListTools)
		internal.PUT("/tools/:slug", h.AdminUpdateTool)
		internal.PUT("/tools/reorder", h.AdminReorderTools)

		// 分类管理
		internal.GET("/categories", h.AdminListCategories)
		internal.POST("/categories", h.AdminCreateCategory)
		internal.PUT("/categories/:id", h.AdminUpdateCategory)
		internal.DELETE("/categories/:id", h.AdminDeleteCategory)

		// 设置管理
		internal.GET("/settings", h.AdminGetSettings)
		internal.PUT("/settings", h.AdminUpdateSettings)

		// 用户管理
		internal.GET("/users", h.AdminListUsers)
		internal.PUT("/users/:id", h.AdminUpdateUser)
		internal.POST("/users/sso-sync", h.SSOUserSync)

		// 使用统计
		internal.GET("/stats", h.AdminGetStats)

		// 解锁码
		internal.POST("/unlock-codes", h.AdminCreateUnlockCode)
		internal.GET("/unlock-codes", h.AdminListUnlockCodes)

		// 文件转换
		internal.POST("/convert/pdf-to-doc", h.ConvertPDFToDoc)
		internal.POST("/convert/image-compress", h.ConvertImageCompress)
		internal.POST("/convert/format", h.ConvertFormat)
	}

	fmt.Printf("办到后端服务启动: %s\n", cfg.Server.Address)
	if err := r.Run(cfg.Server.Address); err != nil {
		fmt.Printf("服务启动失败: %v\n", err)
		os.Exit(1)
	}
}
