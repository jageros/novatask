package carv

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/carv"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// 下载并绑定Castile游戏角色
func DownloadAndBindRoleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EmailKey
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := carv.NewDownloadAndBindRoleLogic(r.Context(), svcCtx)
		resp, err := l.DownloadAndBindRole(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
