package transfercastile

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/transfercastile"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// 获取提取castile到游戏的记录
func TransferCastileToGameListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.TransferCastileToGameListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := transfercastile.NewTransferCastileToGameListLogic(r.Context(), svcCtx)
		resp, err := l.TransferCastileToGameList(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
