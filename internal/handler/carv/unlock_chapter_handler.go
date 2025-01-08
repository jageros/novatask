package carv

import (
	"net/http"
	"nova_task/internal/pkg/errs"

	"github.com/zeromicro/go-zero/rest/httpx"
	"nova_task/internal/logic/carv"
	"nova_task/internal/svc"
	"nova_task/internal/types"
)

// 游戏主线解锁第x章节
func UnlockChapterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UnlockChapterReq
		ctx := r.Context()
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(ctx, w, err)
			return
		}

		l := carv.NewUnlockChapterLogic(ctx, svcCtx)
		resp := l.UnlockChapter(&req)
		errs.WriteHttpResponse(ctx, w, resp)
	}
}
