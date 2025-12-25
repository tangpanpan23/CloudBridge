package wechat

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"cloudbridge/common/ctxdata"
	"github.com/zeromicro/go-zero/core/logx"
)

// WechatClient 企业微信客户端
type WechatClient struct {
	config     *WechatConfig
	httpClient *http.Client
	logger     logx.Logger
}

// WechatConfig 企业微信配置
type WechatConfig struct {
	CorpId         string `json:"corpId"`         // 企业ID
	CorpSecret     string `json:"corpSecret"`     // 企业Secret
	Token          string `json:"token"`          // Token
	EncodingAesKey string `json:"encodingAesKey"` // 加密Key
	CallbackUrl    string `json:"callbackUrl"`    // 回调URL
	BaseUrl        string `json:"baseUrl"`        // API基础URL
	Timeout        time.Duration `json:"timeout"` // 请求超时时间
}

// NewWechatClient 创建企业微信客户端
func NewWechatClient(config *WechatConfig) *WechatClient {
	if config.BaseUrl == "" {
		config.BaseUrl = "https://qyapi.weixin.qq.com"
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &WechatClient{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		logger: logx.WithContext(context.Background()),
	}
}

// GetAccessToken 获取访问令牌
func (c *WechatClient) GetAccessToken(ctx context.Context) (string, error) {
	url := fmt.Sprintf("%s/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		c.config.BaseUrl, c.config.CorpId, c.config.CorpSecret)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return "", fmt.Errorf("获取access_token失败: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return "", fmt.Errorf("企业微信API错误: %s", result.ErrMsg)
	}

	return result.AccessToken, nil
}

// SendMessage 发送消息给客户
func (c *WechatClient) SendMessage(ctx context.Context, accessToken, toUser, content string) error {
	url := fmt.Sprintf("%s/cgi-bin/message/send?access_token=%s", c.config.BaseUrl, accessToken)

	message := map[string]interface{}{
		"touser":  toUser,
		"msgtype": "text",
		"agentid": 1000002, // 企业微信应用的agentid
		"text": map[string]string{
			"content": content,
		},
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("发送消息失败: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		MsgId   string `json:"msgid"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return fmt.Errorf("企业微信API错误: %s", result.ErrMsg)
	}

	return nil
}

// VerifyCallback 验证回调URL
func (c *WechatClient) VerifyCallback(ctx context.Context, msgSignature, timestamp, nonce, echostr string) (string, error) {
	// 验证消息签名
	if !c.verifySignature(msgSignature, timestamp, nonce, echostr) {
		return "", fmt.Errorf("消息签名验证失败")
	}

	// 解密echostr
	decrypted, err := c.decryptMsg(echostr)
	if err != nil {
		return "", fmt.Errorf("解密echostr失败: %w", err)
	}

	return decrypted, nil
}

// DecryptMessage 解密接收到的消息
func (c *WechatClient) DecryptMessage(ctx context.Context, msgSignature, timestamp, nonce, encrypt string) (string, error) {
	// 验证消息签名
	if !c.verifySignature(msgSignature, timestamp, nonce, encrypt) {
		return "", fmt.Errorf("消息签名验证失败")
	}

	// 解密消息
	decrypted, err := c.decryptMsg(encrypt)
	if err != nil {
		return "", fmt.Errorf("解密消息失败: %w", err)
	}

	return decrypted, nil
}

// EncryptMessage 加密要发送的消息
func (c *WechatClient) EncryptMessage(ctx context.Context, message, timestamp, nonce string) (string, error) {
	encrypted, err := c.encryptMsg(message)
	if err != nil {
		return "", fmt.Errorf("加密消息失败: %w", err)
	}

	// 生成签名
	signature := c.generateSignature(timestamp, nonce, encrypted)

	return fmt.Sprintf(`<xml>
<Encrypt><![CDATA[%s]]></Encrypt>
<MsgSignature><![CDATA[%s]]></MsgSignature>
<TimeStamp>%s</TimeStamp>
<Nonce><![CDATA[%s]]></Nonce>
</xml>`, encrypted, signature, timestamp, nonce), nil
}

// verifySignature 验证消息签名
func (c *WechatClient) verifySignature(msgSignature, timestamp, nonce, data string) bool {
	strs := []string{c.config.Token, timestamp, nonce, data}
	sort.Strings(strs)
	hashStr := strings.Join(strs, "")
	hash := sha1.Sum([]byte(hashStr))
	signature := fmt.Sprintf("%x", hash)
	return signature == msgSignature
}

// generateSignature 生成消息签名
func (c *WechatClient) generateSignature(timestamp, nonce, data string) string {
	strs := []string{c.config.Token, timestamp, nonce, data}
	sort.Strings(strs)
	hashStr := strings.Join(strs, "")
	hash := sha1.Sum([]byte(hashStr))
	return fmt.Sprintf("%x", hash)
}

// decryptMsg 解密消息
func (c *WechatClient) decryptMsg(encrypt string) (string, error) {
	aesKey, err := base64.StdEncoding.DecodeString(c.config.EncodingAesKey + "=")
	if err != nil {
		return "", fmt.Errorf("解码AES密钥失败: %w", err)
	}

	encryptData, err := base64.StdEncoding.DecodeString(encrypt)
	if err != nil {
		return "", fmt.Errorf("解码加密数据失败: %w", err)
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", fmt.Errorf("创建AES cipher失败: %w", err)
	}

	iv := aesKey[:16]
	mode := cipher.NewCBCDecrypter(block, iv)

	mode.CryptBlocks(encryptData, encryptData)

	// 去除PKCS7填充
	padLen := int(encryptData[len(encryptData)-1])
	if padLen > 16 || padLen == 0 {
		return "", fmt.Errorf("无效的填充长度")
	}

	// 验证前16字节是否为随机字符串
	randomStr := encryptData[16:32]
	content := encryptData[32 : len(encryptData)-padLen]

	// 验证长度
	contentLen := len(content)
	if contentLen < 16 {
		return "", fmt.Errorf("消息长度太短")
	}

	// 验证消息体长度
	msgLen := int(content[0])<<24 + int(content[1])<<16 + int(content[2])<<8 + int(content[3])
	if msgLen != contentLen-4 {
		return "", fmt.Errorf("消息长度不匹配")
	}

	return string(content[4:]), nil
}

// encryptMsg 加密消息
func (c *WechatClient) encryptMsg(message string) (string, error) {
	aesKey, err := base64.StdEncoding.DecodeString(c.config.EncodingAesKey + "=")
	if err != nil {
		return "", fmt.Errorf("解码AES密钥失败: %w", err)
	}

	randomStr := generateRandomString(16)
	msgLen := len(message)
	content := make([]byte, 4+msgLen)
	content[0] = byte(msgLen >> 24)
	content[1] = byte(msgLen >> 16)
	content[2] = byte(msgLen >> 8)
	content[3] = byte(msgLen)
	copy(content[4:], []byte(message))

	plaintext := append(randomStr, content...)
	plaintext = pkcs7Pad(plaintext, 32)

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", fmt.Errorf("创建AES cipher失败: %w", err)
	}

	iv := aesKey[:16]
	mode := cipher.NewCBCEncrypter(block, iv)

	ciphertext := make([]byte, len(plaintext))
	mode.CryptBlocks(ciphertext, plaintext)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) []byte {
	random := make([]byte, length)
	for i := range random {
		random[i] = byte(time.Now().UnixNano() + int64(i))
	}
	return random
}

// pkcs7Pad PKCS7填充
func pkcs7Pad(data []byte, blockSize int) []byte {
	padLen := blockSize - len(data)%blockSize
	padding := bytes.Repeat([]byte{byte(padLen)}, padLen)
	return append(data, padding...)
}
