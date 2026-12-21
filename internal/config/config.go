package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DeepSeekAPIKey  string
	DeepSeekBaseURL string
	LLMDefaultModel string
	ServerPort      string
}

func Load() (*Config, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	fmt.Println("当前工作目录：", wd)

	// 加载 .env 文件；如果文件不存在，则继续读取系统环境变量
	_ = godotenv.Load()

	cfg := &Config{
		DeepSeekAPIKey:  strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY")),
		DeepSeekBaseURL: getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com/chat/completions"),
		LLMDefaultModel: getEnv("LLM_DEFAULT_MODEL", "deepseek-flash"),
		ServerPort:      getEnv("SERVER_PORT", "8080"),
	}

	if cfg.DeepSeekAPIKey == "" {
		return nil, os.ErrInvalid
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}
	return value
}
