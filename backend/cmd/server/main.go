package main

import (
	"log"
	"os"
	"path/filepath"
	"sponge-ai/backend/internal/api"
	"sponge-ai/backend/internal/config"
	"sponge-ai/backend/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 连接数据库
	var db *gorm.DB
	if cfg.Database.Type == "sqlite" {
		// 确保数据目录存在
		dbDir := filepath.Dir(cfg.Database.Path)
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}

		db, err = gorm.Open(sqlite.Open(cfg.Database.DSN()), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect SQLite database: %v", err)
		}
		log.Printf("Connected to SQLite database: %s", cfg.Database.Path)
	} else {
		db, err = gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect MySQL database: %v", err)
		}
		log.Printf("Connected to MySQL database")
	}

	// 自动迁移数据库
	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed")

	// 创建Gin引擎
	r := gin.Default()

	// 设置路由
	api.SetupRoutes(r, db, cfg)

	// 启动服务器
	addr := cfg.Server.Address()
	log.Printf("Server starting on %s", addr)
	log.Printf("Health check: http://%s/health", addr)
	log.Printf("API docs: http://%s/api/v1", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
