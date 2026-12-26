package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultDeepSeekBaseURL = "https://api.deepseek.com"
	defaultDeepSeekModel   = "deepseek-chat"
	deepSeekModelPath      = "/chat/completions"
)

// aiChatClient 抽象模型调用，便于单测替换。
type aiChatClient interface {
	Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error)
	Model() string
}

type deepSeekClient struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

func newDeepSeekClientFromEnv() *deepSeekClient {
	baseURL := strings.TrimSpace(os.Getenv("DEEPSEEK_BASE_URL"))
	if baseURL == "" {
		baseURL = defaultDeepSeekBaseURL
	}
	model := strings.TrimSpace(os.Getenv("DEEPSEEK_MODEL"))
	if model == "" {
		model = defaultDeepSeekModel
	}
	return &deepSeekClient{
		apiKey:     strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY")),
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      model,
		httpClient: &http.Client{Timeout: 55 * time.Second},
	}
}

func (c *deepSeekClient) Model() string { return c.model }

type deepSeekChatRequest struct {
	Model          string                  `json:"model"`
	Messages       []deepSeekMessage       `json:"messages"`
	Temperature    float64                 `json:"temperature"`
	MaxTokens      int                     `json:"max_tokens"`
	ResponseFormat *deepSeekResponseFormat `json:"response_format,omitempty"`
	Stream         bool                    `json:"stream"`
}

type deepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type deepSeekResponseFormat struct {
	Type string `json:"type"`
}

type deepSeekChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Complete 调用 OpenAI 兼容的 chat/completions 接口，返回模型原始文本内容。
func (c *deepSeekClient) Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	if strings.TrimSpace(c.apiKey) == "" {
		return "", fmt.Errorf("%w：请为 query-service 设置环境变量 DEEPSEEK_API_KEY 后重启", ErrAIUnavailable)
	}
	payload := deepSeekChatRequest{
		Model: c.model,
		Messages: []deepSeekMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    0.1,
		MaxTokens:      1500,
		ResponseFormat: &deepSeekResponseFormat{Type: "json_object"},
		Stream:         false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("%w：构造模型请求失败", ErrAIUpstream)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+deepSeekModelPath, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("%w：构造模型请求失败", ErrAIUpstream)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", context.Canceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("%w：生成超时，请稍后重试", ErrAIUpstream)
		}
		return "", fmt.Errorf("%w：无法连接 DeepSeek 服务，请检查网络或 DEEPSEEK_BASE_URL", ErrAIUpstream)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("%w：读取模型响应失败", ErrAIUpstream)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		message := deepSeekErrorMessage(data)
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return "", fmt.Errorf("%w：DeepSeek API Key 无效或无权访问，请检查 DEEPSEEK_API_KEY", ErrAIUnavailable)
		case http.StatusPaymentRequired:
			return "", fmt.Errorf("%w：DeepSeek 账户余额不足", ErrAIUnavailable)
		case http.StatusTooManyRequests:
			return "", fmt.Errorf("%w：DeepSeek 请求过于频繁，请稍后重试", ErrAIUpstream)
		default:
			if message == "" {
				message = "请稍后重试"
			}
			return "", fmt.Errorf("%w：DeepSeek 返回错误（%d）：%s", ErrAIUpstream, resp.StatusCode, message)
		}
	}
	var parsed deepSeekChatResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", fmt.Errorf("%w：DeepSeek 返回内容无法解析", ErrAIUpstream)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("%w：DeepSeek 返回错误：%s", ErrAIUpstream, parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("%w：DeepSeek 未返回内容", ErrAIUpstream)
	}
	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("%w：DeepSeek 未返回有效内容", ErrAIUpstream)
	}
	return content, nil
}

func deepSeekErrorMessage(data []byte) string {
	var parsed deepSeekChatResponse
	if err := json.Unmarshal(data, &parsed); err == nil && parsed.Error != nil {
		return strings.TrimSpace(parsed.Error.Message)
	}
	return ""
}
