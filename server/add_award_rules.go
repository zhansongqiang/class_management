package main

import (
	"class-management/internal/config"
	"class-management/internal/model"
	"fmt"
)

func main() {
	config.LoadConfig()
	model.InitDB()
	
	// 添加评比规则
	rules := []model.AwardRule{
		{
			Name:      "2025-2026学年第二学期文明班评选",
			AwardType: "文明班",
			MinScore:  90,
			MaxRank:   3,
			ScoreRatio: 1.0,
			Semester:  "2025-2026-2",
			IsActive:  true,
		},
		{
			Name:      "2025-2026学年第二学期双优班评选",
			AwardType: "双优班",
			MinScore:  95,
			MaxRank:   1,
			ScoreRatio: 1.0,
			Semester:  "2025-2026-2",
			IsActive:  true,
		},
	}
	
	for _, rule := range rules {
		var existing model.AwardRule
		result := model.DB.Where("name = ?", rule.Name).First(&existing)
		if result.Error == nil {
			fmt.Printf("规则已存在: %s\n", rule.Name)
			continue
		}
		
		if err := model.DB.Create(&rule).Error; err != nil {
			fmt.Printf("创建规则失败: %v\n", err)
		} else {
			fmt.Printf("创建规则成功: %s\n", rule.Name)
		}
	}
}
