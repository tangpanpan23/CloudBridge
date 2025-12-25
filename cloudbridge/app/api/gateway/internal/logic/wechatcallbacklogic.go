package logic

import (
	"context"
	"encoding/xml"
	"fmt"
	"time"

	"cloudbridge/app/api/gateway/internal/svc"
	"cloudbridge/app/api/gateway/internal/types"
	"cloudbridge/app/model"
	"cloudbridge/app/rpc/ai"
	"cloudbridge/app/rpc/im"
	"cloudbridge/common/ctxdata"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type WechatCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWechatCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WechatCallbackLogic {
	return &WechatCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WechatCallbackLogic) WechatCallback(req *types.WechatCallbackReq) (resp *types.WechatCallbackResp, err error) {
	// 处理URL验证
	if req.Echostr != "" {
		result, err := l.svcCtx.WechatClient.VerifyCallback(l.ctx, req.MsgSignature, req.Timestamp, req.Nonce, req.Echostr)
		if err != nil {
			return nil, err
		}
		return &types.WechatCallbackResp{Content: result}, nil
	}

	// 解密消息
	decryptedMsg, err := l.svcCtx.WechatClient.DecryptMessage(l.ctx, req.MsgSignature, req.Timestamp, req.Nonce, req.MsgEncrypt)
	if err != nil {
		return nil, fmt.Errorf("解密消息失败: %w", err)
	}

	// 解析XML消息
	var wechatMsg types.WechatMessage
	if err := xml.Unmarshal([]byte(decryptedMsg), &wechatMsg); err != nil {
		return nil, fmt.Errorf("解析XML消息失败: %w", err)
	}

	// 处理消息
	if err := l.processMessage(&wechatMsg); err != nil {
		l.Errorf("处理消息失败: %v", err)
		return nil, err
	}

	return &types.WechatCallbackResp{Content: "success"}, nil
}

func (l *WechatCallbackLogic) processMessage(msg *types.WechatMessage) error {
	// 生成全局消息ID
	messageId := uuid.New().String()

	// 创建消息记录
	message := &model.ImMessage{
		MessageId:    messageId,
		Direction:    "in",
		MsgType:      msg.MsgType,
		Content:      msg.Content,
		SenderId:     msg.FromUserName,
		SenderType:   "customer",
		SenderName:   msg.FromUserName, // 临时使用，从微信获取真实姓名
		Status:       "sent",
		WechatMsgId:  fmt.Sprintf("%d", msg.MsgId),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 根据消息类型设置内容
	switch msg.MsgType {
	case "text":
		message.Content = msg.Content
	case "image":
		message.Content = fmt.Sprintf("[图片] %s", msg.PicUrl)
		message.AttachmentUrl = msg.PicUrl
	case "voice":
		message.Content = "[语音消息]"
		message.AttachmentUrl = msg.MediaId
	case "video":
		message.Content = "[视频消息]"
		message.AttachmentUrl = msg.MediaId
	case "location":
		message.Content = fmt.Sprintf("[位置] %s", msg.Label)
	case "link":
		message.Content = fmt.Sprintf("[链接] %s - %s", msg.Title, msg.Url)
	case "event":
		return l.processEvent(msg)
	}

	// 消息路由
	return l.routeMessage(msg, message)
}

func (l *WechatCallbackLogic) routeMessage(wechatMsg *types.WechatMessage, message *model.ImMessage) error {
	// 查找或创建会话
	conversation, err := l.findOrCreateConversation(wechatMsg.FromUserName)
	if err != nil {
		return fmt.Errorf("查找或创建会话失败: %w", err)
	}

	message.ConversationId = conversation.ConversationId

	// 保存消息
	if _, err := l.svcCtx.MessageModel.Insert(l.ctx, message); err != nil {
		return fmt.Errorf("保存消息失败: %w", err)
	}

	// 检查是否符合数字人触发规则
	if l.shouldTriggerAI(message.Content) {
		return l.routeToAI(conversation, message)
	}

	// 路由到人工客服
	return l.routeToHuman(conversation, message)
}

func (l *WechatCallbackLogic) findOrCreateConversation(customerId string) (*model.ImConversation, error) {
	// 查找现有活跃会话
	conversations, err := l.svcCtx.ConversationModel.FindByCustomerId(l.ctx, customerId, 1, 10)
	if err != nil {
		return nil, err
	}

	// 查找活跃会话
	for _, conv := range conversations.List {
		if conv.Status == "active" {
			return conv, nil
		}
	}

	// 创建新会话
	conversationId := uuid.New().String()
	conversation := &model.ImConversation{
		ConversationId: conversationId,
		CustomerId:     customerId,
		CustomerName:   customerId, // 临时使用，后续可从微信用户信息获取
		Channel:        "wechat",
		Status:         "active",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		LastMessageAt:  time.Now(),
	}

	if _, err := l.svcCtx.ConversationModel.Insert(l.ctx, conversation); err != nil {
		return nil, err
	}

	return conversation, nil
}

func (l *WechatCallbackLogic) shouldTriggerAI(content string) bool {
	// 调用AI服务检查是否应该触发
	req := &ai.CheckTriggerReq{
		MessageContent: content,
	}

	resp, err := l.svcCtx.AIClient.CheckTrigger(l.ctx, req)
	if err != nil {
		l.Errorf("检查AI触发失败: %v", err)
		return false
	}

	return resp.Data.ShouldTrigger
}

func (l *WechatCallbackLogic) routeToAI(conversation *model.ImConversation, message *model.ImMessage) error {
	// 调用AI服务生成回复
	req := &ai.GenerateReplyReq{
		ConversationId: conversation.ConversationId,
		CustomerId:     conversation.CustomerId,
		MessageContent: message.Content,
		History:        []string{}, // TODO: 获取历史消息
	}

	resp, err := l.svcCtx.AIClient.GenerateReply(l.ctx, req)
	if err != nil {
		l.Errorf("AI生成回复失败: %v", err)
		return l.routeToHuman(conversation, message) // 降级到人工
	}

	// 发送AI回复到企业微信
	if err := l.sendToWechat(conversation.CustomerId, resp.Data.ReplyContent); err != nil {
		return fmt.Errorf("发送AI回复失败: %w", err)
	}

	// 保存AI回复消息
	aiMessage := &model.ImMessage{
		MessageId:      uuid.New().String(),
		ConversationId: conversation.ConversationId,
		Direction:      "out",
		MsgType:        "text",
		Content:        resp.Data.ReplyContent,
		SenderId:       "ai",
		SenderType:     "ai",
		SenderName:     "数字人助理",
		Status:         "sent",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if _, err := l.svcCtx.MessageModel.Insert(l.ctx, aiMessage); err != nil {
		l.Errorf("保存AI回复消息失败: %v", err)
	}

	return nil
}

func (l *WechatCallbackLogic) routeToHuman(conversation *model.ImConversation, message *model.ImMessage) error {
	// 调用IM服务创建会话并转发消息
	req := &im.SendMessageReq{
		ConversationId: conversation.ConversationId,
		FromUserId:     message.SenderId,
		FromUserType:   "customer",
		ToUserId:       conversation.EmployeeId,
		Content:        message.Content,
		MsgType:        message.MsgType,
	}

	_, err := l.svcCtx.IMClient.SendMessage(l.ctx, req)
	if err != nil {
		return fmt.Errorf("转发消息到IM失败: %w", err)
	}

	return nil
}

func (l *WechatCallbackLogic) sendToWechat(toUser, content string) error {
	// 获取访问令牌 (实际应该缓存)
	accessToken, err := l.svcCtx.WechatClient.GetAccessToken(l.ctx)
	if err != nil {
		return fmt.Errorf("获取访问令牌失败: %w", err)
	}

	// 发送消息
	return l.svcCtx.WechatClient.SendMessage(l.ctx, accessToken, toUser, content)
}

func (l *WechatCallbackLogic) processEvent(msg *types.WechatMessage) error {
	// 处理事件消息，如关注、取消关注等
	switch msg.Event {
	case "subscribe":
		l.Infof("用户关注: %s", msg.FromUserName)
	case "unsubscribe":
		l.Infof("用户取消关注: %s", msg.FromUserName)
	}
	return nil
}
