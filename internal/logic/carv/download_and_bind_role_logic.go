package carv

import (
	"context"
	"errors"
	"nova_task/internal/consts"
	"nova_task/internal/model"
	"nova_task/internal/pkg/errs"
	"nova_task/internal/svc"
	"nova_task/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DownloadAndBindRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 下载并绑定Castile游戏角色
func NewDownloadAndBindRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DownloadAndBindRoleLogic {
	return &DownloadAndBindRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DownloadAndBindRoleLogic) DownloadAndBindRole(req *types.EmailKey) *types.CarvResult {
	uid, errResult := l.svcCtx.GetUidByEmail(l.ctx, req.Email)
	if errResult != nil {
		return errResult
	}

	pb, err := l.svcCtx.PromoteBindModel.FindOneByInvitedUid(l.ctx, uid)
	if err != nil {
		if !errors.Is(err, model.ErrNotFound) {
			return &types.CarvResult{Error: &types.Error{
				Code:    int(errs.ErrDatabaseOperate),
				Message: "system error",
			}}
		}
		return &types.CarvResult{Result: &types.Result{
			IsValid: false,
		}}
	}

	shareId := l.svcCtx.ConfigModel.GetInviterId(l.ctx, consts.CarvIoInviterId)
	if pb.ShareUid != shareId || pb.IsCreateRole == 0 {
		return &types.CarvResult{
			Result: &types.Result{IsValid: false},
		}
	}

	return &types.CarvResult{
		Result: &types.Result{IsValid: true},
	}
}
