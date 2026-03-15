package controller

import (
	"class-management/internal/middleware"
	"class-management/internal/model"
	"class-management/internal/utils"
	"encoding/base64"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type ScoreController struct{}

// ListCategories 获取评分类别列表
func (ScoreController) ListCategories(c *gin.Context) {
	isFixed := c.Query("is_fixed")
	showAll := c.Query("all") // 管理页面传入 all=true 获取所有类别

	var categories []model.ScoreCategory

	if showAll == "true" {
		// 管理页面：获取所有类别和所有细项
		model.DB.Preload("Items").Order("sort_order").Find(&categories)
	} else {
		// 普通页面：只获取启用的类别和启用的细项
		model.DB.Preload("Items", "is_active = ?", true).Where("is_active = ?", true).Order("sort_order").Find(&categories)
	}

	if isFixed != "" {
		// 前端过滤，这里不再处理
	}

	utils.Success(c, categories)
}

// CreateCategory 创建评分类别
func (ScoreController) CreateCategory(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Code        string `json:"code" binding:"required"`
		IsFixed     bool   `json:"is_fixed"`
		Description string `json:"description"`
		MaxScore    float64 `json:"max_score"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	category := model.ScoreCategory{
		Name:        req.Name,
		Code:        req.Code,
		IsFixed:     req.IsFixed,
		Description: req.Description,
		MaxScore:    req.MaxScore,
		IsActive:    true,
	}

	if err := model.DB.Create(&category).Error; err != nil {
		utils.Fail(c, 500, "创建失败")
		return
	}

	utils.SuccessWithMessage(c, "创建成功", gin.H{"id": category.ID})
}

// CreateScoreItem 创建评分细项
func (ScoreController) CreateScoreItem(c *gin.Context) {
	var req struct {
		CategoryID uint    `json:"category_id" binding:"required"`
		Name       string  `json:"name" binding:"required"`
		MaxScore   float64 `json:"max_score" binding:"required"`
		SortOrder  int     `json:"sort_order"`
		IsActive   bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	item := model.ScoreItem{
		CategoryID: req.CategoryID,
		Name:       req.Name,
		MaxScore:   req.MaxScore,
		SortOrder:  req.SortOrder,
		IsActive:   req.IsActive, // 前端控制，默认为 true
	}

	if err := model.DB.Create(&item).Error; err != nil {
		utils.Fail(c, 500, "创建失败")
		return
	}

	utils.SuccessWithMessage(c, "创建成功", gin.H{"id": item.ID})
}

// CreateScoreRecord 创建评分记录
func (ScoreController) CreateScoreRecord(c *gin.Context) {
	var req struct {
		ClassID    uint    `json:"class_id" binding:"required"`
		CategoryID uint    `json:"category_id" binding:"required"`
		ItemID     *uint   `json:"item_id"`
		Score      float64 `json:"score"`
		MaxScore   float64 `json:"max_score"`
		Reason     string  `json:"reason"`
		PhotoURL   string  `json:"photo_url"`
		ScoreDate  string  `json:"score_date"` // 格式: 2024-03-14
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	// 解析日期
	var scoreDate time.Time
	var err error
	if req.ScoreDate != "" {
		scoreDate, err = time.Parse("2006-01-02", req.ScoreDate)
		if err != nil {
			utils.Fail(c, 400, "日期格式错误")
			return
		}
	} else {
		scoreDate = time.Now()
	}

	// 获取学期和周次（使用学期配置）
	semester, weekNumber, month, year := GetSemesterByDate(scoreDate)

	record := model.ScoreRecord{
		ClassID:    req.ClassID,
		CategoryID: req.CategoryID,
		ItemID:     req.ItemID,
		ScorerID:   middleware.GetCurrentUserID(c),
		Score:      req.Score,
		MaxScore:   req.MaxScore,
		Reason:     req.Reason,
		PhotoURL:   req.PhotoURL,
		ScoreDate:  scoreDate,
		WeekNumber: weekNumber,
		Semester:   semester,
		Month:      month,
		Year:       year,
	}

	if err := model.DB.Create(&record).Error; err != nil {
		utils.Fail(c, 500, "保存失败")
		return
	}

	utils.SuccessWithMessage(c, "评分成功", gin.H{"id": record.ID})
}

// UploadScorePhoto 上传评分照片
func (ScoreController) UploadScorePhoto(c *gin.Context) {
	file, err := c.FormFile("photo")
	if err != nil {
		utils.Fail(c, 400, "请选择图片")
		return
	}

	// 检查文件类型
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true}
	if !allowedExts[ext] {
		utils.Fail(c, 400, "只支持 jpg, png, gif 格式")
		return
	}

	// 生成文件名
	filename := utils.GenerateUUID() + ext
	uploadPath := "./uploads/score_photos/"

	// 保存文件
	if err := c.SaveUploadedFile(file, uploadPath+filename); err != nil {
		utils.Fail(c, 500, "保存失败")
		return
	}

	utils.Success(c, gin.H{
		"url": "/uploads/score_photos/" + filename,
	})
}

// ListScoreRecords 获取评分记录列表
func (ScoreController) ListScoreRecords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	classID := c.Query("class_id")
	categoryID := c.Query("category_id")
	weekNumber := c.Query("week_number")
	semester := c.Query("semester")

	var records []model.ScoreRecord
	var total int64

	db := model.DB.Model(&model.ScoreRecord{}).
		Preload("Class").Preload("Category").Preload("Item").Preload("Scorer")

	if classID != "" {
		db = db.Where("class_id = ?", classID)
	}
	if categoryID != "" {
		db = db.Where("category_id = ?", categoryID)
	}
	if weekNumber != "" {
		db = db.Where("week_number = ?", weekNumber)
	}
	if semester != "" {
		db = db.Where("semester = ?", semester)
	}

	db.Count(&total)
	db.Order("score_date DESC, created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&records)

	utils.SuccessPage(c, records, total, page, pageSize)
}

// UpdateCategory 更新评分类别
func (ScoreController) UpdateCategory(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		MaxScore    float64 `json:"max_score"`
		SortOrder   int     `json:"sort_order"`
		IsActive    bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	var category model.ScoreCategory
	if err := model.DB.First(&category, id).Error; err != nil {
		utils.Fail(c, 404, "类别不存在")
		return
	}

	// 固定项目不允许修改名称
	if category.IsFixed && category.Name != req.Name {
		utils.Fail(c, 400, "固定项目不允许修改名称")
		return
	}

	category.Name = req.Name
	category.Description = req.Description
	category.MaxScore = req.MaxScore
	category.SortOrder = req.SortOrder
	category.IsActive = req.IsActive

	if err := model.DB.Save(&category).Error; err != nil {
		utils.Fail(c, 500, "更新失败")
		return
	}

	utils.SuccessWithMessage(c, "更新成功", category)
}

// DeleteCategory 删除评分类别
func (ScoreController) DeleteCategory(c *gin.Context) {
	id := c.Param("id")

	var category model.ScoreCategory
	if err := model.DB.First(&category, id).Error; err != nil {
		utils.Fail(c, 404, "类别不存在")
		return
	}

	// 固定项目不允许删除
	if category.IsFixed {
		utils.Fail(c, 400, "固定项目不允许删除")
		return
	}

	// 删除关联的评分细项
	model.DB.Where("category_id = ?", id).Delete(&model.ScoreItem{})

	// 软删除类别
	if err := model.DB.Delete(&category).Error; err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// UpdateScoreItem 更新评分细项
func (ScoreController) UpdateScoreItem(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Name      string  `json:"name" binding:"required"`
		MaxScore  float64 `json:"max_score" binding:"required"`
		SortOrder int     `json:"sort_order"`
		IsActive  bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	var item model.ScoreItem
	if err := model.DB.First(&item, id).Error; err != nil {
		utils.Fail(c, 404, "评分细项不存在")
		return
	}

	item.Name = req.Name
	item.MaxScore = req.MaxScore
	item.SortOrder = req.SortOrder
	item.IsActive = req.IsActive

	if err := model.DB.Save(&item).Error; err != nil {
		utils.Fail(c, 500, "更新失败")
		return
	}

	utils.SuccessWithMessage(c, "更新成功", item)
}

// DeleteScoreItem 删除评分细项
func (ScoreController) DeleteScoreItem(c *gin.Context) {
	id := c.Param("id")

	var item model.ScoreItem
	if err := model.DB.Preload("Category").First(&item, id).Error; err != nil {
		utils.Fail(c, 404, "评分细项不存在")
		return
	}

	// 固定项目的细项不允许删除
	if item.Category != nil && item.Category.IsFixed {
		utils.Fail(c, 400, "固定项目的细项不允许删除")
		return
	}

	if err := model.DB.Delete(&item).Error; err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// CapturePhoto 摄像头拍照保存（接收base64图片）
func (ScoreController) CapturePhoto(c *gin.Context) {
	var req struct {
		Image string `json:"image" binding:"required"` // base64编码的图片
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	// 解析base64数据
	imageData := req.Image
	// 去除 data:image/xxx;base64, 前缀
	if idx := strings.Index(imageData, ","); idx != -1 {
		imageData = imageData[idx+1:]
	}

	// 解码base64
	data, err := base64.StdEncoding.DecodeString(imageData)
	if err != nil {
		utils.Fail(c, 400, "图片数据解析失败")
		return
	}

	// 确定图片格式
	ext := ".jpg"
	if strings.Contains(req.Image, "image/png") {
		ext = ".png"
	}

	// 生成文件名
	filename := utils.GenerateUUID() + ext
	uploadPath := "./uploads/score_photos/"

	// 确保目录存在
	os.MkdirAll(uploadPath, 0755)

	// 保存文件
	if err := os.WriteFile(uploadPath+filename, data, 0644); err != nil {
		utils.Fail(c, 500, "保存失败")
		return
	}

	utils.Success(c, gin.H{
		"url": "/uploads/score_photos/" + filename,
	})
}
