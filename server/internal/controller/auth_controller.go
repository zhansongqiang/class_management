package controller

import (
	"class-management/internal/middleware"
	"class-management/internal/model"
	"class-management/internal/utils"
	"golang.org/x/crypto/bcrypt"

	"github.com/gin-gonic/gin"
)

type AuthController struct{}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token        string      `json:"token"`
	User         UserInfo    `json:"user"`
	MustChangePwd bool       `json:"must_change_pwd"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar"`
}

// Login 用户登录
func (AuthController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误")
		return
	}

	var user model.User
	if err := model.DB.Where("username = ? AND is_active = ?", req.Username, true).First(&user).Error; err != nil {
		utils.Fail(c, 401, "用户名或密码错误")
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		utils.Fail(c, 401, "用户名或密码错误")
		return
	}

	// 生成Token
	token, err := utils.GenerateToken(user.ID, user.Username, string(user.Role))
	if err != nil {
		utils.Fail(c, 500, "生成令牌失败")
		return
	}

	utils.Success(c, LoginResponse{
		Token: token,
		User: UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Name:     user.Name,
			Role:     string(user.Role),
			Avatar:   user.Avatar,
		},
		MustChangePwd: user.MustChangePwd,
	})
}

// ChangePassword 修改密码
func (AuthController) ChangePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误，新密码至少6位")
		return
	}

	userID := middleware.GetCurrentUserID(c)
	var user model.User
	if err := model.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, 404, "用户不存在")
		return
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		utils.Fail(c, 400, "原密码错误")
		return
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.Fail(c, 500, "密码加密失败")
		return
	}

	// 更新密码
	user.Password = string(hashedPassword)
	user.MustChangePwd = false
	if err := model.DB.Save(&user).Error; err != nil {
		utils.Fail(c, 500, "保存失败")
		return
	}

	utils.SuccessWithMessage(c, "密码修改成功", nil)
}

// GetCurrentUser 获取当前用户信息
func (AuthController) GetCurrentUser(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	var user model.User
	if err := model.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, 404, "用户不存在")
		return
	}

	utils.Success(c, UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Name:     user.Name,
		Role:     string(user.Role),
		Avatar:   user.Avatar,
	})
}
