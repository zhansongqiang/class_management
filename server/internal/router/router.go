package router

import (
	"class-management/internal/controller"
	"class-management/internal/middleware"
	"os"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 注册跨域中间件
	r.Use(middleware.CORS())

	// 静态文件服务（上传的图片）
	r.Static("/uploads", "./uploads")

	// API 路由组
	api := r.Group("/api")
	{
		// 公开接口
		auth := controller.AuthController{}
		api.POST("/login", auth.Login)

		// 系统信息（公开）
		system := controller.SystemController{}
		api.GET("/system/info", system.GetSystemInfo)

		// 需要认证的接口
		authGroup := api.Group("")
		authGroup.Use(middleware.Auth())
		{
			// 当前用户
			authGroup.GET("/user/info", auth.GetCurrentUser)
			authGroup.PUT("/user/password", auth.ChangePassword)

			// 单位信息管理（仅管理员）
			organization := controller.OrganizationController{}
			orgGroup := authGroup.Group("/organization").Use(middleware.RequireRoles("admin"))
			{
				orgGroup.GET("", organization.GetOrganization)
				orgGroup.PUT("", organization.UpdateOrganization)
			}

			// 用户管理（仅管理员）
			user := controller.UserController{}
			userGroup := authGroup.Group("/users").Use(middleware.RequireRoles("admin"))
			{
				userGroup.GET("", user.ListUsers)
				userGroup.POST("", user.CreateUser)
				userGroup.PUT("/:id", user.UpdateUser)
				userGroup.DELETE("/:id", user.DeleteUser)
				userGroup.POST("/:id/reset-password", user.ResetPassword)
			}

			// 班级管理
			class := controller.ClassController{}
			classGroup := authGroup.Group("/classes")
			{
				classGroup.GET("/grades", class.ListGrades)
				classGroup.GET("", class.ListClasses)
				classGroup.POST("", middleware.RequireRoles("admin", "principal"), class.CreateClass)
				classGroup.PUT("/:id", middleware.RequireRoles("admin", "principal"), class.UpdateClass)
				classGroup.DELETE("/:id", middleware.RequireRoles("admin"), class.DeleteClass)
			}

			// 评分管理
			score := controller.ScoreController{}
			scoreGroup := authGroup.Group("/scores")
			{
				scoreGroup.GET("/categories", score.ListCategories)
				scoreGroup.POST("/categories", middleware.RequireRoles("admin"), score.CreateCategory)
				scoreGroup.PUT("/categories/:id", middleware.RequireRoles("admin"), score.UpdateCategory)
				scoreGroup.DELETE("/categories/:id", middleware.RequireRoles("admin"), score.DeleteCategory)
				scoreGroup.POST("/items", middleware.RequireRoles("admin"), score.CreateScoreItem)
				scoreGroup.PUT("/items/:id", middleware.RequireRoles("admin"), score.UpdateScoreItem)
				scoreGroup.DELETE("/items/:id", middleware.RequireRoles("admin"), score.DeleteScoreItem)
				scoreGroup.POST("/records", score.CreateScoreRecord)
				scoreGroup.GET("/records", score.ListScoreRecords)
				scoreGroup.POST("/upload", score.UploadScorePhoto)
				scoreGroup.POST("/capture", score.CapturePhoto)
			}

			// 学期管理
			semester := controller.SemesterController{}
			semesterGroup := authGroup.Group("/semesters")
			{
				semesterGroup.GET("", semester.ListSemesters)
				semesterGroup.POST("", middleware.RequireRoles("admin"), semester.CreateSemester)
				semesterGroup.PUT("/:id", middleware.RequireRoles("admin"), semester.UpdateSemester)
				semesterGroup.DELETE("/:id", middleware.RequireRoles("admin"), semester.DeleteSemester)
			}

			// 统计分析
			stats := controller.StatsController{}
			statsGroup := authGroup.Group("/stats")
			{
				statsGroup.GET("/dashboard", stats.DashboardStats)
			statsGroup.GET("/available", stats.GetAvailableSemesters)
			statsGroup.GET("/weekly", stats.WeeklyStats)
			statsGroup.GET("/monthly", stats.MonthlyStats)
			statsGroup.GET("/semester", stats.SemesterStats)
			statsGroup.GET("/grade-report", stats.GradeReport)
			}

			// 评比标准管理（仅管理员）
			award := controller.AwardController{}
			awardGroup := authGroup.Group("/awards").Use(middleware.RequireRoles("admin"))
			{
				awardGroup.GET("/rules", award.ListRules)
				awardGroup.GET("/rules/:id", award.GetRule)
				awardGroup.POST("/rules", award.CreateRule)
				awardGroup.PUT("/rules/:id", award.UpdateRule)
				awardGroup.DELETE("/rules/:id", award.DeleteRule)
				awardGroup.GET("/types", award.ListAwardTypes)
			}

			// 获奖记录（所有登录用户可查看）
			authGroup.GET("/awards/class", award.GetClassAwards)

			// 评奖计算（所有登录用户可访问）
			authGroup.GET("/awards/calculate", award.CalculateAwards)

			// 导入功能（仅管理员）
			impt := controller.ImportController{}
			importGroup := authGroup.Group("/import").Use(middleware.RequireRoles("admin"))
			{
				importGroup.GET("/template/users", impt.DownloadUserTemplate)
				importGroup.GET("/template/users/json", impt.GetUserTemplate)
				importGroup.POST("/users", impt.ImportUsers)
				importGroup.GET("/template/classes", impt.DownloadClassTemplate)
				importGroup.GET("/template/classes/json", impt.GetClassTemplate)
				importGroup.POST("/classes", impt.ImportClasses)
			}

			// 数据备份/恢复（仅管理员）
			backup := controller.BackupController{}
			backupGroup := authGroup.Group("/backup").Use(middleware.RequireRoles("admin"))
			{
				backupGroup.GET("/export", backup.ExportDatabase)
				backupGroup.POST("/import", backup.ImportDatabase)
			}
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 确保上传目录存在
	os.MkdirAll("./uploads/score_photos", 0755)

	return r
}
