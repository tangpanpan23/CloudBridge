package server

import (
	"context"

	"cloudbridge/app/rpc/im"
	"cloudbridge/app/rpc/im/internal/logic"
	"cloudbridge/app/rpc/im/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type IMServer struct {
	svcCtx *svc.ServiceContext
	im.UnimplementedIMServiceServer
}

func NewIMServer(svcCtx *svc.ServiceContext) *IMServer {
	return &IMServer{
		svcCtx: svcCtx,
	}
}

func (s *IMServer) SendMessage(ctx context.Context, req *im.SendMessageReq) (*im.SendMessageResp, error) {
	l := logic.NewSendMessageLogic(ctx, s.svcCtx)
	return l.SendMessage(req)
}

func (s *IMServer) CreateConversation(ctx context.Context, req *im.CreateConversationReq) (*im.CreateConversationResp, error) {
	l := logic.NewCreateConversationLogic(ctx, s.svcCtx)
	return l.CreateConversation(req)
}

func (s *IMServer) CloseConversation(ctx context.Context, req *im.CloseConversationReq) (*im.CloseConversationResp, error) {
	// TODO: 实现关闭会话逻辑
	logx.WithContext(ctx).Infof("CloseConversation called with: %+v", req)
	return &im.CloseConversationResp{
		Code:    200,
		Message: "success",
	}, nil
}

func (s *IMServer) TransferConversation(ctx context.Context, req *im.TransferConversationReq) (*im.TransferConversationResp, error) {
	// TODO: 实现转接会话逻辑
	logx.WithContext(ctx).Infof("TransferConversation called with: %+v", req)
	return &im.TransferConversationResp{
		Code:    200,
		Message: "success",
	}, nil
}

func (s *IMServer) GetConversationMessages(ctx context.Context, req *im.GetConversationMessagesReq) (*im.GetConversationMessagesResp, error) {
	// TODO: 实现获取会话消息逻辑
	logx.WithContext(ctx).Infof("GetConversationMessages called with: %+v", req)
	return &im.GetConversationMessagesResp{
		Code:    200,
		Message: "success",
		Data: &im.MessagesData{
			Messages: []*im.MessageInfo{},
			Total:    0,
		},
	}, nil
}
