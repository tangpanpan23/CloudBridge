package logic

import (
	"context"

	"cloudbridge/app/api/admin/internal/svc"
	"cloudbridge/app/api/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRouteRulesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRouteRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRouteRulesLogic {
	return &GetRouteRulesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetRouteRulesLogic) GetRouteRules() (resp *types.RouteRuleListResp, err error) {
	// 获取所有启用的路由规则
	rules, err := l.svcCtx.RouteRuleModel.FindEnabledRules(l.ctx)
	if err != nil {
		return nil, err
	}

	// 转换为响应格式
	ruleInfos := make([]types.RouteRuleInfo, 0, len(rules))
	for _, rule := range rules {
		ruleInfos = append(ruleInfos, types.RouteRuleInfo{
			Id:          rule.Id,
			RuleName:    rule.RuleName,
			Priority:    rule.Priority,
			Conditions:  rule.Conditions,
			Actions:     rule.Actions,
			Status:      rule.Status,
			CreatedAt:   rule.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   rule.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &types.RouteRuleListResp{
		Code:    200,
		Message: "success",
		Data: types.RouteRuleData{
			List:     ruleInfos,
			Total:    int64(len(ruleInfos)),
			PageSize: int64(len(ruleInfos)),
			Page:     1,
		},
	}, nil
}
