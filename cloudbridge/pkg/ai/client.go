package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// AIClient AI客户端接口
type AIClient interface {
	GenerateText(prompt string) (string, error)
	GenerateReply(conversationId, customerId, message string, history []string) (*AIReply, error)
	CheckTrigger(message string) (*TriggerResult, error)
}

// AIConfig AI配置
type AIConfig struct {
	Provider    string        // openai, azure, local
	ApiKey      string
	BaseUrl     string
	Model       string
	MaxTokens   int
	Temperature float64
	Timeout     time.Duration
}

// AIReply AI回复
type AIReply struct {
	Content    string  `json:"content"`
	Type       string  `json:"type"`
	Confidence float64 `json:"confidence"`
}

// TriggerResult 触发结果
type TriggerResult struct {
	ShouldTrigger bool    `json:"should_trigger"`
	Reason        string  `json:"reason"`
	Confidence    float64 `json:"confidence"`
}

// OpenAIClient OpenAI客户端
type OpenAIClient struct {
	config *AIConfig
	client *http.Client
	logger logx.Logger
}

// NewAIClient 创建AI客户端
func NewAIClient(config *AIConfig) AIClient {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &OpenAIClient{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
		logger: logx.WithContext(context.Background()),
	}
}

// GenerateText 生成文本
func (c *OpenAIClient) GenerateText(prompt string) (string, error) {
	return c.generateTextWithContext(prompt, nil)
}

// GenerateReply 生成回复
func (c *OpenAIClient) GenerateReply(conversationId, customerId, message string, history []string) (*AIReply, error) {
	// 构建提示词
	prompt := c.buildReplyPrompt(conversationId, customerId, message, history)

	// 生成回复
	content, err := c.generateTextWithContext(prompt, history)
	if err != nil {
		return nil, err
	}

	return &AIReply{
		Content:    content,
		Type:       "text",
		Confidence: 0.8, // 简化的置信度计算
	}, nil
}

// CheckTrigger 检查是否触发AI回复
func (c *OpenAIClient) CheckTrigger(message string) (*TriggerResult, error) {
	// 简化的触发逻辑，实际应该调用AI模型
	triggerWords := []string{"你好", "请问", "咨询", "帮助", "价格", "如何"}

	message = strings.ToLower(message)
	for _, word := range triggerWords {
		if strings.Contains(message, word) {
			return &TriggerResult{
				ShouldTrigger: true,
				Reason:        fmt.Sprintf("包含触发词: %s", word),
				Confidence:    0.9,
			}, nil
		}
	}

	return &TriggerResult{
		ShouldTrigger: false,
		Reason:        "未匹配触发条件",
		Confidence:    0.1,
	}, nil
}

// generateTextWithContext 生成带上下文的文本
func (c *OpenAIClient) generateTextWithContext(prompt string, history []string) (string, error) {
	url := c.config.BaseUrl + "/v1/chat/completions"

	// 构建消息列表
	messages := make([]map[string]interface{}, 0)

	// 添加系统消息
	messages = append(messages, map[string]interface{}{
		"role":    "system",
		"content": "你是一个专业的客服助手，请用友好的语气回答用户问题。",
	})

	// 添加历史消息
	for _, h := range history {
		messages = append(messages, map[string]interface{}{
			"role":    "user",
			"content": h,
		})
	}

	// 添加当前消息
	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": prompt,
	})

	// 构建请求体
	reqBody := map[string]interface{}{
		"model":       c.config.Model,
		"messages":    messages,
		"max_tokens":  c.config.MaxTokens,
		"temperature": c.config.Temperature,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.ApiKey)

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API请求失败 [%d]: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("API返回空结果")
	}

	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}

// buildReplyPrompt 构建回复提示词
func (c *OpenAIClient) buildReplyPrompt(conversationId, customerId, message string, history []string) string {
	prompt := fmt.Sprintf(`作为企业客服助手，请根据以下信息为客户提供专业、友好的回复：

客户ID: %s
会话ID: %s
客户消息: %s

`, customerId, conversationId, message)

	if len(history) > 0 {
		prompt += "历史对话:\n"
		for i, h := range history {
			prompt += fmt.Sprintf("%d. %s\n", i+1, h)
		}
		prompt += "\n"
	}

	prompt += `请提供：
1. 准确回答客户问题
2. 保持专业和友好的语气
3. 如果无法回答，建议转接人工客服
4. 回复简洁明了`

	return prompt
}
