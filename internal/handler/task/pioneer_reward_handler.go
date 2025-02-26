package task

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/task"
	"nova_task/internal/svc"
)

// 赛季奖励数据
func PioneerRewardHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := task.NewPioneerRewardLogic(r.Context(), svcCtx)
		resp, err := l.PioneerReward()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
