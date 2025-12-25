package logic

import (
	"context"

	"cloudbridge/app/rpc/ai"
	"cloudbridge/app/rpc/ai/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckTriggerLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckTriggerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckTriggerLogic {
	return &CheckTriggerLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CheckTriggerLogic) CheckTrigger(in *ai.CheckTriggerReq) (*ai.CheckTriggerResp, error) {
	// 调用AI客户端检查触发条件
	result, err := l.svcCtx.AIClient.CheckTrigger(in.MessageContent)
	if err != nil {
		l.Errorf("检查触发条件失败: %v", err)
		return &ai.CheckTriggerResp{
			Code:    500,
			Message: "检查失败",
		}, nil
	}

	return &ai.CheckTriggerResp{
		Code:    200,
		Message: "success",
		Data: &ai.TriggerData{
			ShouldTrigger: result.ShouldTrigger,
			TriggerType:   "keyword", // 简化为关键词触发
			MatchedRule:   result.Reason,
			Priority:      1,
		},
	}, nil
}
