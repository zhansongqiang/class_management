package controller

import (
	"class-management/internal/model"
	"class-management/internal/utils"

	"github.com/gin-gonic/gin"
)

// AwardController 评比标准控制器
type AwardController struct{}

// ListRules 获取评比规则列表
func (AwardController) ListRules(c *gin.Context) {
	awardType := c.Query("award_type")
	semester := c.Query("semester")

	var rules []model.AwardRule
	db := model.DB.Model(&model.AwardRule{}).Where("is_active = ?", true)

	if awardType != "" {
		db = db.Where("award_type = ?", awardType)
	}
	if semester != "" {
		db = db.Where("semester = ?", semester)
	}

	db.Order("created_at DESC").Find(&rules)
	utils.Success(c, rules)
}

// CreateRule 创建评比规则
func (AwardController) CreateRule(c *gin.Context) {
	var req struct {
		Name        string  `json:"name" binding:"required"`
		AwardType   string  `json:"award_type" binding:"required"`
		GradeLevel  string  `json:"grade_level"`
		MinScore    float64 `json:"min_score"`
		MaxRank     int     `json:"max_rank"`
		ScoreRatio  float64 `json:"score_ratio"`
		Semester    string  `json:"semester"`
		Description string  `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	rule := model.AwardRule{
		Name:        req.Name,
		AwardType:   req.AwardType,
		GradeLevel:  req.GradeLevel,
		MinScore:    req.MinScore,
		MaxRank:     req.MaxRank,
		ScoreRatio:  req.ScoreRatio,
		Semester:    req.Semester,
		Description: req.Description,
		IsActive:    true,
	}

	if rule.ScoreRatio == 0 {
		rule.ScoreRatio = 1.0
	}

	if err := model.DB.Create(&rule).Error; err != nil {
		utils.Fail(c, 500, "创建失败")
		return
	}

	utils.SuccessWithMessage(c, "创建成功", gin.H{"id": rule.ID})
}

// UpdateRule 更新评比规则
func (AwardController) UpdateRule(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Name        string  `json:"name" binding:"required"`
		AwardType   string  `json:"award_type" binding:"required"`
		GradeLevel  string  `json:"grade_level"`
		MinScore    float64 `json:"min_score"`
		MaxRank     int     `json:"max_rank"`
		ScoreRatio  float64 `json:"score_ratio"`
		Semester    string  `json:"semester"`
		Description string  `json:"description"`
		IsActive    bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	var rule model.AwardRule
	if err := model.DB.First(&rule, id).Error; err != nil {
		utils.Fail(c, 404, "规则不存在")
		return
	}

	rule.Name = req.Name
	rule.AwardType = req.AwardType
	rule.GradeLevel = req.GradeLevel
	rule.MinScore = req.MinScore
	rule.MaxRank = req.MaxRank
	rule.ScoreRatio = req.ScoreRatio
	rule.Semester = req.Semester
	rule.Description = req.Description
	rule.IsActive = req.IsActive

	if rule.ScoreRatio == 0 {
		rule.ScoreRatio = 1.0
	}

	if err := model.DB.Save(&rule).Error; err != nil {
		utils.Fail(c, 500, "更新失败")
		return
	}

	utils.SuccessWithMessage(c, "更新成功", rule)
}

// DeleteRule 删除评比规则
func (AwardController) DeleteRule(c *gin.Context) {
	id := c.Param("id")

	var rule model.AwardRule
	if err := model.DB.First(&rule, id).Error; err != nil {
		utils.Fail(c, 404, "规则不存在")
		return
	}

	if err := model.DB.Delete(&rule).Error; err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// GetRule 获取单个评比规则
func (AwardController) GetRule(c *gin.Context) {
	id := c.Param("id")

	var rule model.AwardRule
	if err := model.DB.First(&rule, id).Error; err != nil {
		utils.Fail(c, 404, "规则不存在")
		return
	}

	utils.Success(c, rule)
}

// ListAwardTypes 获取评奖类型列表
func (AwardController) ListAwardTypes(c *gin.Context) {
	types := []map[string]string{
		{"value": "文明班", "label": "文明班"},
		{"value": "双优班", "label": "双优班"},
	}
	utils.Success(c, types)
}

// CalculateAwards 计算获奖班级
func (AwardController) CalculateAwards(c *gin.Context) {
	semester := c.Query("semester")
	periodType := c.DefaultQuery("period_type", "semester") // week, month, semester
	periodValue := c.Query("period_value")                  // 周次或月份

	if semester == "" {
		utils.Fail(c, 400, "请指定学期")
		return
	}

	// 获取该学期的所有启用的评比规则
	var rules []model.AwardRule
	model.DB.Where("semester = ? AND is_active = ?", semester, true).Find(&rules)

	if len(rules) == 0 {
		utils.Fail(c, 400, "该学期没有配置评比规则")
		return
	}

	// 获取各班级的统计数据
	type ClassStats struct {
		ClassId    uint    `json:"classId" gorm:"column:class_id"`
		ClassName  string  `json:"className" gorm:"column:class_name"`
		GradeName  string  `json:"gradeName" gorm:"column:grade_name"`
		GradeId    uint    `json:"gradeId" gorm:"column:grade_id"`
		TotalScore float64 `json:"totalScore" gorm:"column:total_score"`
		MaxScore   float64 `json:"maxScore" gorm:"column:max_score"`
		ScoreRatio float64 `json:"scoreRatio" gorm:"column:score_ratio"`
	}

	var classStats []ClassStats

	baseQuery := `
		SELECT
			c.id as class_id,
			c.name as class_name,
			g.name as grade_name,
			c.grade_id,
			SUM(sr.score) as total_score,
			SUM(sr.max_score) as max_score,
			CASE WHEN SUM(sr.max_score) > 0 THEN SUM(sr.score) / SUM(sr.max_score) * 100 ELSE 0 END as score_ratio
		FROM score_records sr
		JOIN classes c ON sr.class_id = c.id
		JOIN grades g ON c.grade_id = g.id
		WHERE sr.semester = ? AND sr.deleted_at IS NULL
	`

	args := []interface{}{semester}

	// 根据时间类型添加过滤条件
	switch periodType {
	case "week":
		if periodValue != "" {
			baseQuery += " AND sr.week_number = ?"
			args = append(args, periodValue)
		}
	case "month":
		if periodValue != "" {
			baseQuery += " AND strftime('%Y-%m', sr.score_date) = ?"
			args = append(args, periodValue)
		}
	}

	baseQuery += " GROUP BY c.id ORDER BY score_ratio DESC"

	model.DB.Raw(baseQuery, args...).Scan(&classStats)

	// 按年级分组计算排名
	gradeClasses := make(map[uint][]ClassStats)
	for _, cs := range classStats {
		gradeClasses[cs.GradeId] = append(gradeClasses[cs.GradeId], cs)
	}

	// 计算获奖班级和未获奖班级
	type AwardResult struct {
		ClassId    uint    `json:"classId"`
		ClassName  string  `json:"className"`
		GradeName  string  `json:"gradeName"`
		GradeId    uint    `json:"gradeId"`
		AwardType  string  `json:"awardType"`
		RuleName   string  `json:"ruleName"`
		ScoreRatio float64 `json:"scoreRatio"`
		Rank       int     `json:"rank"`
		IsAwarded  bool    `json:"isAwarded"`
	}

	var awardedResults []AwardResult
	var notAwardedResults []AwardResult

	// 获取所有班级
	var allClasses []struct {
		ClassId   uint
		ClassName string
		GradeName string
		GradeId   uint
	}
	model.DB.Raw(`
		SELECT c.id as class_id, c.name as class_name, g.name as grade_name, c.grade_id
		FROM classes c
		JOIN grades g ON c.grade_id = g.id
		WHERE c.deleted_at IS NULL
	`).Scan(&allClasses)

	// 为每个班级计算获奖情况
	for _, cls := range allClasses {
		// 查找该班级的统计数据
		var classStat *ClassStats
		for i := range classStats {
			if classStats[i].ClassId == cls.ClassId {
				classStat = &classStats[i]
				break
			}
		}

		if classStat == nil {
			// 该班级没有评分数据
			notAwardedResults = append(notAwardedResults, AwardResult{
				ClassId:    cls.ClassId,
				ClassName:  cls.ClassName,
				GradeName:  cls.GradeName,
				GradeId:    cls.GradeId,
				ScoreRatio: 0,
				IsAwarded:  false,
			})
			continue
		}

		// 计算年级内排名
		gradeClassList := gradeClasses[cls.GradeId]
		rank := 1
		for _, gc := range gradeClassList {
			if gc.ScoreRatio > classStat.ScoreRatio {
				rank++
			}
		}

		// 检查是否符合任何规则
		awarded := false
		var matchedRule *model.AwardRule
		for i := range rules {
			rule := &rules[i]
			// 检查年级是否适用
			if rule.GradeLevel != "" {
				var grade model.Grade
				model.DB.First(&grade, cls.GradeId)
				if grade.Name != rule.GradeLevel {
					continue
				}
			}

			// 检查是否满足条件
			if classStat.ScoreRatio >= rule.MinScore && (rule.MaxRank == 0 || rank <= rule.MaxRank) {
				awarded = true
				matchedRule = rule
				break
			}
		}

		result := AwardResult{
			ClassId:    cls.ClassId,
			ClassName:  cls.ClassName,
			GradeName:  cls.GradeName,
			GradeId:    cls.GradeId,
			ScoreRatio: classStat.ScoreRatio,
			Rank:       rank,
			IsAwarded:  awarded,
		}

		if awarded && matchedRule != nil {
			result.AwardType = matchedRule.AwardType
			result.RuleName = matchedRule.Name
			awardedResults = append(awardedResults, result)
		} else {
			notAwardedResults = append(notAwardedResults, result)
		}
	}

	// 统计各年级获奖数量
	type GradeAwardStats struct {
		GradeId             uint `json:"gradeId"`
		GradeName           string `json:"gradeName"`
		TotalClasses        int `json:"totalClasses"`
		CivilizedCount      int `json:"civilizedCount"`
		DoubleExcellentCount int `json:"doubleExcellentCount"`
	}

	gradeStatsMap := make(map[uint]*GradeAwardStats)

	for _, cls := range allClasses {
		if _, exists := gradeStatsMap[cls.GradeId]; !exists {
			gradeStatsMap[cls.GradeId] = &GradeAwardStats{
				GradeId:    cls.GradeId,
				GradeName:  cls.GradeName,
				TotalClasses: 0,
			}
		}
		gradeStatsMap[cls.GradeId].TotalClasses++
	}

	for _, awarded := range awardedResults {
		if stat, exists := gradeStatsMap[awarded.GradeId]; exists {
			if awarded.AwardType == "文明班" {
				stat.CivilizedCount++
			} else if awarded.AwardType == "双优班" {
				stat.DoubleExcellentCount++
			}
		}
	}

	var gradeStats []GradeAwardStats
	for _, stat := range gradeStatsMap {
		gradeStats = append(gradeStats, *stat)
	}

	utils.Success(c, gin.H{
		"awarded":    awardedResults,
		"notAwarded": notAwardedResults,
		"gradeStats": gradeStats,
	})
}

// GetClassAwards 获取班级获奖记录
func (AwardController) GetClassAwards(c *gin.Context) {
	semester := c.Query("semester")
	classID := c.Query("class_id")

	if semester == "" {
		utils.Fail(c, 400, "请指定学期")
		return
	}

	db := model.DB.Model(&model.ClassAward{}).Where("semester = ?", semester)
	if classID != "" {
		db = db.Where("class_id = ?", classID)
	}

	var awards []model.ClassAward
	db.Preload("Class").Order("created_at DESC").Find(&awards)

	utils.Success(c, awards)
}
