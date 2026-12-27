// Package repository 数据访问层，统一封装 GORM 操作，供 Service 层调用。
package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"devops-sphere/backend/internal/config"
	"devops-sphere/backend/internal/model"
)

// Repository 数据访问入口
type Repository struct {
	DB *gorm.DB
}

// New 创建 Repository
func New(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

// Open 根据配置创建数据库连接，支持 postgres / sqlite
func Open(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.Database.Driver {
	case "sqlite":
		if dir := filepath.Dir(cfg.Database.DSN); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("创建数据库目录失败: %w", err)
			}
		}
		dialector = sqlite.Open(cfg.Database.DSN)
	default:
		dialector = postgres.Open(cfg.Database.DSN)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		NowFunc: func() time.Time { return time.Now().Local() },
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	return db, nil
}

// AutoMigrate 自动同步表结构（开发环境使用；生产可执行 migrations 下的 SQL）
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{}, &model.Role{}, &model.Permission{},
		&model.Project{}, &model.ProjectMember{}, &model.Environment{},
		&model.Pipeline{}, &model.PipelineStage{}, &model.PipelineTask{},
		&model.PipelineRun{}, &model.BuildLog{},
		&model.Deployment{}, &model.Artifact{}, &model.ConfigItem{},
		&model.ProjectImage{},
		&model.AlertRule{}, &model.AlertRecord{},
	)
}

// paginate 计算分页参数，page 从 1 开始
func paginate(page, size int) (limit, offset int) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	return size, (page - 1) * size
}
