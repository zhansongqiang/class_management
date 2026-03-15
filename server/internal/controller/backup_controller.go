package controller

import (
	"class-management/internal/config"
	"class-management/internal/model"
	"class-management/internal/utils"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type BackupController struct{}

// ExportDatabase 导出数据库
func (BackupController) ExportDatabase(c *gin.Context) {
	dbPath := config.AppConfig.Database.Path
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		utils.Fail(c, 404, "数据库文件不存在")
		return
	}

	// 检查文件是否可读
	file, err := os.Open(dbPath)
	if err != nil {
		utils.Fail(c, 500, "无法读取数据库文件")
		return
	}
	file.Close()

	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("class_management_backup_%s.db", timestamp)

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "application/octet-stream")
	c.File(dbPath)
}

// ImportDatabase 导入/恢复数据库
func (BackupController) ImportDatabase(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "请选择文件")
		return
	}

	// 检查文件扩展名
	if len(file.Filename) < 3 || file.Filename[len(file.Filename)-3:] != ".db" {
		utils.Fail(c, 400, "请上传 .db 格式的数据库文件")
		return
	}

	dbPath := config.AppConfig.Database.Path

	// 备份当前数据库（如果存在）
	if _, err := os.Stat(dbPath); err == nil {
		backupPath := dbPath + ".bak_" + time.Now().Format("20060102_150405")
		if err := copyFile(dbPath, backupPath); err != nil {
			utils.Fail(c, 500, "备份当前数据库失败")
			return
		}
	}

	// 保存上传的文件到临时位置
	tempPath := dbPath + ".temp"
	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		utils.Fail(c, 500, "保存上传文件失败")
		return
	}

	// 关闭当前数据库连接
	sqlDB, err := model.DB.DB()
	if err == nil {
		sqlDB.Close()
	}

	// 替换数据库文件
	if err := os.Rename(tempPath, dbPath); err != nil {
		// 如果替换失败，尝试复制
		if err := copyFile(tempPath, dbPath); err != nil {
			utils.Fail(c, 500, "替换数据库文件失败")
			return
		}
		os.Remove(tempPath)
	}

	// 重新初始化数据库连接
	model.InitDB()

	utils.SuccessWithMessage(c, "数据库恢复成功，请重新登录", nil)
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}
