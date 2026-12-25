package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aiops-agent/internal/application/chat"
	"aiops-agent/internal/config"
	"aiops-agent/internal/domain/agent"
	domainTool "aiops-agent/internal/domain/tool"
	"aiops-agent/internal/infrastructure/llm/deepseek"
	infrastructureTool "aiops-agent/internal/infrastructure/tool"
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
	registry, err := initTools()
	if err != nil {
		log.Fatal("初始化工具失败：", err)
	}

	engine, err := agent.NewAgentEngine(llmClient, registry, cfg.LLMDefaultModel, 10)
	chatService := chat.NewChatService(engine)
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

func initTools() (*domainTool.Registry, error) {
	registry := domainTool.NewRegistry()

	tools := []domainTool.Tool{
		infrastructureTool.NewCPUUsageTool(),
		infrastructureTool.NewMemoryUsageTool(),
	}

	for _, t := range tools {
		if err := registry.Register(t); err != nil {
			return nil, fmt.Errorf(
				"register tool %s failed: %w",
				t.Name(),
				err,
			)
		}
	}

	return registry, nil
}
