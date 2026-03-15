package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	JWT      JWTConfig
	Database DatabaseConfig
	Upload   UploadConfig
	Admin    AdminConfig
}

type ServerConfig struct {
	Port int
	Mode string
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

type DatabaseConfig struct {
	Type string
	Path string
}

type UploadConfig struct {
	Path          string
	MaxUploadSize int64
}

type AdminConfig struct {
	Username string
	Password string
}

var AppConfig Config

func LoadConfig() {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// 设置默认值
	viper.SetDefault("SERVER_PORT", 8080)
	viper.SetDefault("SERVER_MODE", "debug")
	viper.SetDefault("JWT_EXPIRE_HOURS", 24)
	viper.SetDefault("DB_TYPE", "sqlite")
	viper.SetDefault("DB_PATH", "./data/class_management.db")
	viper.SetDefault("UPLOAD_PATH", "./uploads")
	viper.SetDefault("MAX_UPLOAD_SIZE", 10)

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("警告: 未找到.env文件，使用默认配置: %v", err)
	}

	AppConfig = Config{
		Server: ServerConfig{
			Port: viper.GetInt("SERVER_PORT"),
			Mode: viper.GetString("SERVER_MODE"),
		},
		JWT: JWTConfig{
			Secret:      viper.GetString("JWT_SECRET"),
			ExpireHours: viper.GetInt("JWT_EXPIRE_HOURS"),
		},
		Database: DatabaseConfig{
			Type: viper.GetString("DB_TYPE"),
			Path: viper.GetString("DB_PATH"),
		},
		Upload: UploadConfig{
			Path:          viper.GetString("UPLOAD_PATH"),
			MaxUploadSize: viper.GetInt64("MAX_UPLOAD_SIZE"),
		},
		Admin: AdminConfig{
			Username: viper.GetString("ADMIN_USERNAME"),
			Password: viper.GetString("ADMIN_PASSWORD"),
		},
	}
}
