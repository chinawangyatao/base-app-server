package settings

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"base-app-server/middleware"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func Init() {
	//	初始化配置
	if err := InitViper(); err != nil {
		fmt.Println("初始化 viper 出错！", err)
		return
	}

	//	初始化日志
	if err := InitLogger(); err != nil {
		fmt.Println("初始化日志出错！", err)
		return
	}
	defer zap.L().Sync()

	//	初始化数据库
	if err := InitMySql(); err != nil {
		fmt.Println("初始化数据库出错！", err)
		return
	}
	defer MysqlClose()

	//	初始化 redis
	if err := InitRedis(); err != nil {
		fmt.Println("初始化 redis 出错！", err)
		return
	}
	defer RedisClose()

	// 注入 Redis 给 JWT 中间件（黑名单、refresh token）
	middleware.SetRedis(GetRedis())

	// 初始化路由
	r := InitRouter()
	//	启动服务
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", viper.GetInt("app.port")),
		Handler: r,
	}

	go func() {
		// 开启一个goroutine启动服务
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zap.L().Error("listen: %s\n", zap.Error(err))
		}
	}()

	// 等待中断信号来优雅地关闭服务器，为关闭服务器操作设置一个5秒的超时
	quit := make(chan os.Signal, 1) // 创建一个接收信号的通道
	// kill 默认会发送 syscall.SIGTERM 信号
	// kill -2 发送 syscall.SIGINT 信号，我们常用的Ctrl+C就是触发系统SIGINT信号
	// kill -9 发送 syscall.SIGKILL 信号，但是不能被捕获，所以不需要添加它
	// signal.Notify把收到的 syscall.SIGINT或syscall.SIGTERM 信号转发给quit
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 此处不会阻塞
	<-quit                                               // 阻塞在此，当接收到上述两种信号时才会往下执行
	zap.L().Info("Shutdown Server ...")
	// 创建一个5秒超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// 5秒内优雅关闭服务（将未处理完的请求处理完再关闭服务），超过5秒就超时退出
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Error("Server Shutdown: ", zap.Error(err))
	}

	zap.L().Info("Server exiting")
}
