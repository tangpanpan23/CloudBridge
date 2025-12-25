package response

import (
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Response 统一响应格式
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Response 统一响应处理
func Response(w http.ResponseWriter, r *http.Request, resp interface{}, err error) {
	if err != nil {
		logx.WithContext(r.Context()).Errorf("API error: %v", err)
		httpx.Error(w, err)
		return
	}

	httpx.OkJson(w, resp)
}
