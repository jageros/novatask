package task

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/task"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// 取消质押NFT
func UnStakeNftHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UnStakeNftReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := task.NewUnStakeNftLogic(r.Context(), svcCtx)
		err := l.UnStakeNft(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
