package config

import (
	"fmt"
	"os"
	"path/filepath"

	"scvg-ops/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// DB 全局数据库实例
var DB *gorm.DB

// DBName 数据库文件名
var DBName = "ops.db"

// InitDB 初始化 SQLite 数据库并自动迁移模型
func InitDB() {
	currentDir, _ := os.Getwd()
	fmt.Printf("Current working directory: %s\n", currentDir)

	dbPath, _ := filepath.Abs(DBName)
	fmt.Printf("Database path: %s\n", dbPath)

	if _, err := os.Stat(DBName); os.IsNotExist(err) {
		fmt.Printf("Database file %s does not exist, will be created\n", DBName)
	} else {
		fmt.Printf("Database file %s exists\n", DBName)
	}

	var err error
	DB, err = gorm.Open(sqlite.Open(DBName), &gorm.Config{})
	if err != nil {
		fmt.Printf("Database connection error: %v\n", err)
		panic("failed to connect database")
	}

	fmt.Println("Database connected successfully")

	// 自动迁移模型
	err = DB.AutoMigrate(
		&models.PendingChange{},
		&models.ChangeReview{},
		&models.KBMetadata{},
		&models.ComponentMetadata{},
	)
	if err != nil {
		fmt.Printf("Migration error: %v\n", err)
		panic("failed to migrate database")
	}

	fmt.Println("Database migration completed")
}

// GetDB 返回数据库实例
func GetDB() *gorm.DB {
	return DB
}
