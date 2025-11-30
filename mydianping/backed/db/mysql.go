package db

import (
	"database/sql"
	"fmt"
	"time"

	"mydianping/backed/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 保存已经初始化的全局 gorm 连接句柄
var DB *gorm.DB

// NewMySQL 根据配置初始化 *gorm.DB，并同步设置底层连接池参数
// 返回值既会写入全局 DB 变量，也会直接返回给调用方使用
func NewMySQL(cfg *config.MysqlSetting) (*gorm.DB, error) {
	if cfg == nil {
		return nil, fmt.Errorf("mysql config is nil")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open mysql failed: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB failed: %w", err)
	}

	// 配置连接池参数
	tunePool(sqlDB, cfg)
	DB = db
	return db, nil
}

func tunePool(sqlDB *sql.DB, cfg *config.MysqlSetting) {
	if sqlDB == nil || cfg == nil {
		return
	}

	if cfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	// 统一设置连接最大存活时间，避免频繁重连造成开销
	sqlDB.SetConnMaxLifetime(60 * time.Minute)
}

func InitMySQL(cfg *config.MysqlSetting) *gorm.DB {
	db, err := NewMySQL(cfg)
	if err != nil {
		panic(err)
	}
	return db
}
