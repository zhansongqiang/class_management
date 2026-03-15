package controller

import (
	"class-management/internal/model"
	"class-management/internal/utils"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type SemesterController struct{}

// ListSemesters 获取学期列表
func (SemesterController) ListSemesters(c *gin.Context) {
	var semesters []model.Semester
	model.DB.Order("start_date DESC").Find(&semesters)
	utils.Success(c, semesters)
}

// CreateSemester 创建学期
func (SemesterController) CreateSemester(c *gin.Context) {
	var req struct {
		Name      string `json:"name" binding:"required"`
		Code      string `json:"code" binding:"required"`
		StartDate string `json:"start_date" binding:"required"` // 格式: 2026-03-01
		EndDate   string `json:"end_date"`
		IsActive  bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	// 解析日期
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		utils.Fail(c, 400, "开始日期格式错误")
		return
	}

	var endDate time.Time
	if req.EndDate != "" {
		endDate, err = time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			utils.Fail(c, 400, "结束日期格式错误")
			return
		}
	}

	// 如果设为当前学期，先取消其他学期的当前状态
	if req.IsActive {
		model.DB.Model(&model.Semester{}).Where("is_active = ?", true).Update("is_active", false)
	}

	semester := model.Semester{
		Name:      req.Name,
		Code:      req.Code,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  req.IsActive,
	}

	if err := model.DB.Create(&semester).Error; err != nil {
		utils.Fail(c, 500, "创建失败: "+err.Error())
		return
	}

	utils.SuccessWithMessage(c, "创建成功", semester)
}

// UpdateSemester 更新学期
func (SemesterController) UpdateSemester(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Name      string `json:"name" binding:"required"`
		Code      string `json:"code" binding:"required"`
		StartDate string `json:"start_date" binding:"required"`
		EndDate   string `json:"end_date"`
		IsActive  bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	var semester model.Semester
	if err := model.DB.First(&semester, id).Error; err != nil {
		utils.Fail(c, 404, "学期不存在")
		return
	}

	// 解析日期
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		utils.Fail(c, 400, "开始日期格式错误")
		return
	}

	var endDate time.Time
	if req.EndDate != "" {
		endDate, err = time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			utils.Fail(c, 400, "结束日期格式错误")
			return
		}
	}

	// 如果设为当前学期，先取消其他学期的当前状态
	if req.IsActive && !semester.IsActive {
		model.DB.Model(&model.Semester{}).Where("is_active = ? AND id != ?", true, semester.ID).Update("is_active", false)
	}

	semester.Name = req.Name
	semester.Code = req.Code
	semester.StartDate = startDate
	semester.EndDate = endDate
	semester.IsActive = req.IsActive

	if err := model.DB.Save(&semester).Error; err != nil {
		utils.Fail(c, 500, "更新失败")
		return
	}

	utils.SuccessWithMessage(c, "更新成功", semester)
}

// DeleteSemester 删除学期
func (SemesterController) DeleteSemester(c *gin.Context) {
	id := c.Param("id")

	var semester model.Semester
	if err := model.DB.First(&semester, id).Error; err != nil {
		utils.Fail(c, 404, "学期不存在")
		return
	}

	// 检查是否有评分记录使用该学期
	var count int64
	model.DB.Model(&model.ScoreRecord{}).Where("semester = ?", semester.Code).Count(&count)
	if count > 0 {
		utils.Fail(c, 400, "该学期已有评分记录，无法删除")
		return
	}

	if err := model.DB.Delete(&semester).Error; err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// GetSemesterByDate 根据日期获取学期和周次
func GetSemesterByDate(date time.Time) (semesterCode string, weekNumber int, month int, year int) {
	var semester model.Semester

	// 查找包含该日期的学期
	err := model.DB.Where("start_date <= ? AND (end_date >= ? OR end_date IS NULL)", date, date).
		First(&semester).Error

	if err != nil {
		// 如果没有找到，尝试找最近的学期
		err = model.DB.Where("start_date <= ?", date).Order("start_date DESC").First(&semester).Error
		if err != nil {
			// 仍然找不到，使用默认计算
			return getSemesterAndWeekDefault(date)
		}
	}

	// 计算周次
	days := int(date.Sub(semester.StartDate).Hours() / 24)
	weekNumber = days/7 + 1
	if weekNumber < 1 {
		weekNumber = 1
	}

	return semester.Code, weekNumber, int(date.Month()), date.Year()
}

// 默认的学期计算（备用）
func getSemesterAndWeekDefault(date time.Time) (string, int, int, int) {
	year := date.Year()
	month := date.Month()

	var semester string
	var startDate time.Time

	if month >= 9 && month <= 12 {
		semester = intToStr(year) + "-" + intToStr(year+1) + "-1"
		startDate = time.Date(year, 9, 1, 0, 0, 0, 0, time.Local)
	} else if month >= 1 && month <= 2 {
		semester = intToStr(year-1) + "-" + intToStr(year) + "-1"
		startDate = time.Date(year-1, 9, 1, 0, 0, 0, 0, time.Local)
	} else {
		semester = intToStr(year-1) + "-" + intToStr(year) + "-2"
		startDate = time.Date(year, 2, 15, 0, 0, 0, 0, time.Local)
	}

	days := int(date.Sub(startDate).Hours() / 24)
	weekNumber := days/7 + 1
	if weekNumber < 1 {
		weekNumber = 1
	}

	return semester, weekNumber, int(month), year
}

func intToStr(i int) string {
	return strconv.Itoa(i)
}
