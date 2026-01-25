package config

import (
	"fmt"
	"log/slog"
	"mydianping/backed/pkg/logger"
	"mydianping/backed/pkg/mail"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

var (
	ServerOption *ServerSetting
	MysqlOption  *MysqlSetting
	RedisOption  *RedisSetting
	LogOption    *logger.LogSetting
	JwtOption    *JWTSetting
	MailOption   *mail.MailSetting
)

type MysqlSetting struct {
	Host         string `yaml:"Host"`
	Username     string `yaml:"Username"`
	Password     string `yaml:"Password"`
	DBName       string `yaml:"DBName"`
	MaxIdleConns int    `yaml:"MaxIdleConns"`
	MaxOpenConns int    `yaml:"MaxOpenConns"`
}

type RedisSetting struct {
	Host     string `yaml:"Host"`
	Password string `yaml:"Password"`
	PoolSize int    `yaml:"PoolSize"`
}

type ServerSetting struct {
	RunMode      string        `yaml:"RunMode"`
	HttpPort     int           `yaml:"HttpPort"`
	ReadTimeout  time.Duration `yaml:"ReadTimeout"`
	WriteTimeout time.Duration `yaml:"WriteTimeout"`
}

type JWTSetting struct {
	Secret string        `yaml:"Secret"`
	Issuer string        `yaml:"Issuer"`
	Expire time.Duration `yaml:"Expire"`
}

// 打开配置文件进行读取
func ReadConfigFile(path string) error {
	// viper是可以开箱即用的，这样写法就类似单例模式
	// 也可以创建viper 比如 vp:=viper.New()
	viper.SetConfigFile(path) // 指定配置文件名和位置
	if err := viper.ReadInConfig(); err != nil {
		return err
	}

	viper.WatchConfig() // 该函数内部是开启了一个新协程去监听配置文件是否更新

	// 配置文件更新后的回调函数，当配置文件更新时，会调用该函数
	viper.OnConfigChange(func(in fsnotify.Event) {
		reloadAllSection()
		//查看是否有更新了日志等级
		if logger.GetLogLevel(LogOption.Level) != logger.LogLevel.Level() {
			logger.SetLevel(LogOption.Level)
		}
		fmt.Println("配置文件更新了")
	})
	return nil
}

// 再次读取数据
func reloadAllSection() {
	err := ReadSection("server", &ServerOption)
	if err != nil {
		slog.Error("read server section error", "err", err)
	}
	err = ReadSection("mysql", &MysqlOption)
	if err != nil {
		slog.Error("read mysql section error", "err", err)
	}
	err = ReadSection("log", &LogOption)
	if err != nil {
		slog.Error("read log section error", "err", err)
	}
	err = ReadSection("redis", &RedisOption)
	if err != nil {
		slog.Error("read redis section error", "err", err)
	}
	err = ReadSection("jwt", &JwtOption)
	if err != nil {
		slog.Error("read jwt section error", "err", err)
	}
	err = ReadSection("jwt", &JwtOption)
	if err != nil {
		slog.Error("read jwt section error", "err", err)
	}
	err = ReadSection("mail", &MailOption)
	if err != nil {
		slog.Error("read mail section error", "err", err)
	}
}

// 分段读取
func ReadSection(key string, v any) error {
	return viper.UnmarshalKey(key, v)
}

// config/config.go
func InitConfig(configPath string) {
	// 手动指定配置文件
	if err := ReadConfigFile(configPath); err != nil {
		panic(err)
	}

	// 读取各个分段配置
	err := ReadSection("server", &ServerOption)
	if err != nil {
		panic(err)
	}
	err = ReadSection("mysql", &MysqlOption)
	if err != nil {
		panic(err)
	}
	err = ReadSection("log", &LogOption)
	if err != nil {
		panic(err)
	}
	err = ReadSection("redis", &RedisOption)
	if err != nil {
		panic(err)
	}
	err = ReadSection("jwt", &JwtOption)
	if err != nil {
		panic(err)
	}
	err = ReadSection("mail", &MailOption)
	if err != nil {
		panic(err)
	}
}
