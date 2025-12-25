package handler

import (
	"net/http"

	"cloudbridge/app/api/admin/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, ctx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{},
			[]rest.Route{
				{
					Method:  http.MethodGet,
					Path:    "/route/rules",
					Handler: GetRouteRulesHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/route/rule",
					Handler: CreateRouteRuleHandler(ctx),
				},
				{
					Method:  http.MethodPut,
					Path:    "/route/rule",
					Handler: UpdateRouteRuleHandler(ctx),
				},
				{
					Method:  http.MethodDelete,
					Path:    "/route/rule",
					Handler: DeleteRouteRuleHandler(ctx),
				},
			}...,
		),
	)
}
