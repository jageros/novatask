package transfercastile

import (
	"context"
	"nova_task/internal/pkg/errs"
	"nova_task/internal/pkg/utils"
	"time"

	"nova_task/internal/svc"
	"nova_task/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TransferCastileToGameListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取提取castile到游戏的记录
func NewTransferCastileToGameListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TransferCastileToGameListLogic {
	return &TransferCastileToGameListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TransferCastileToGameListLogic) TransferCastileToGameList(req *types.TransferCastileToGameListReq) (resp *types.TransferCastileToGameListResp, err error) {

	uid := utils.GetUidUint(l.ctx)
	ls, count, err := l.svcCtx.CastileTokenLogModel.List(l.ctx, uid, uint64(req.RoleID), req.Page, req.Size)
	if err != nil {
		l.Errorw("get castile log list failed", logx.Field("err", err), logx.Field("uid", uid))
		return nil, errs.New(errs.ErrDatabaseOperate, err)
	}
	var lss []types.TransferCastileToGameResp
	for _, ll := range ls {
		lss = append(lss, types.TransferCastileToGameResp{
			Id:        int(ll.Id),
			RoleID:    int64(ll.RoleId),
			Amount:    int64(ll.Amount),
			Status:    int64(ll.CallbackStatus),
			CreatedAt: ll.CreatedAt.Format(time.DateTime),
		})
	}
	return &types.TransferCastileToGameListResp{
		List:  lss,
		Total: int(count),
	}, nil
}
