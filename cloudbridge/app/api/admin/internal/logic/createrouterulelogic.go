package logic

import (
	"context"

	"cloudbridge/app/api/admin/internal/svc"
	"cloudbridge/app/api/admin/internal/types"
	"cloudbridge/app/model"
	"cloudbridge/common/ctxdata"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type CreateRouteRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateRouteRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRouteRuleLogic {
	return &CreateRouteRuleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateRouteRuleLogic) CreateRouteRule(req *types.CreateRouteRuleReq) (resp *types.CommonResp, err error) {
	// 获取当前用户ID (假设从JWT中获取)
	userId := ctxdata.GetUserIdFromCtx(l.ctx)

	rule := &model.CfgRouteRule{
		RuleName:   req.RuleName,
		Priority:   req.Priority,
		Conditions: req.Conditions,
		Actions:    req.Actions,
		Status:     "enabled",
		CreatedBy:  userId,
		UpdatedBy:  userId,
	}

	_, err = l.svcCtx.RouteRuleModel.Insert(l.ctx, rule)
	if err != nil {
		return nil, err
	}

	return &types.CommonResp{
		Code:    200,
		Message: "创建成功",
	}, nil
}
