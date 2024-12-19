package task

import (
	"context"
	"errors"
	"github.com/spf13/cast"
	"github.com/zeromicro/go-zero/core/logx"
	"nova_task/internal/model"
	"nova_task/internal/pkg/errs"
	"nova_task/internal/svc"
	"nova_task/internal/types"
	"time"
)

// VerifyTaskResultLogic 校验任务结果逻辑
type VerifyTaskResultLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVerifyTaskResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifyTaskResultLogic {
	return &VerifyTaskResultLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VerifyTaskResultLogic) VerifyTaskResult(req *types.VerifyTaskResultReq) (*types.VerifyTaskResultResp, error) {
	uid := cast.ToStringMapInt(l.ctx.Value("data"))["id"]
	task, err := l.svcCtx.TaskModel.FindOne(l.ctx, req.ID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errs.New(errs.ErrTaskNotFound, "task not found")
		}
		return nil, errs.New(errs.ErrDatabaseOperate, err)
	}
	var taskSeq int
	if task.Type == model.TASKTYPE_DAILY_PAY {
		taskSeq = cast.ToInt(time.Now().Format("20060102"))
	}
	tp, err := l.svcCtx.TaskProgressModel.FindOneByUidTaskIdTaskSeq(l.ctx, uid, task.Id, taskSeq)
	if err != nil {
		if !errors.Is(err, model.ErrNotFound) {
			l.Errorw("find task progress error", logx.Field("err", err))
			return nil, errs.New(errs.ErrDatabaseOperate, err)
		}
		tp = &model.NhTaskProgress{
			Uid:     uid,
			TaskId:  task.Id,
			TaskSeq: taskSeq,
			Stage:   model.TASK_PROGRESS_NOT_FINISHED,
		}
	}
	if tp.Stage == model.TASK_PROGRESS_REWARDED {
		return nil, errs.New(errs.ErrTaskAlreadyReward, "task already reward")
	}
	// todo: 校验用户是否完成该任务
	switch task.Type {
	case model.TASKTYPE_BIND_TWITTER:
		tw, err := l.svcCtx.TwitterModel.FindOneByUid(l.ctx, uint(uid))
		if err != nil {
			if !errors.Is(err, model.ErrNotFound) {
				return nil, errs.New(errs.ErrDatabaseOperate, err)
			}
			return &types.VerifyTaskResultResp{Finish: false}, nil
		}
		if tw.TwitterId == "" {
			return &types.VerifyTaskResultResp{Finish: false}, nil
		}

	case model.TASKTYPE_BIND_DISCORD:
	case model.TASKTYPE_DAILY_PAY:
		if req.Params == "" {
			return &types.VerifyTaskResultResp{Finish: false}, nil
		}
	default:
	}

	tp.Stage = model.TASK_PROGRESS_WAIT_REWARD
	if tp.Id > 0 {
		err = l.svcCtx.TaskProgressModel.Update(l.ctx, tp)
	} else {
		_, err = l.svcCtx.TaskProgressModel.Insert(l.ctx, tp)
	}

	if err != nil {
		l.Errorw("update task progress error", logx.Field("err", err))
		return nil, errs.New(errs.ErrDatabaseOperate, err)
	}

	return &types.VerifyTaskResultResp{Finish: true}, nil
}
