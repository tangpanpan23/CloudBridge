package handler

import (
	"net/http"

	"cloudbridge/app/api/gateway/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, ctx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{},
			[]rest.Route{
				{
					Method:  http.MethodPost,
					Path:    "/wechat/callback",
					Handler: WechatCallbackHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/internal/send",
					Handler: SendToWechatHandler(ctx),
				},
			}...,
		),
	)
}
