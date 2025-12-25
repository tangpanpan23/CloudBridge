package handler

import (
	"net/http"
	"strconv"

	"cloudbridge/app/api/admin/internal/logic"
	"cloudbridge/app/api/admin/internal/svc"
	"cloudbridge/app/api/admin/internal/types"
	"cloudbridge/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetRouteRulesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetRouteRulesLogic(r.Context(), svcCtx)
		resp, err := l.GetRouteRules()
		response.Response(w, r, resp, err)
	}
}

func CreateRouteRuleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateRouteRuleReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(w, r, nil, err)
			return
		}

		l := logic.NewCreateRouteRuleLogic(r.Context(), svcCtx)
		resp, err := l.CreateRouteRule(&req)
		response.Response(w, r, resp, err)
	}
}

func UpdateRouteRuleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateRouteRuleReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(w, r, nil, err)
			return
		}

		l := logic.NewUpdateRouteRuleLogic(r.Context(), svcCtx)
		resp, err := l.UpdateRouteRule(&req)
		response.Response(w, r, resp, err)
	}
}

func DeleteRouteRuleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			response.Response(w, r, nil, err)
			return
		}

		l := logic.NewDeleteRouteRuleLogic(r.Context(), svcCtx)
		resp, err := l.DeleteRouteRule(id)
		response.Response(w, r, resp, err)
	}
}
