package admin

import (
	"net/http"
	"nova_task/internal/pkg/errs"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/admin"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// GameAction
func GameActionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GameActionReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := admin.NewGameActionLogic(r.Context(), svcCtx)
		resp, err := l.GameAction(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			errs.WriteHttpResponse(r.Context(), w, resp)
		}
	}
}
