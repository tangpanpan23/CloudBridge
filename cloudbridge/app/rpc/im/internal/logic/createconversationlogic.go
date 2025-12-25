package logic

import (
	"context"
	"fmt"
	"time"

	"cloudbridge/app/model"
	"cloudbridge/app/rpc/im"
	"cloudbridge/app/rpc/im/internal/svc"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type CreateConversationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateConversationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateConversationLogic {
	return &CreateConversationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateConversationLogic) CreateConversation(in *im.CreateConversationReq) (*im.CreateConversationResp, error) {
	conversationId := uuid.New().String()

	// 检查是否已存在活跃会话
	conversations, err := l.svcCtx.ConversationModel.FindByCustomerId(l.ctx, in.CustomerId, 1, 10)
	if err != nil {
		return nil, fmt.Errorf("查询会话失败: %w", err)
	}

	// 查找活跃会话
	for _, conv := range conversations {
		if conv.Status == "active" {
			return &im.CreateConversationResp{
				Code:    200,
				Message: "会话已存在",
				Data: &im.ConversationData{
					ConversationId: conv.ConversationId,
					Status:         conv.Status,
					CreatedAt:      conv.CreatedAt.Unix(),
				},
			}, nil
		}
	}

	// 创建新会话
	conversation := &model.ImConversation{
		ConversationId: conversationId,
		CustomerId:     in.CustomerId,
		CustomerName:   in.CustomerName,
		EmployeeId:     in.EmployeeId,
		Channel:        in.Channel,
		Status:         "active",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		LastMessageAt:  time.Now(),
	}

	if _, err := l.svcCtx.ConversationModel.Insert(l.ctx, conversation); err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	return &im.CreateConversationResp{
		Code:    200,
		Message: "success",
		Data: &im.ConversationData{
			ConversationId: conversationId,
			Status:         "active",
			CreatedAt:      time.Now().Unix(),
		},
	}, nil
}
