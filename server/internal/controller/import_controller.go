package controller

import (
	"class-management/internal/model"
	"class-management/internal/utils"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"golang.org/x/crypto/bcrypt"
)

// ImportController 导入控制器
type ImportController struct{}

// DownloadUserTemplate 下载用户导入模板
func (ImportController) DownloadUserTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "用户导入模板"
	f.SetSheetName("Sheet1", sheet)

	// 设置表头
	headers := []string{"用户名*", "姓名*", "角色*", "手机号", "关联年级ID", "关联班级ID"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// 设置角色说明
	notes := []string{
		"角色可选值:",
		"admin-管理员",
		"principal-校级领导",
		"leader-年级组长",
		"teacher-班主任",
		"scorer-评分员",
	}
	for i, note := range notes {
		cell, _ := excelize.CoordinatesToCellName(1, i+3)
		f.SetCellValue(sheet, cell, note)
	}

	// 设置示例数据
	examples := [][]interface{}{
		{"zhangsan", "张三", "teacher", "13800138001", "", "1"},
		{"lisi", "李四", "leader", "13800138002", "1", ""},
		{"wangwu", "王五", "scorer", "13800138003", "", ""},
	}
	for i, row := range examples {
		for j, val := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+10)
			f.SetCellValue(sheet, cell, val)
		}
	}

	// 设置响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=user_template.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")

	// 写入响应
	f.Write(c.Writer)
}

// ImportUsers 批量导入用户
func (ImportController) ImportUsers(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "请选择文件")
		return
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		utils.Fail(c, 500, "打开文件失败")
		return
	}
	defer src.Close()

	// 解析Excel
	f, err := excelize.OpenReader(src)
	if err != nil {
		utils.Fail(c, 400, "解析Excel失败")
		return
	}
	defer f.Close()

	// 获取第一个工作表
	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		utils.Fail(c, 400, "读取数据失败")
		return
	}

	if len(rows) < 2 {
		utils.Fail(c, 400, "文件中没有数据")
		return
	}

	var successCount int
	var failCount int
	var errors []string

	// 跳过表头，从第二行开始
	for i, row := range rows[1:] {
		rowNum := i + 2

		// 跳过空行或注释行
		if len(row) == 0 || row[0] == "" || row[0] == "角色可选值" {
			continue
		}

		// 验证必填字段
		if len(row) < 3 || row[0] == "" || row[1] == "" || row[2] == "" {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 缺少必填字段", rowNum))
			continue
		}

		username := row[0]
		name := row[1]
		role := model.Role(row[2])

		// 验证角色
		validRoles := map[model.Role]bool{
			model.RoleAdmin:     true,
			model.RolePrincipal: true,
			model.RoleLeader:    true,
			model.RoleTeacher:   true,
			model.RoleScorer:    true,
		}
		if !validRoles[role] {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 无效的角色 '%s'", rowNum, role))
			continue
		}

		// 检查用户名是否已存在
		var existCount int64
		model.DB.Model(&model.User{}).Where("username = ?", username).Count(&existCount)
		if existCount > 0 {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 用户名 '%s' 已存在", rowNum, username))
			continue
		}

		phone := ""
		if len(row) > 3 && row[3] != "" {
			phone = row[3]
		}

		var gradeID *uint
		if len(row) > 4 && row[4] != "" {
			id, err := strconv.ParseUint(row[4], 10, 32)
			if err == nil {
				uid := uint(id)
				gradeID = &uid
			}
		}

		var classID *uint
		if len(row) > 5 && row[5] != "" {
			id, err := strconv.ParseUint(row[5], 10, 32)
			if err == nil {
				uid := uint(id)
				classID = &uid
			}
		}

		// 默认密码
		defaultPassword := "123456"
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)

		user := model.User{
			Username:      username,
			Password:      string(hashedPassword),
			Name:          name,
			Role:          role,
			Phone:         phone,
			IsActive:      true,
			MustChangePwd: true,
			GradeID:       gradeID,
			ClassID:       classID,
		}

		if err := model.DB.Create(&user).Error; err != nil {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 创建失败 - %s", rowNum, err.Error()))
			continue
		}

		successCount++
	}

	utils.Success(c, gin.H{
		"success_count": successCount,
		"fail_count":    failCount,
		"errors":        errors,
	})
}

// DownloadClassTemplate 下载班级导入模板
func (ImportController) DownloadClassTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "班级导入模板"
	f.SetSheetName("Sheet1", sheet)

	// 设置表头
	headers := []string{"班级名称*", "年级ID*", "班主任ID", "学生人数"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// 获取现有年级列表
	var grades []model.Grade
	model.DB.Order("level").Find(&grades)

	// 添加年级说明
	f.SetCellValue(sheet, "F1", "年级ID对照:")
	for i, grade := range grades {
		cell, _ := excelize.CoordinatesToCellName(6, i+2)
		f.SetCellValue(sheet, cell, fmt.Sprintf("%d - %s", grade.ID, grade.Name))
	}

	// 设置示例数据
	examples := [][]interface{}{
		{"一年级1班", "1", "", "45"},
		{"一年级2班", "1", "", "43"},
		{"二年级1班", "2", "", "42"},
	}
	for i, row := range examples {
		for j, val := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+3)
			f.SetCellValue(sheet, cell, val)
		}
	}

	// 设置响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=class_template.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")

	// 写入响应
	f.Write(c.Writer)
}

// ImportClasses 批量导入班级
func (ImportController) ImportClasses(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "请选择文件")
		return
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		utils.Fail(c, 500, "打开文件失败")
		return
	}
	defer src.Close()

	// 解析Excel
	f, err := excelize.OpenReader(src)
	if err != nil {
		utils.Fail(c, 400, "解析Excel失败")
		return
	}
	defer f.Close()

	// 获取第一个工作表
	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		utils.Fail(c, 400, "读取数据失败")
		return
	}

	if len(rows) < 2 {
		utils.Fail(c, 400, "文件中没有数据")
		return
	}

	var successCount int
	var failCount int
	var errors []string

	// 跳过表头，从第二行开始
	for i, row := range rows[1:] {
		rowNum := i + 2

		// 跳过空行或注释行
		if len(row) == 0 || row[0] == "" || row[0] == "年级ID对照" {
			continue
		}

		// 验证必填字段
		if len(row) < 2 || row[0] == "" || row[1] == "" {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 缺少必填字段", rowNum))
			continue
		}

		name := row[0]

		// 解析年级ID
		gradeID, err := strconv.ParseUint(row[1], 10, 32)
		if err != nil {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 年级ID格式错误", rowNum))
			continue
		}

		// 验证年级是否存在
		var grade model.Grade
		if err := model.DB.First(&grade, gradeID).Error; err != nil {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 年级ID %d 不存在", rowNum, gradeID))
			continue
		}

		// 检查班级名称是否已存在
		var existCount int64
		model.DB.Model(&model.Class{}).Where("name = ?", name).Count(&existCount)
		if existCount > 0 {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 班级 '%s' 已存在", rowNum, name))
			continue
		}

		var teacherID *uint
		if len(row) > 2 && row[2] != "" {
			id, err := strconv.ParseUint(row[2], 10, 32)
			if err == nil {
				uid := uint(id)
				teacherID = &uid
			}
		}

		studentCount := 0
		if len(row) > 3 && row[3] != "" {
			count, err := strconv.Atoi(row[3])
			if err == nil {
				studentCount = count
			}
		}

		class := model.Class{
			Name:         name,
			GradeID:      uint(gradeID),
			TeacherID:    teacherID,
			StudentCount: studentCount,
		}

		if err := model.DB.Create(&class).Error; err != nil {
			failCount++
			errors = append(errors, fmt.Sprintf("第%d行: 创建失败 - %s", rowNum, err.Error()))
			continue
		}

		successCount++
	}

	utils.Success(c, gin.H{
		"success_count": successCount,
		"fail_count":    failCount,
		"errors":        errors,
	})
}

// GetUserTemplate 获取用户导入模板（返回JSON格式）
func (ImportController) GetUserTemplate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"headers": []string{"用户名*", "姓名*", "角色*", "手机号", "关联年级ID", "关联班级ID"},
			"roles": []map[string]string{
				{"value": "admin", "label": "管理员"},
				{"value": "principal", "label": "校级领导"},
				{"value": "leader", "label": "年级组长"},
				{"value": "teacher", "label": "班主任"},
				{"value": "scorer", "label": "评分员"},
			},
		},
	})
}

// GetClassTemplate 获取班级导入模板（返回JSON格式）
func (ImportController) GetClassTemplate(c *gin.Context) {
	// 获取现有年级列表
	var grades []model.Grade
	model.DB.Order("level").Find(&grades)

	gradeOptions := make([]map[string]interface{}, len(grades))
	for i, grade := range grades {
		gradeOptions[i] = map[string]interface{}{
			"id":   grade.ID,
			"name": grade.Name,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"headers": []string{"班级名称*", "年级ID*", "班主任ID", "学生人数"},
			"grades":  gradeOptions,
		},
	})
}

// GetCurrentSemester 获取当前学期
func getCurrentSemester() string {
	now := time.Now()
	year := now.Year()
	month := now.Month()

	if month >= 9 && month <= 12 {
		return fmt.Sprintf("%d-%d-1", year, year+1)
	} else if month >= 1 && month <= 2 {
		return fmt.Sprintf("%d-%d-1", year-1, year)
	} else {
		return fmt.Sprintf("%d-%d-2", year-1, year)
	}
}
