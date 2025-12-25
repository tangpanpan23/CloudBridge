package logic

import (
	"context"
	"fmt"
	"time"

	"cloudbridge/app/model"
	"cloudbridge/app/rpc/im"
	"cloudbridge/app/rpc/im/internal/svc"
	"cloudbridge/third/yunxin"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type SendMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendMessageLogic {
	return &SendMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendMessageLogic) SendMessage(in *im.SendMessageReq) (*im.SendMessageResp, error) {
	messageId := uuid.New().String()

	// 保存消息到数据库
	message := &model.ImMessage{
		MessageId:      messageId,
		ConversationId: in.ConversationId,
		Direction:      "out", // 从内部发送出去
		MsgType:        in.MsgType,
		Content:        in.Content,
		SenderId:       in.FromUserId,
		SenderType:     in.FromUserType,
		ReceiverId:     in.ToUserId,
		ReceiverType:   in.ToUserType,
		Status:         "sent",
		AttachmentUrl:  in.AttachmentUrl,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if _, err := l.svcCtx.MessageModel.Insert(l.ctx, message); err != nil {
		l.Errorf("保存消息失败: %v", err)
		return nil, fmt.Errorf("保存消息失败: %w", err)
	}

	// 根据接收者类型发送消息
	var err error
	switch in.ToUserType {
	case "customer":
		// 发送到企业微信
		err = l.sendToWechat(in.ToUserId, in.Content)
	case "employee":
		// 发送到云信IM
		err = l.sendToYunXin(in.ToUserId, in.Content, in.MsgType)
	default:
		return nil, fmt.Errorf("不支持的接收者类型: %s", in.ToUserType)
	}

	if err != nil {
		// 更新消息状态为失败
		message.Status = "failed"
		if updateErr := l.svcCtx.MessageModel.Update(l.ctx, message); updateErr != nil {
			l.Errorf("更新消息状态失败: %v", updateErr)
		}
		return nil, err
	}

	// 更新消息状态为已送达
	message.Status = "delivered"
	if err := l.svcCtx.MessageModel.Update(l.ctx, message); err != nil {
		l.Errorf("更新消息状态失败: %v", err)
	}

	return &im.SendMessageResp{
		Code: 200,
		Message: "success",
		Data: &im.MessageData{
			MessageId: messageId,
			ConversationId: in.ConversationId,
			Timestamp: time.Now().Unix(),
			Status: "sent",
		},
	}, nil
}

// sendToWechat 发送消息到企业微信
func (l *SendMessageLogic) sendToWechat(toUser, content string) error {
	// 获取访问令牌 (实际应该缓存)
	accessToken, err := l.svcCtx.WechatClient.GetAccessToken(l.ctx)
	if err != nil {
		return fmt.Errorf("获取访问令牌失败: %w", err)
	}

	return l.svcCtx.WechatClient.SendMessage(l.ctx, accessToken, toUser, content)
}

// sendToYunXin 发送消息到云信IM
func (l *SendMessageLogic) sendToYunXin(toUser, content, msgType string) error {
	// 构建消息体
	body := map[string]interface{}{
		"msg": content,
	}

	// 根据消息类型调整消息体
	switch msgType {
	case "image":
		body["type"] = "img"
	case "file":
		body["type"] = "file"
	case "voice":
		body["type"] = "audio"
	default:
		body["type"] = "txt"
	}

	req := &yunxin.SendMessageReq{
		FromAccid: "system", // 系统发送
		Ope:       0,        // 点对点消息
		ToAccid:   toUser,
		Type:      msgType,
		Body:      body,
	}

	resp, err := l.svcCtx.YunXinClient.SendMessage(l.ctx, req)
	if err != nil {
		return fmt.Errorf("发送云信消息失败: %w", err)
	}

	if resp.Code != 200 {
		return fmt.Errorf("云信API错误 [%d]: %s", resp.Code, resp.Msg)
	}

	return nil
}
