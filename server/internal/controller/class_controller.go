package controller

import (
	"class-management/internal/model"
	"class-management/internal/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ClassController struct{}

// ListGrades 获取年级列表
func (ClassController) ListGrades(c *gin.Context) {
	var grades []model.Grade
	model.DB.Preload("Classes").Preload("Leader").Order("level").Find(&grades)
	utils.Success(c, grades)
}

// ListClasses 获取班级列表
func (ClassController) ListClasses(c *gin.Context) {
	gradeID := c.Query("grade_id")

	var classes []model.Class
	db := model.DB.Preload("Grade").Preload("Teacher")

	if gradeID != "" {
		db = db.Where("grade_id = ?", gradeID)
	}

	db.Order("grade_id, id").Find(&classes)
	utils.Success(c, classes)
}

// CreateClass 创建班级
func (ClassController) CreateClass(c *gin.Context) {
	var req struct {
		Name         string `json:"name" binding:"required"`
		GradeID      uint   `json:"grade_id" binding:"required"`
		TeacherID    *uint  `json:"teacher_id"`
		StudentCount int    `json:"student_count"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	class := model.Class{
		Name:         req.Name,
		GradeID:      req.GradeID,
		TeacherID:    req.TeacherID,
		StudentCount: req.StudentCount,
	}

	if err := model.DB.Create(&class).Error; err != nil {
		utils.Fail(c, 500, "创建失败")
		return
	}

	utils.SuccessWithMessage(c, "创建成功", gin.H{"id": class.ID})
}

// UpdateClass 更新班级
func (ClassController) UpdateClass(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var class model.Class
	if err := model.DB.First(&class, id).Error; err != nil {
		utils.Fail(c, 404, "班级不存在")
		return
	}

	var req struct {
		Name         string `json:"name"`
		TeacherID    *uint  `json:"teacher_id"`
		StudentCount *int   `json:"student_count"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if req.Name != "" {
		class.Name = req.Name
	}
	class.TeacherID = req.TeacherID
	if req.StudentCount != nil {
		class.StudentCount = *req.StudentCount
	}

	if err := model.DB.Save(&class).Error; err != nil {
		utils.Fail(c, 500, "更新失败")
		return
	}

	utils.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteClass 删除班级
func (ClassController) DeleteClass(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := model.DB.Delete(&model.Class{}, id).Error; err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}
