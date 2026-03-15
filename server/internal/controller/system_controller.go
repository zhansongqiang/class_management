package controller

import (
	"class-management/internal/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SystemController 系统信息控制器
type SystemController struct{}

// 系统版本和作者信息
const (
	SystemVersion = "v1.0.0"
	SystemAuthor  = "zsq"
)

// SystemInfoResponse 系统信息响应
type SystemInfoResponse struct {
	Version  string                 `json:"version"`
	Author   string                 `json:"author"`
	Organization *OrganizationInfo  `json:"organization"`
}

// OrganizationInfo 单位信息
type OrganizationInfo struct {
	SchoolName  string `json:"school_name"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	Logo        string `json:"logo"`
	Description string `json:"description"`
}

// GetSystemInfo 获取系统信息
func (c *SystemController) GetSystemInfo(ctx *gin.Context) {
	var orgInfo *OrganizationInfo

	var org model.Organization
	if err := model.DB.First(&org).Error; err == nil {
		orgInfo = &OrganizationInfo{
			SchoolName:  org.SchoolName,
			Address:     org.Address,
			Phone:       org.Phone,
			Logo:        org.Logo,
			Description: org.Description,
		}
	} else {
		orgInfo = &OrganizationInfo{
			SchoolName:  "",
			Address:     "",
			Phone:       "",
			Logo:        "",
			Description: "",
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": SystemInfoResponse{
			Version:      SystemVersion,
			Author:       SystemAuthor,
			Organization: orgInfo,
		},
	})
}
