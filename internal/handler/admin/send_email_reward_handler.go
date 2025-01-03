package admin

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/admin"
	"nova_task/internal/svc"
)

// 执行发放奖励操作
func SendEmailRewardHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := admin.NewSendEmailRewardLogic(r.Context(), svcCtx)
		err := l.SendEmailReward()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
