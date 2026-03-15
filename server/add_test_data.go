package main

import (
	"class-management/internal/config"
	"class-management/internal/model"
	"fmt"
	"math/rand"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化数据库
	model.InitDB()

	// 添加测试数据
	addClassesAndScores()
}

func addClassesAndScores() {
	// 获取所有年级
	var grades []model.Grade
	model.DB.Find(&grades)

	// 获取或创建评分员用户
	var scorer model.User
	result := model.DB.Where("username = ?", "scorer1").First(&scorer)
	if result.Error == gorm.ErrRecordNotFound {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("Scorer@123"), bcrypt.DefaultCost)
		scorer = model.User{
			Username: "scorer1",
			Password: string(hashedPassword),
			Name:     "测试评分员",
			Role:     "scorer",
			IsActive: true,
		}
		model.DB.Create(&scorer)
	}

	// 获取评分类别（新设计）
	var categories []model.ScoreCategory
	model.DB.Where("is_active = ?", true).Find(&categories)

	// 当前学期
	semester := "2025-2026-2"

	rand.Seed(time.Now().UnixNano())

	classIndex := 0
	for _, grade := range grades {
		// 检查该年级是否已有班级
		var classCount int64
		model.DB.Model(&model.Class{}).Where("grade_id = ?", grade.ID).Count(&classCount)

		if classCount >= 4 {
			fmt.Printf("年级 %s 已有 %d 个班级，跳过\n", grade.Name, classCount)
			continue
		}

		// 添加班级（每个年级4个班，减少数据量）
		for i := 1; i <= 4; i++ {
			className := fmt.Sprintf("%s%d班", grade.Name, i)

			// 检查班级是否已存在
			var existingClass model.Class
			result := model.DB.Where("grade_id = ? AND name = ?", grade.ID, className).First(&existingClass)
			if result.Error == nil {
				continue // 班级已存在
			}

			class := model.Class{
				Name:         className,
				GradeID:      grade.ID,
				StudentCount: 30 + rand.Intn(20),
			}
			model.DB.Create(&class)
			classIndex++

			// 为每个班级添加第1-20周的评分数据
			for week := 1; week <= 20; week++ {
				// 每周为每个类别添加一条评分
				for _, category := range categories {
					// 跳过加分项目
					if category.Code == "bonus" {
						continue
					}

					var score float64
					maxScore := category.MaxScore

					// 根据类别生成随机分数
					if category.Code == "attendance" {
						// 考勤：满分20分，随机迟到0-5人，每人扣0.2分
						lateCount := rand.Intn(6)
						score = float64(20 - lateCount*2) / 10.0
						if score < 0 {
							score = 0
						}
					} else {
						// 其他类别：随机分数 (70%-100%)
						score = maxScore * (0.7 + rand.Float64()*0.3)
					}

					// 计算评分日期
					scoreDate := time.Date(2026, 2, 17, 0, 0, 0, 0, time.Local)
					scoreDate = scoreDate.AddDate(0, 0, (week-1)*7+rand.Intn(5))

					record := model.ScoreRecord{
						ClassID:    class.ID,
						CategoryID: category.ID,
						ScorerID:   scorer.ID,
						Score:      score,
						MaxScore:   maxScore,
						Reason:     fmt.Sprintf("%s第%d周%s评分", grade.Name, week, category.Name),
						ScoreDate:  scoreDate,
						WeekNumber: week,
						Month:      int(scoreDate.Month()),
						Year:       scoreDate.Year(),
						Semester:   semester,
					}
					model.DB.Create(&record)
				}
			}

			fmt.Printf("创建班级: %s，并添加20周评分数据\n", className)
		}
	}

	// 统计数据
	var totalClasses, totalRecords int64
	model.DB.Model(&model.Class{}).Count(&totalClasses)
	model.DB.Model(&model.ScoreRecord{}).Count(&totalRecords)

	fmt.Printf("\n=== 数据统计 ===\n")
	fmt.Printf("总班级数: %d\n", totalClasses)
	fmt.Printf("总评分记录数: %d\n", totalRecords)
}
