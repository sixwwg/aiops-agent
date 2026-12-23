package deepseek

import (
	"aiops-agent/internal/domain/llm"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type DeepSeekClient struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

func NewClient(apiKey, baseURL, model string) *DeepSeekClient {
	return &DeepSeekClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (dc *DeepSeekClient) Chat(
	ctx context.Context,
	req llm.ChatRequest,
) (*llm.ChatResponse, error) {

	// 1. 使用默认模型
	if req.Model == "" {
		req.Model = dc.model
	}

	// 2. 转换请求参数
	deepSeekReq, err := toDeepseekChatRequest(&req)
	if err != nil {
		return nil, fmt.Errorf("转换 DeepSeek 请求失败: %w", err)
	}

	// 3. JSON 序列化
	data, err := json.Marshal(deepSeekReq)
	if err != nil {
		return nil, fmt.Errorf("序列化 DeepSeek 请求失败: %w", err)
	}

	// 4. 创建 HTTP 请求
	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		dc.baseURL,
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}

	// 5. 设置请求头
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+dc.apiKey)

	// 6. 发送 HTTP 请求
	res, err := dc.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求 DeepSeek API 失败: %w", err)
	}
	defer res.Body.Close()

	// 7. 检查 HTTP 状态码
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 DeepSeek 响应失败: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"DeepSeek API 返回异常状态码: %d, body: %s",
			res.StatusCode,
			string(body),
		)
	}

	// 8. JSON 反序列化
	var dcResponse ChatResponse
	if err := json.Unmarshal(body, &dcResponse); err != nil {
		return nil, fmt.Errorf("解析 DeepSeek 响应失败: %w", err)
	}

	// 9. 转换成内部统一响应
	return toDeepseekChatResponse(dcResponse)
}
