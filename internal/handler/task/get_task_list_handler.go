package task

import (
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
	"nova_task/internal/logic/task"
	"nova_task/internal/pkg/encrypt/jwt"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// GetTaskListHandler 获取任务列表
func GetTaskListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetTaskListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		uid, _ := jwt.ParseUid(r, svcCtx.Config.Auth.AccessSecret)

		l := task.NewGetTaskListLogic(r.Context(), svcCtx)
		resp, err := l.GetTaskList(uid, &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
