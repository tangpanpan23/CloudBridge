package yunxin

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// YunXinClient 云信IM客户端
type YunXinClient struct {
	config     *YunXinConfig
	httpClient *http.Client
	redis      *redis.Redis
	logger     logx.Logger
}

// YunXinConfig 云信IM配置
type YunXinConfig struct {
	AppKey      string        `json:"appKey"`      // AppKey
	AppSecret   string        `json:"appSecret"`   // AppSecret
	BaseUrl     string        `json:"baseUrl"`     // API基础URL
	Timeout     time.Duration `json:"timeout"`     // 请求超时时间
	RetryTimes  int           `json:"retryTimes"`  // 重试次数
	RetryDelay  time.Duration `json:"retryDelay"`  // 重试延迟
}

// SendMessageReq 发送消息请求
type SendMessageReq struct {
	FromAccid string                 `json:"fromAccid"` // 发送者账号
	Ope       int                    `json:"ope"`       // 操作类型 0:点对点 1:群聊
	ToAccid   string                 `json:"toAccid"`   // 接收者账号
	Type      string                 `json:"type"`      // 消息类型 txt:文本 img:图片等
	Body      map[string]interface{} `json:"body"`      // 消息体
	Option    map[string]interface{} `json:"option,omitempty"` // 消息选项
}

// SendMessageResp 发送消息响应
type SendMessageResp struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	Msgid     string `json:"msgid"`
	Timetag   int64  `json:"timetag"`
	Dest      string `json:"dest"`
	From      string `json:"from"`
	To        string `json:"to"`
}

// NewYunXinClient 创建云信IM客户端
func NewYunXinClient(config *YunXinConfig) *YunXinClient {
	if config.BaseUrl == "" {
		config.BaseUrl = "https://api.netease.im/nimserver"
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.RetryTimes == 0 {
		config.RetryTimes = 3
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = 2 * time.Second
	}

	return &YunXinClient{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		logger: logx.WithContext(context.Background()),
	}
}

// SendMessage 发送消息
func (c *YunXinClient) SendMessage(ctx context.Context, req *SendMessageReq) (*SendMessageResp, error) {
	var resp *SendMessageResp
	var err error

	// 重试机制
	for i := 0; i <= c.config.RetryTimes; i++ {
		resp, err = c.doSendMessage(ctx, req)
		if err == nil && resp.Code == 200 {
			return resp, nil
		}

		if i < c.config.RetryTimes {
			c.logger.Errorf("发送消息失败，重试第%d次: %v", i+1, err)
			time.Sleep(c.config.RetryDelay)
		}
	}

	return resp, err
}

// doSendMessage 执行发送消息
func (c *YunXinClient) doSendMessage(ctx context.Context, req *SendMessageReq) (*SendMessageResp, error) {
	url := fmt.Sprintf("%s/msg/sendMsg.action", c.config.BaseUrl)

	// 构建请求参数
	params := url.Values{}
	params.Set("from", req.FromAccid)
	params.Set("ope", strconv.Itoa(req.Ope))
	params.Set("to", req.ToAccid)
	params.Set("type", req.Type)

	// 消息体序列化
	bodyJson, err := json.Marshal(req.Body)
	if err != nil {
		return nil, fmt.Errorf("序列化消息体失败: %w", err)
	}
	params.Set("body", string(bodyJson))

	// 可选参数
	if req.Option != nil {
		optionJson, err := json.Marshal(req.Option)
		if err != nil {
			return nil, fmt.Errorf("序列化选项失败: %w", err)
		}
		params.Set("option", string(optionJson))
	}

	// 发送请求
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.setAuthHeaders(httpReq, params.Encode())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 解析响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result SendMessageResp
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 200 {
		return &result, fmt.Errorf("云信API错误 [%d]: %s", result.Code, result.Msg)
	}

	return &result, nil
}

// CreateUser 创建用户
func (c *YunXinClient) CreateUser(ctx context.Context, accid, name string) error {
	url := fmt.Sprintf("%s/user/create.action", c.config.BaseUrl)

	params := url.Values{}
	params.Set("accid", accid)
	params.Set("name", name)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(params.Encode()))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.setAuthHeaders(httpReq, params.Encode())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Info struct {
			Accid string `json:"accid"`
			Token string `json:"token"`
		} `json:"info"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 200 {
		return fmt.Errorf("云信API错误 [%d]: %s", result.Code, result.Msg)
	}

	return nil
}

// UpdateUserToken 更新用户token
func (c *YunXinClient) UpdateUserToken(ctx context.Context, accid string) (string, error) {
	url := fmt.Sprintf("%s/user/update.action", c.config.BaseUrl)

	params := url.Values{}
	params.Set("accid", accid)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(params.Encode()))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.setAuthHeaders(httpReq, params.Encode())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Info struct {
			Accid string `json:"accid"`
			Token string `json:"token"`
		} `json:"info"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 200 {
		return "", fmt.Errorf("云信API错误 [%d]: %s", result.Code, result.Msg)
	}

	return result.Info.Token, nil
}

// CreateChatroom 创建聊天室
func (c *YunXinClient) CreateChatroom(ctx context.Context, creator, name string) (string, error) {
	url := fmt.Sprintf("%s/chatroom/create.action", c.config.BaseUrl)

	params := url.Values{}
	params.Set("creator", creator)
	params.Set("name", name)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(params.Encode()))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.setAuthHeaders(httpReq, params.Encode())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Code        int    `json:"code"`
		Msg         string `json:"msg"`
		ChatroomId  string `json:"chatroomid"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 200 {
		return "", fmt.Errorf("云信API错误 [%d]: %s", result.Code, result.Msg)
	}

	return result.ChatroomId, nil
}

// setAuthHeaders 设置认证头
func (c *YunXinClient) setAuthHeaders(req *http.Request, body string) {
	// 获取当前时间戳
	curTime := strconv.FormatInt(time.Now().Unix(), 10)

	// 计算CheckSum
	checkSum := c.generateCheckSum(c.config.AppSecret, body, curTime)

	// 设置请求头
	req.Header.Set("AppKey", c.config.AppKey)
	req.Header.Set("CurTime", curTime)
	req.Header.Set("CheckSum", checkSum)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")
}

// generateCheckSum 生成校验码
func (c *YunXinClient) generateCheckSum(appSecret, body, curTime string) string {
	// CheckSum = SHA1(AppSecret + MD5(body) + CurTime)
	md5Body := md5.Sum([]byte(body))
	md5Str := hex.EncodeToString(md5Body)

	combined := appSecret + md5Str + curTime
	sha1Hash := sha1.Sum([]byte(combined))
	return hex.EncodeToString(sha1Hash[:])
}

