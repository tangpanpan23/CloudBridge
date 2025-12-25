package logic

import (
	"context"
	"fmt"
	"time"

	"cloudbridge/app/api/gateway/internal/svc"
	"cloudbridge/app/api/gateway/internal/types"
	"cloudbridge/app/model"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type SendToWechatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendToWechatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendToWechatLogic {
	return &SendToWechatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendToWechatLogic) SendToWechat(req *types.InternalMessageReq) (resp *types.CommonResp, err error) {
	// 查找会话
	conversation, err := l.svcCtx.ConversationModel.FindByConversationId(l.ctx, req.ConversationId)
	if err != nil {
		return nil, fmt.Errorf("查找会话失败: %w", err)
	}

	// 发送消息到企业微信
	if err := l.sendMessageToWechat(conversation.CustomerId, req.Content); err != nil {
		return nil, fmt.Errorf("发送消息失败: %w", err)
	}

	// 保存消息记录
	message := &model.ImMessage{
		MessageId:      generateMessageId(),
		ConversationId: req.ConversationId,
		Direction:      "out",
		MsgType:        req.MsgType,
		Content:        req.Content,
		SenderId:       req.FromUserId,
		SenderType:     "employee",
		SenderName:     req.FromUserId, // TODO: 从员工信息获取姓名
		ReceiverId:     conversation.CustomerId,
		ReceiverType:   "customer",
		Status:         "sent",
		AttachmentUrl:  req.AttachmentUrl,
	}

	if _, err := l.svcCtx.MessageModel.Insert(l.ctx, message); err != nil {
		l.Errorf("保存消息记录失败: %v", err)
		// 不返回错误，因为消息已经发送成功
	}

	// 更新会话最后消息时间
	conversation.LastMessageAt = time.Now()
	if err := l.svcCtx.ConversationModel.Update(l.ctx, conversation); err != nil {
		l.Errorf("更新会话失败: %v", err)
	}

	return &types.CommonResp{
		Code:    200,
		Message: "发送成功",
	}, nil
}

// generateMessageId 生成消息ID
func generateMessageId() string {
	return uuid.New().String()
}

func (l *SendToWechatLogic) sendMessageToWechat(toUser, content string) error {
	// 获取访问令牌 (实际应该缓存)
	accessToken, err := l.svcCtx.WechatClient.GetAccessToken(l.ctx)
	if err != nil {
		return fmt.Errorf("获取访问令牌失败: %w", err)
	}

	// 发送消息
	return l.svcCtx.WechatClient.SendMessage(l.ctx, accessToken, toUser, content)
}
