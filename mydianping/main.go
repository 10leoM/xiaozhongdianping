package main

import (
	"context"
	"fmt"
	"mydianping/backed/config"
	"mydianping/backed/dal/query"
	"mydianping/backed/db"
	"mydianping/backed/handler/mq"
	"mydianping/backed/pkg/logger"
	"mydianping/backed/router"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/pflag"
)

func Init() {
	// 参数config是对应的长选项，c是短选项。"config.yaml"是默认值，第四个参数是描述
	// 例子：--config=a.yaml  或者 -c=a.yaml，分别匹配长选项和短选项
	configPath := pflag.StringP("config", "c", "./backed/configs/config.yaml", "配置文件路径")
	pflag.Parse()

	// fmt.Println("配置文件路径:", *configPath)

	// 读取配置文件
	config.InitConfig(*configPath)

	// 初始化日志
	logger.InitLogger(config.LogOption)

	// 初始化MySQL连接
	db.DB = db.InitMySQL(config.MysqlOption)
	query.SetDefault(db.DB)

	// 初始化Redis连接
	db.RedisDb = db.InitRedis(config.RedisOption)

}

func main() {
	Init()

	// 输出配置信息

	// fmt.Println("服务器配置:", *config.ServerOption)
	// fmt.Println("数据库配置:", *config.MysqlOption)
	// fmt.Println("日志配置:", *config.LogOption)

	// for i := 0; i < 10; i++ {
	// 	slog.Debug("这是一个调试日志", "iteration", i)
	// 	slog.Info("这是一个信息日志", "iteration", i)
	// 	time.Sleep(time.Second)
	// }

	// 启动消息流消费者
	mq.StartStream()

	// 创建路由
	r := router.NewRouter()
	// err := r.Run(":" + config.ServerOption.HttpPort)
	// if err != nil {
	// 	panic(err)
	// }

	//创建HTTP服务器
	server := http.Server{
		Addr:         ":" + fmt.Sprintf("%d", config.ServerOption.HttpPort),
		ReadTimeout:  config.ServerOption.ReadTimeout,
		WriteTimeout: config.ServerOption.WriteTimeout,
		Handler:      r,
	}

	fmt.Println("服务器地址:http://localhost" + server.Addr)

	// 启动服务器（在单独的协程中启动）
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	// 注册信号捕捉，信号到来quit通道会接收到消息，随后优雅关闭服务器
	quit := make(chan os.Signal, 1)
	// Notify函数将会把收到的syscall.SIGINT或syscall.SIGTERM信号传递给quit通道
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // syscall.SIGKILL是无法捕捉的
	<-quit
	fmt.Println("shutdown server...")

	//创建超时上下文，Shutdown可以让未处理的连接在这个时间内关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		panic(err)
	}
	fmt.Println("server shutdown success")

}
