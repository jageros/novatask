package task

import (
	"context"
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

func (l *GetTaskListLogic) GetTaskList(req *types.GetTaskListReq) (*types.GetTaskListResp, error) {
	tasks, err := l.svcCtx.TaskModel.FindTasksByCommunity(l.ctx, req.CommunityId)
	if err != nil {
		l.Errorw("get task list failed", logx.Field("err", err), logx.Field("communityId", req.CommunityId))
		return nil, errs.InternalServer(errs.ErrDatabaseOperate, err)
	}

	resp := &types.GetTaskListResp{}
	for _, t := range tasks {
		resp.Tasks = append(resp.Tasks, types.Task{
			Id:          t.Id,
			Title:       t.Title,
			SubTitle:    t.SubTitle,
			Description: t.Description,
			Points:      t.Points,
			ButtonText:  t.ButtonText,
			Type:        t.Type,
			StartAt:     t.StartAt.Time.Format(time.DateTime),
			EndAt:       t.EndAt.Time.Format(time.DateTime),
			Status:      t.Status,
		})
	}

	return resp, nil
}
