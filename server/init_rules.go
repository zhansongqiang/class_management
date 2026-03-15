package main

import (
	"class-management/internal/config"
	"class-management/internal/model"
	"log"
)

func main() {
	config.LoadConfig()
	model.InitDB()

	// 检查是否已有评比规则
	var count int64
	model.DB.Model(&model.AwardRule{}).Count(&count)
	if count > 0 {
		log.Printf("已有 %d 条评比规则，跳过初始化", count)
		return
	}

	// 插入默认评比规则
	rules := []model.AwardRule{
		{
			Name:        "文明班评选标准",
			AwardType:   "文明班",
			GradeLevel:  "",
			MinScore:    90,
			MaxRank:     0,
			ScoreRatio:  1.0,
			Semester:    "2025-2026-2",
			Description: "学期总得分率达到90%及以上的班级可获得文明班称号",
			IsActive:    true,
		},
		{
			Name:        "双优班评选标准",
			AwardType:   "双优班",
			GradeLevel:  "",
			MinScore:    95,
			MaxRank:     3,
			ScoreRatio:  1.0,
			Semester:    "2025-2026-2",
			Description: "学期总得分率达到95%且年级排名前3名的班级可获得双优班称号",
			IsActive:    true,
		},
	}

	for _, rule := range rules {
		if err := model.DB.Create(&rule).Error; err != nil {
			log.Printf("创建规则失败: %v", err)
		} else {
			log.Printf("创建规则: %s", rule.Name)
		}
	}

	log.Println("评比规则初始化完成")
}
