// Package response 机器面统一信封：{code,msg,result}，与其它业务仓一致。
package response

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type envelope struct {
	Code   int    `json:"code"`
	Msg    string `json:"msg"`
	Result any    `json:"result,omitempty"`
}

// Response 写 go-zero 信封：err 非 nil 时 code=1，HTTP 仍为 200。
func Response(r *http.Request, w http.ResponseWriter, result any, err error) {
	out := envelope{Result: result}
	if err != nil {
		out.Code = 1
		out.Msg = err.Error()
	}
	httpx.WriteJsonCtx(r.Context(), w, http.StatusOK, out)
}
