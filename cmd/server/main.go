package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aiops-agent/internal/application/chat"
	"aiops-agent/internal/config"
	"aiops-agent/internal/infrastructure/llm/deepseek"
	"aiops-agent/internal/interfaces/handler"
	"aiops-agent/internal/interfaces/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("加载配置失败：", err)
	}

	llmClient := deepseek.NewClient(
		cfg.DeepSeekAPIKey,
		cfg.DeepSeekBaseURL,
		cfg.LLMDefaultModel,
	)

	chatService := chat.NewChatService(llmClient)
	chatHandler := handler.NewChatHandler(chatService)
	router := router.NewRouter(chatHandler)

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 5. 启动 HTTP Server
	go func() {
		log.Printf("HTTP 服务启动，监听端口：%s", cfg.ServerPort)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务启动失败：%v", err)
		}
	}()

	// 6. 监听系统退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("收到退出信号，准备关闭 HTTP 服务...")

	// 7. 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("HTTP 服务优雅关闭失败：%v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("强制关闭 HTTP 服务失败：%v", closeErr)
		}
	}

	log.Println("HTTP 服务已关闭")
}
