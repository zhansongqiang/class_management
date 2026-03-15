package model

import (
	"class-management/internal/config"
	"log"
	"os"
	"path/filepath"

	sqlite "github.com/glebarez/sqlite" // 纯 Go 实现的 SQLite 驱动
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB 初始化数据库
func InitDB() {
	cfg := config.AppConfig.Database

	// 确保数据目录存在
	dir := filepath.Dir(cfg.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("创建数据目录失败: %v", err)
	}

	// 连接数据库
	var err error
	DB, err = gorm.Open(sqlite.Open(cfg.Path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 启用 WAL 模式（提升并发性能）
	if err = DB.Exec("PRAGMA journal_mode=WAL").Error; err != nil {
		log.Printf("警告: 启用WAL模式失败: %v", err)
	}

	// 设置其他SQLite优化参数
	DB.Exec("PRAGMA synchronous=NORMAL")
	DB.Exec("PRAGMA cache_size=10000")
	DB.Exec("PRAGMA temp_store=MEMORY")

	log.Println("数据库连接成功，已启用WAL模式")

	// 自动迁移
	autoMigrate()

	// 初始化数据
	initData()
}

// autoMigrate 自动迁移数据库表结构
func autoMigrate() {
	err := DB.AutoMigrate(
		&Organization{},
		&User{},
		&Grade{},
		&Class{},
		&Student{},
		&ScoreCategory{},
		&ScoreItem{},
		&ScoreRecord{},
		&AwardRule{},
		&ClassAward{},
		&Semester{},
		&SystemLog{},
	)
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	log.Println("数据库表结构迁移完成")
}

// initData 初始化基础数据
func initData() {
	// 初始化单位信息
	initOrganization()

	// 初始化管理员账号
	initAdmin()

	// 初始化年级
	initGrades()

	// 初始化固定评分项目
	initScoreCategories()
}

// initOrganization 初始化单位信息
func initOrganization() {
	var count int64
	DB.Model(&Organization{}).Count(&count)
	if count > 0 {
		return
	}

	org := Organization{
		SchoolName:  "示例学校",
		Address:     "",
		Phone:       "",
		Logo:        "",
		Description: "九年一贯制学校综合管理平台",
	}

	if err := DB.Create(&org).Error; err != nil {
		log.Printf("创建单位信息失败: %v", err)
		return
	}

	log.Println("单位信息初始化完成")
}

// initAdmin 初始化管理员账号
func initAdmin() {
	adminCfg := config.AppConfig.Admin

	var count int64
	DB.Model(&User{}).Where("role = ?", RoleAdmin).Count(&count)
	if count > 0 {
		return
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(adminCfg.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("加密密码失败: %v", err)
		return
	}

	admin := User{
		Username:      adminCfg.Username,
		Password:      string(hashedPassword),
		Name:          "系统管理员",
		Role:          RoleAdmin,
		IsActive:      true,
		MustChangePwd: false, // 管理员不需要首次修改密码
	}

	if err := DB.Create(&admin).Error; err != nil {
		log.Printf("创建管理员账号失败: %v", err)
		return
	}

	log.Printf("管理员账号创建成功: %s", adminCfg.Username)
}

// initGrades 初始化年级数据
func initGrades() {
	var count int64
	DB.Model(&Grade{}).Count(&count)
	if count > 0 {
		return
	}

	gradeNames := []string{
		"一年级", "二年级", "三年级", "四年级", "五年级",
		"六年级", "七年级", "八年级", "九年级",
	}

	for i, name := range gradeNames {
		grade := Grade{
			Name:  name,
			Level: i + 1,
		}
		DB.Create(&grade)
	}

	log.Println("年级数据初始化完成")
}

// initScoreCategories 初始化固定评分项目
func initScoreCategories() {
	// 修复已存在的数据的 is_active 状态
	DB.Model(&ScoreCategory{}).Where("is_active = ?", false).Update("is_active", true)
	DB.Model(&ScoreItem{}).Where("is_active = ?", false).Update("is_active", true)

	var count int64
	DB.Model(&ScoreCategory{}).Where("is_fixed = ?", true).Count(&count)
	if count > 0 {
		return
	}

	// 固定评分项目（总分100分）
	fixedCategories := []struct {
		Name        string
		Code        string
		Description string
		MaxScore    float64
		Items       []struct {
			Name        string
			MaxScore    float64
			Description string
		}
	}{
		{
			Name:        "学生考勤",
			Code:        "attendance",
			Description: "学生考勤数据，满分20分，迟到一人扣0.2分",
			MaxScore:    20,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "出勤率", MaxScore: 20, Description: "迟到一人扣0.2分"},
			},
		},
		{
			Name:        "升旗集会",
			Code:        "assembly",
			Description: "升旗集会纪律评比，满分10分",
			MaxScore:    10,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "队列纪律", MaxScore: 5, Description: ""},
				{Name: "精神面貌", MaxScore: 5, Description: ""},
			},
		},
		{
			Name:        "课堂纪律",
			Code:        "classroom",
			Description: "课堂纪律评分，满分10分",
			MaxScore:    10,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "课堂秩序", MaxScore: 5, Description: ""},
				{Name: "学习氛围", MaxScore: 5, Description: ""},
			},
		},
		{
			Name:        "仪表仪容",
			Code:        "appearance",
			Description: "仪表仪容评分，满分10分",
			MaxScore:    10,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "着装规范", MaxScore: 5, Description: ""},
				{Name: "个人卫生", MaxScore: 5, Description: ""},
			},
		},
		{
			Name:        "卫生",
			Code:        "hygiene",
			Description: "卫生评分，满分20分",
			MaxScore:    20,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "教室卫生", MaxScore: 8, Description: ""},
				{Name: "走廊卫生", MaxScore: 6, Description: ""},
				{Name: "卫生角", MaxScore: 6, Description: ""},
			},
		},
		{
			Name:        "眼操",
			Code:        "eye_exercise",
			Description: "眼保健操评分，满分10分",
			MaxScore:    10,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "做操规范", MaxScore: 5, Description: ""},
				{Name: "组织有序", MaxScore: 5, Description: ""},
			},
		},
		{
			Name:        "跑操",
			Code:        "morning_run",
			Description: "跑操评分，满分10分",
			MaxScore:    10,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "队形整齐", MaxScore: 4, Description: ""},
				{Name: "精神面貌", MaxScore: 3, Description: ""},
				{Name: "口令响亮", MaxScore: 3, Description: ""},
			},
		},
		{
			Name:        "公物管理",
			Code:        "property",
			Description: "公物管理评分，满分10分",
			MaxScore:    10,
			Items: []struct {
				Name        string
				MaxScore    float64
				Description string
			}{
				{Name: "课桌椅维护", MaxScore: 4, Description: ""},
				{Name: "电器管理", MaxScore: 3, Description: ""},
				{Name: "门窗维护", MaxScore: 3, Description: ""},
			},
		},
	}

	// 创建固定项目
	for _, cat := range fixedCategories {
		category := ScoreCategory{
			Name:        cat.Name,
			Code:        cat.Code,
			IsFixed:     true,
			MaxScore:    cat.MaxScore,
			Description: cat.Description,
			IsActive:    true,
		}
		DB.Create(&category)

		for i, item := range cat.Items {
			scoreItem := ScoreItem{
				CategoryID: category.ID,
				Name:       item.Name,
				MaxScore:   item.MaxScore,
				SortOrder:  i + 1,
				IsActive:   true,
			}
			DB.Create(&scoreItem)
		}
	}

	// 加分项目（自定义，非固定）
	bonusCategory := ScoreCategory{
		Name:        "加分项目",
		Code:        "bonus",
		IsFixed:     false,
		MaxScore:    0, // 加分项目无上限
		Description: "加分项目：好人好事、学生竞赛获奖等",
		IsActive:    true,
	}
	DB.Create(&bonusCategory)

	bonusItems := []struct {
		Name     string
		MaxScore float64
	}{
		{Name: "好人好事", MaxScore: 5},
		{Name: "竞赛获奖", MaxScore: 10},
		{Name: "其他加分", MaxScore: 5},
	}

	for i, item := range bonusItems {
		scoreItem := ScoreItem{
			CategoryID: bonusCategory.ID,
			Name:       item.Name,
			MaxScore:   item.MaxScore,
			SortOrder:  i + 1,
			IsActive:   true,
		}
		DB.Create(&scoreItem)
	}

	log.Println("固定评分项目初始化完成（共8个固定项目+1个加分项目）")

	// 初始化评比规则
	initAwardRules()
}

// initAwardRules 初始化评比规则
func initAwardRules() {
	var count int64
	DB.Model(&AwardRule{}).Count(&count)
	if count > 0 {
		return
	}

	// 默认评比规则（适用于2025-2026学年第二学期）
	defaultRules := []AwardRule{
		{
			Name:        "文明班评选标准",
			AwardType:   "文明班",
			GradeLevel:  "",       // 全部年级
			MinScore:    90,       // 最低得分率90%
			MaxRank:     0,        // 不限制排名
			ScoreRatio:  1.0,
			Semester:    "2025-2026-2",
			Description: "学期总得分率达到90%及以上的班级可获得文明班称号",
			IsActive:    true,
		},
		{
			Name:        "双优班评选标准",
			AwardType:   "双优班",
			GradeLevel:  "",       // 全部年级
			MinScore:    95,       // 最低得分率95%
			MaxRank:     3,        // 年级排名前3名
			ScoreRatio:  1.0,
			Semester:    "2025-2026-2",
			Description: "学期总得分率达到95%且年级排名前3名的班级可获得双优班称号",
			IsActive:    true,
		},
	}

	for _, rule := range defaultRules {
		DB.Create(&rule)
	}

	log.Println("评比规则初始化完成")
}
