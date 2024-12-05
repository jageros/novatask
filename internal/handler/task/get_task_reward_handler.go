package task

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/task"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// 领取任务奖励
func GetTaskRewardHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetTaskRewardReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := task.NewGetTaskRewardLogic(r.Context(), svcCtx)
		resp, err := l.GetTaskReward(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
