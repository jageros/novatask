package stakepoint

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/stakepoint"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// 获取质押档位列表
func GetStakeLevelListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetStakeLevelListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := stakepoint.NewGetStakeLevelListLogic(r.Context(), svcCtx)
		resp, err := l.GetStakeLevelList(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
