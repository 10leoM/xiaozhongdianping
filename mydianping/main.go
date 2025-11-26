package main

import (
	"fmt"
	"log/slog"
	"mydianping/backed/config"
	"mydianping/backed/pkg/logger"
	"time"

	"github.com/spf13/pflag"
)

func Init() {
	// 参数config是对应的长选项，c是短选项。"config.yaml"是默认值
	// 例子：--config=a.yaml  或者 -c=a.yaml，分别匹配长选项和短选项
	configPath := pflag.StringP("config", "c", "./backed/configs/config.yaml", "配置文件路径")
	pflag.Parse()

	fmt.Println("配置文件路径:", *configPath)

	// 读取配置文件
	config.InitConfig(*configPath)

	// 初始化日志
	logger.InitLogger(config.LogOption)
}

func main() {
	Init()

	// 输出配置信息

	fmt.Println("服务器配置:", *config.ServerOption)
	fmt.Println("数据库配置:", *config.MysqlOption)
	fmt.Println("日志配置:", *config.LogOption)

	for i := 0; i < 10; i++ {
		slog.Debug("这是一个调试日志", "iteration", i)
		slog.Info("这是一个信息日志", "iteration", i)
		time.Sleep(time.Second)
	}
}
