package controller

import (
	"class-management/internal/model"
	"class-management/internal/utils"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type StatsController struct{}

// GetAvailableSemesters 获取有数据的学期和周次列表
func (StatsController) GetAvailableSemesters(c *gin.Context) {
	type SemesterWeek struct {
		Semester   string `json:"semester" gorm:"column:semester"`
		WeekNumber int    `json:"week_number" gorm:"column:week_number"`
		Count      int64  `json:"count" gorm:"column:count"`
	}

	var results []SemesterWeek
	model.DB.Model(&model.ScoreRecord{}).
		Select("semester, week_number, count(*) as count").
		Where("deleted_at IS NULL").
		Group("semester, week_number").
		Order("semester DESC, week_number").
		Scan(&results)

	utils.Success(c, results)
}

// WeeklyStats 周统计
func (StatsController) WeeklyStats(c *gin.Context) {
	semester := c.Query("semester")
	weekNumber := c.Query("week_number")
	gradeID := c.Query("grade_id")

	if semester == "" || weekNumber == "" {
		utils.Fail(c, 400, "请指定学期和周次")
		return
	}

	type ClassScore struct {
		ClassId    uint    `json:"classId" gorm:"column:class_id"`
		ClassName  string  `json:"className" gorm:"column:class_name"`
		GradeName  string  `json:"gradeName" gorm:"column:grade_name"`
		TotalScore float64 `json:"totalScore" gorm:"column:total_score"`
		MaxScore   float64 `json:"maxScore" gorm:"column:max_score"`
		Rank       int     `json:"rank" gorm:"-"`
	}

	var results []ClassScore

	query := `
		SELECT
			c.id as class_id,
			c.name as class_name,
			g.name as grade_name,
			SUM(sr.score) as total_score,
			SUM(sr.max_score) as max_score
		FROM score_records sr
		JOIN classes c ON sr.class_id = c.id
		JOIN grades g ON c.grade_id = g.id
		WHERE sr.semester = ? AND sr.week_number = ? AND sr.deleted_at IS NULL
	`
	args := []interface{}{semester, weekNumber}

	if gradeID != "" {
		query += " AND c.grade_id = ?"
		args = append(args, gradeID)
	}

	query += " GROUP BY c.id ORDER BY total_score DESC"

	model.DB.Raw(query, args...).Scan(&results)

	// 添加排名
	for i := range results {
		results[i].Rank = i + 1
	}

	utils.Success(c, results)
}

// MonthlyStats 月统计
func (StatsController) MonthlyStats(c *gin.Context) {
	semester := c.Query("semester")
	month := c.Query("month") // 格式: 2024-03
	gradeID := c.Query("grade_id")

	if semester == "" || month == "" {
		utils.Fail(c, 400, "请指定学期和月份")
		return
	}

	type ClassScore struct {
		ClassId    uint    `json:"classId" gorm:"column:class_id"`
		ClassName  string  `json:"className" gorm:"column:class_name"`
		GradeName  string  `json:"gradeName" gorm:"column:grade_name"`
		TotalScore float64 `json:"totalScore" gorm:"column:total_score"`
		AvgScore   float64 `json:"avgScore" gorm:"column:avg_score"`
		Rank       int     `json:"rank" gorm:"-"`
	}

	var results []ClassScore

	query := `
		SELECT
			c.id as class_id,
			c.name as class_name,
			g.name as grade_name,
			SUM(sr.score) as total_score,
			AVG(sr.score / sr.max_score * 100) as avg_score
		FROM score_records sr
		JOIN classes c ON sr.class_id = c.id
		JOIN grades g ON c.grade_id = g.id
		WHERE sr.semester = ? AND strftime('%Y-%m', sr.score_date) = ? AND sr.deleted_at IS NULL
	`
	args := []interface{}{semester, month}

	if gradeID != "" {
		query += " AND c.grade_id = ?"
		args = append(args, gradeID)
	}

	query += " GROUP BY c.id ORDER BY avg_score DESC"

	model.DB.Raw(query, args...).Scan(&results)

	for i := range results {
		results[i].Rank = i + 1
	}

	utils.Success(c, results)
}

// SemesterStats 学期统计
func (StatsController) SemesterStats(c *gin.Context) {
	semester := c.Query("semester")
	gradeID := c.Query("grade_id")

	if semester == "" {
		utils.Fail(c, 400, "请指定学期")
		return
	}

	type ClassScore struct {
		ClassId    uint    `json:"classId" gorm:"column:class_id"`
		ClassName  string  `json:"className" gorm:"column:class_name"`
		GradeName  string  `json:"gradeName" gorm:"column:grade_name"`
		TotalScore float64 `json:"totalScore" gorm:"column:total_score"`
		AvgScore   float64 `json:"avgScore" gorm:"column:avg_score"`
		WeekCount  int     `json:"weekCount" gorm:"column:week_count"`
		AwardCount int     `json:"awardCount" gorm:"column:award_count"`
		Rank       int     `json:"rank" gorm:"-"`
	}

	var results []ClassScore

	query := `
		SELECT
			c.id as class_id,
			c.name as class_name,
			g.name as grade_name,
			SUM(sr.score) as total_score,
			AVG(sr.score / sr.max_score * 100) as avg_score,
			COUNT(DISTINCT sr.week_number) as week_count,
			(SELECT COUNT(*) FROM class_awards ca WHERE ca.class_id = c.id AND ca.semester = ?) as award_count
		FROM score_records sr
		JOIN classes c ON sr.class_id = c.id
		JOIN grades g ON c.grade_id = g.id
		WHERE sr.semester = ? AND sr.deleted_at IS NULL
	`
	args := []interface{}{semester, semester}

	if gradeID != "" {
		query += " AND c.grade_id = ?"
		args = append(args, gradeID)
	}

	query += " GROUP BY c.id ORDER BY avg_score DESC"

	model.DB.Raw(query, args...).Scan(&results)

	for i := range results {
		results[i].Rank = i + 1
	}

	utils.Success(c, results)
}

// GradeReport 年级报表
func (StatsController) GradeReport(c *gin.Context) {
	semester := c.Query("semester")
	gradeID := c.Query("grade_id")

	if semester == "" || gradeID == "" {
		utils.Fail(c, 400, "请指定学期和年级")
		return
	}

	// 获取该年级所有班级的详细统计
	type CategoryScore struct {
		CategoryName string  `json:"categoryName" gorm:"column:category_name"`
		TotalScore   float64 `json:"totalScore" gorm:"column:total_score"`
		MaxScore     float64 `json:"maxScore" gorm:"column:max_score"`
		Percentage   float64 `json:"percentage" gorm:"column:percentage"`
	}

	type ClassDetail struct {
		ClassId        uint            `json:"classId" gorm:"column:class_id"`
		ClassName      string          `json:"className" gorm:"column:class_name"`
		CategoryScores []CategoryScore `json:"categoryScores"`
		TotalScore     float64         `json:"totalScore"`
		Rank           int             `json:"rank"`
	}

	gradeIDInt, _ := strconv.Atoi(gradeID)

	var classes []model.Class
	model.DB.Where("grade_id = ?", gradeIDInt).Find(&classes)

	var results []ClassDetail

	for _, class := range classes {
		var categoryScores []CategoryScore

		// 获取每个类别的得分
		model.DB.Raw(`
			SELECT
				sc.name as category_name,
				SUM(sr.score) as total_score,
				SUM(sr.max_score) as max_score,
				CASE WHEN SUM(sr.max_score) > 0
					THEN SUM(sr.score) / SUM(sr.max_score) * 100
					ELSE 0
				END as percentage
			FROM score_records sr
			JOIN score_categories sc ON sr.category_id = sc.id
			WHERE sr.class_id = ? AND sr.semester = ? AND sr.deleted_at IS NULL
			GROUP BY sc.id, sc.name
		`, class.ID, semester).Scan(&categoryScores)

		var totalScore float64
		for _, cs := range categoryScores {
			totalScore += cs.TotalScore
		}

		results = append(results, ClassDetail{
			ClassId:        class.ID,
			ClassName:      class.Name,
			CategoryScores: categoryScores,
			TotalScore:     totalScore,
		})
	}

	utils.Success(c, results)
}

// DashboardStats 首页统计数据
func (StatsController) DashboardStats(c *gin.Context) {
	semester := c.Query("semester")
	if semester == "" {
		// 获取当前学期
		semester, _, _, _ = GetSemesterByDate(getCurrentTime())
	}

	type Dashboard struct {
		TotalClasses    int64 `json:"totalClasses"`
		TotalStudents   int64 `json:"totalStudents"`
		TotalTeachers   int64 `json:"totalTeachers"`
		TodayRecords    int64 `json:"todayRecords"`
		WeekRecords     int64 `json:"weekRecords"`
		SemesterRecords int64 `json:"semesterRecords"`
	}

	var stats Dashboard

	// 班级总数
	model.DB.Model(&model.Class{}).Count(&stats.TotalClasses)

	// 学生总数
	model.DB.Model(&model.Student{}).Count(&stats.TotalStudents)

	// 教师总数
	model.DB.Model(&model.User{}).Where("role IN ?", []string{"teacher", "leader", "principal"}).Count(&stats.TotalTeachers)

	// 今日评分数
	today := getCurrentTime().Format("2006-01-02")
	model.DB.Model(&model.ScoreRecord{}).Where("date(score_date) = ?", today).Count(&stats.TodayRecords)

	// 本周评分数
	_, weekNum, _, _ := GetSemesterByDate(getCurrentTime())
	model.DB.Model(&model.ScoreRecord{}).Where("semester = ? AND week_number = ?", semester, weekNum).Count(&stats.WeekRecords)

	// 本学期评分数
	model.DB.Model(&model.ScoreRecord{}).Where("semester = ?", semester).Count(&stats.SemesterRecords)

	utils.Success(c, stats)
}

func getCurrentTime() time.Time {
	return time.Now()
}
