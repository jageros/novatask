package stakepoint

import (
	"context"
	"nova_task/internal/pkg/errs"
	"nova_task/internal/pkg/utils"

	"nova_task/internal/svc"
	"nova_task/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStakeLogListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetStakeLogListLogic 积分质押日志列表
func NewGetStakeLogListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStakeLogListLogic {
	return &GetStakeLogListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStakeLogListLogic) GetStakeLogList(req *types.GetStakeLogListReq) (resp *types.GetStakeLogListResp, err error) {
	uid := utils.GetUidUint(l.ctx)
	ls, total, err := l.svcCtx.StakePointsLogModel.List(l.ctx, uid, req.RoleID, req.Page, req.Size)
	if err != nil {
		l.Errorw("get stake log list failed", logx.Field("err", err), logx.Field("uid", uid))
		return nil, errs.New(errs.ErrDatabaseOperate, err)
	}
	var lss []types.StakeLog
	for _, ll := range ls {
		lss = append(lss, types.StakeLog{
			Id:        ll.Id,
			RoleID:    ll.RoleId,
			LevelId:   ll.LevelId,
			Level:     ll.Level,
			Points:    ll.Points,
			Action:    ll.Action,
			CreatedAt: ll.CreatedAt.Unix(),
		})
	}
	return &types.GetStakeLogListResp{
		List:  lss,
		Total: int(total),
	}, nil
}
