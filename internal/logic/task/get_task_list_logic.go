package task

import (
	"context"
	"github.com/spf13/cast"
	"nova_task/internal/model"
	"nova_task/internal/pkg/errs"
	"time"

	"nova_task/internal/svc"
	"nova_task/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTaskListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetTaskListLogic 获取任务列表
func NewGetTaskListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskListLogic {
	return &GetTaskListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTaskListLogic) GetTaskList(uid int, req *types.GetTaskListReq) (*types.GetTaskListResp, error) {
	//uid := cast.ToStringMapInt(l.ctx.Value("data"))["id"]
	tasks, err := l.svcCtx.TaskModel.FindTasksByCommunity(l.ctx, req.CommunityId)
	if err != nil {
		l.Errorw("get task list failed", logx.Field("err", err), logx.Field("communityId", req.CommunityId))
		return nil, errs.InternalServer(errs.ErrDatabaseOperate, err)
	}

	resp := &types.GetTaskListResp{}
	for _, t := range tasks {
		taskSeq := 0
		if t.Type == model.TASKTYPE_DAILY_PAY {
			taskSeq = cast.ToInt(time.Now().Format("20060102"))
		}
		var finishState int8
		if uid > 0 {
			tp, err := l.svcCtx.TaskProgressModel.FindOneByUidTaskIdTaskSeq(l.ctx, uid, t.CommunityId, taskSeq)
			if err == nil {
				finishState = tp.Stage
			}
		}

		resp.Tasks = append(resp.Tasks, types.Task{
			Id:          t.Id,
			Title:       t.Title,
			SubTitle:    t.SubTitle,
			Description: t.Description,
			Points:      t.Points,
			ButtonText:  t.ButtonText,
			Type:        t.Type,
			Url:         t.Url,
			StartAt:     t.StartAt.Time.Format(time.DateTime),
			EndAt:       t.EndAt.Time.Format(time.DateTime),
			Status:      t.Status,
			FinishState: finishState,
		})
	}

	return resp, nil
}
