package logger

import (
	"fmt"
	"log/slog"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

// 使用方法：
// 1. 先定义一个日志选项结构体，例如：
// logConfig := &LogSetting{
// 	Filename:   "dianping.log",
// 	Level:      "info",
// 	MaxSize:    100,
// 	MaxBackups: 3,
// 	MaxAge:     7,
// }
// 2. 调用InitLogger函数初始化日志，例如：
// InitLogger(logConfig)
// 3. 日志使用直接 slog.Info("dfsf")就行

// 初始化后，日志使用直接 slog.Info("dfsf")就行
//
//	func InitLogger(level string) error {
//		file, err := os.OpenFile("dianping.log", os.O_CREATE|os.O_APPEND, 0666)
//		if err != nil {
//			return err
//		}
//		//使用json格式
//		logger := slog.New(slog.NewJSONHandler(file, &slog.HandlerOptions{
//			AddSource: true,
//			Level:     LogLevel(level),
//		}))
//		slog.SetDefault(logger)
//		return nil
//	}
//
// 日志选项结构体
type LogSetting struct {
	Filename   string // 日志文件的位置
	Level      string // 日志等级
	MaxSize    int    // 文件最大尺寸(以mb为单位)
	MaxBackups int    // 保留的最大文件个数
	MaxAge     int    // 保留旧文件的最大天数
}

// 日志等级变量，默认是info等级
var LogLevel = new(slog.LevelVar)

func InitLogger(logConfig *LogSetting) {
	fmt.Println("logConfig:", logConfig)
	log := lumberjack.Logger{ // lumberjack.Logger日志文件滚动配置
		Filename:   logConfig.Filename,   //日志文件的位置
		MaxSize:    logConfig.MaxSize,    //文件最大尺寸(以mb为单位)
		MaxBackups: logConfig.MaxBackups, //保留的最大文件个数
		MaxAge:     logConfig.MaxAge,     //保留旧文件的最大天数
		LocalTime:  true,                 //使用本地时间创建时间戳
	}

	LogLevel.Set(GetLogLevel(logConfig.Level)) //这样就可以在运行时更新日志等级

	//使用json格式
	logger := slog.New(slog.NewJSONHandler(&log, &slog.HandlerOptions{
		AddSource: true,
		Level:     LogLevel,
	}))

	slog.SetDefault(logger)

	// 测试日志输出
	slog.Debug("日志初始化", "level", logConfig.Level)
}
func SetLevel(level string) {
	LogLevel.Set(GetLogLevel(level))
}

// 获得日志等级
func GetLogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	}
	return slog.LevelInfo
}
