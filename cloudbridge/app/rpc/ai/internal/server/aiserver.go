package server

import (
	"context"

	"cloudbridge/app/rpc/ai"
	"cloudbridge/app/rpc/ai/internal/logic"
	"cloudbridge/app/rpc/ai/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type AIServer struct {
	svcCtx *svc.ServiceContext
	ai.UnimplementedAIServiceServer
}

func NewAIServer(svcCtx *svc.ServiceContext) *AIServer {
	return &AIServer{
		svcCtx: svcCtx,
	}
}

func (s *AIServer) GenerateReply(ctx context.Context, req *ai.GenerateReplyReq) (*ai.GenerateReplyResp, error) {
	l := logic.NewGenerateReplyLogic(ctx, s.svcCtx)
	return l.GenerateReply(req)
}

func (s *AIServer) CheckTrigger(ctx context.Context, req *ai.CheckTriggerReq) (*ai.CheckTriggerResp, error) {
	l := logic.NewCheckTriggerLogic(ctx, s.svcCtx)
	return l.CheckTrigger(req)
}

func (s *AIServer) TrainModel(ctx context.Context, req *ai.TrainModelReq) (*ai.TrainModelResp, error) {
	// TODO: 实现模型训练逻辑
	logx.WithContext(ctx).Infof("TrainModel called with: %+v", req)
	return &ai.TrainModelResp{
		Code:    200,
		Message: "训练功能暂未实现",
		Data: &ai.TrainResult{
			Success: false,
		},
	}, nil
}
