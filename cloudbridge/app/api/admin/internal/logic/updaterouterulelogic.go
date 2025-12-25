package logic

import (
	"context"

	"cloudbridge/app/api/admin/internal/svc"
	"cloudbridge/app/api/admin/internal/types"
	"cloudbridge/app/model"
	"cloudbridge/common/ctxdata"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateRouteRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateRouteRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRouteRuleLogic {
	return &UpdateRouteRuleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateRouteRuleLogic) UpdateRouteRule(req *types.UpdateRouteRuleReq) (resp *types.CommonResp, err error) {
	rule := &model.CfgRouteRule{
		Id:         req.Id,
		RuleName:   req.RuleName,
		Priority:   req.Priority,
		Conditions: req.Conditions,
		Actions:    req.Actions,
		Status:     req.Status,
		UpdatedBy:  ctxdata.GetUserIdFromCtx(l.ctx),
	}

	err = l.svcCtx.RouteRuleModel.Update(l.ctx, rule)
	if err != nil {
		return nil, err
	}

	return &types.CommonResp{
		Code:    200,
		Message: "更新成功",
	}, nil
}
