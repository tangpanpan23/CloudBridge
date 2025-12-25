package handler

import (
	"net/http"

	"cloudbridge/app/api/gateway/internal/logic"
	"cloudbridge/app/api/gateway/internal/svc"
	"cloudbridge/app/api/gateway/internal/types"
	"cloudbridge/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func WechatCallbackHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WechatCallbackReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(w, r, nil, err)
			return
		}

		l := logic.NewWechatCallbackLogic(r.Context(), svcCtx)
		resp, err := l.WechatCallback(&req)
		response.Response(w, r, resp, err)
	}
}

func SendToWechatHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.InternalMessageReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(w, r, nil, err)
			return
		}

		l := logic.NewSendToWechatLogic(r.Context(), svcCtx)
		resp, err := l.SendToWechat(&req)
		response.Response(w, r, resp, err)
	}
}
