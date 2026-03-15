package controller

import (
	"class-management/internal/middleware"
	"class-management/internal/model"
	"class-management/internal/utils"
	"golang.org/x/crypto/bcrypt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserController struct{}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
	Role     string `json:"role" binding:"required"`
	Phone    string `json:"phone"`
	GradeID  *uint  `json:"grade_id"`
	ClassID  *uint  `json:"class_id"`
}

// ListUsers 用户列表
func (UserController) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	role := c.Query("role")
	keyword := c.Query("keyword")

	var users []model.User
	var total int64

	db := model.DB.Model(&model.User{})

	if role != "" {
		db = db.Where("role = ?", role)
	}
	if keyword != "" {
		db = db.Where("name LIKE ? OR username LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	db.Count(&total)
	db.Offset((page - 1) * pageSize).Limit(pageSize).Find(&users)

	utils.SuccessPage(c, users, total, page, pageSize)
}

// CreateUser 创建用户
func (UserController) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	// 检查用户名是否已存在
	var count int64
	model.DB.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		utils.Fail(c, 400, "用户名已存在")
		return
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Fail(c, 500, "密码加密失败")
		return
	}

	user := model.User{
		Username:      req.Username,
		Password:      string(hashedPassword),
		Name:          req.Name,
		Role:          model.Role(req.Role),
		Phone:         req.Phone,
		GradeID:       req.GradeID,
		ClassID:       req.ClassID,
		IsActive:      true,
		MustChangePwd: true,
	}

	if err := model.DB.Create(&user).Error; err != nil {
		utils.Fail(c, 500, "创建用户失败")
		return
	}

	utils.SuccessWithMessage(c, "创建成功", gin.H{"id": user.ID})
}

// UpdateUser 更新用户
func (UserController) UpdateUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var user model.User
	if err := model.DB.First(&user, id).Error; err != nil {
		utils.Fail(c, 404, "用户不存在")
		return
	}

	var req struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		GradeID *uint  `json:"grade_id"`
		ClassID *uint  `json:"class_id"`
		IsActive *bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.GradeID != nil {
		user.GradeID = req.GradeID
	}
	if req.ClassID != nil {
		user.ClassID = req.ClassID
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := model.DB.Save(&user).Error; err != nil {
		utils.Fail(c, 500, "更新失败")
		return
	}

	utils.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteUser 删除用户
func (UserController) DeleteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	// 不能删除自己
	currentUserID := middleware.GetCurrentUserID(c)
	if uint(id) == currentUserID {
		utils.Fail(c, 400, "不能删除自己")
		return
	}

	if err := model.DB.Delete(&model.User{}, id).Error; err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// ResetPassword 重置用户密码
func (UserController) ResetPassword(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var user model.User
	if err := model.DB.First(&user, id).Error; err != nil {
		utils.Fail(c, 404, "用户不存在")
		return
	}

	// 重置密码为 123456
	defaultPassword := "123456"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.Fail(c, 500, "密码加密失败")
		return
	}

	user.Password = string(hashedPassword)
	user.MustChangePwd = true

	if err := model.DB.Save(&user).Error; err != nil {
		utils.Fail(c, 500, "重置失败")
		return
	}

	utils.SuccessWithMessage(c, "密码已重置为 123456", nil)
}
