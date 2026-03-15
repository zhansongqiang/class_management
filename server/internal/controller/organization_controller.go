package controller

import (
	"class-management/internal/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

// OrganizationController 单位信息控制器
type OrganizationController struct{}

// GetOrganization 获取单位信息
func (c *OrganizationController) GetOrganization(ctx *gin.Context) {
	var org model.Organization
	if err := model.DB.First(&org).Error; err != nil {
		// 如果没有记录，返回空对象
		ctx.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"school_name":  "",
				"address":      "",
				"phone":        "",
				"logo":         "",
				"description":  "",
			},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": org,
	})
}

// UpdateOrganization 更新单位信息
func (c *OrganizationController) UpdateOrganization(ctx *gin.Context) {
	var req struct {
		SchoolName  string `json:"school_name"`
		Address     string `json:"address"`
		Phone       string `json:"phone"`
		Logo        string `json:"logo"`
		Description string `json:"description"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	var org model.Organization
	result := model.DB.First(&org)
	if result.Error != nil {
		// 创建新记录
		org = model.Organization{
			SchoolName:  req.SchoolName,
			Address:     req.Address,
			Phone:       req.Phone,
			Logo:        req.Logo,
			Description: req.Description,
		}
		if err := model.DB.Create(&org).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建单位信息失败"})
			return
		}
	} else {
		// 更新现有记录
		org.SchoolName = req.SchoolName
		org.Address = req.Address
		org.Phone = req.Phone
		org.Logo = req.Logo
		org.Description = req.Description
		if err := model.DB.Save(&org).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新单位信息失败"})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
		"data":    org,
	})
}
