package logic

import (
	"context"

	"cloudbridge/app/api/admin/internal/svc"
	"cloudbridge/app/api/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteRouteRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteRouteRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRouteRuleLogic {
	return &DeleteRouteRuleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteRouteRuleLogic) DeleteRouteRule(id int64) (resp *types.CommonResp, err error) {
	err = l.svcCtx.RouteRuleModel.Delete(l.ctx, uint64(id))
	if err != nil {
		return nil, err
	}

	return &types.CommonResp{
		Code:    200,
		Message: "删除成功",
	}, nil
}
