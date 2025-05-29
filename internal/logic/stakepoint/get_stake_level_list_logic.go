package stakepoint

import (
	"context"
	"errors"
	"github.com/shopspring/decimal"
	"github.com/spf13/cast"
	"nova_task/internal/consts"
	"nova_task/internal/model"
	"nova_task/internal/pkg/errs"
	"time"

	"nova_task/internal/svc"
	"nova_task/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStakeLevelListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetStakeLevelListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStakeLevelListLogic {
	return &GetStakeLevelListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStakeLevelListLogic) GetStakeLevelList(req *types.GetStakeLevelListReq) (*types.GetStakeLevelListResp, error) {
	resp, err := l.svcCtx.GameAction(l.ctx, req.RoleID, consts.GameActionGetHomePointsState, nil)
	if err != nil {
		l.Errorw("GetStakeLevelList", logx.Field("err", err))
		return nil, errs.New(errs.GameServerError, err)
	}
	if !cast.ToBool(resp.(map[string]any)["data"]) {
		l.Debugw("getStakeHomePointsState", logx.Field("role", req.RoleID), logx.Field("resp", resp))
		return &types.GetStakeLevelListResp{
			State: 0,
		}, nil
	}
	lvs, err := l.svcCtx.StakePointConfigModel.All(l.ctx)
	if err != nil {
		l.Errorw("GetStakeLevelList", logx.Field("err", err))
		return nil, errs.New(errs.ErrDatabaseOperate, err)
	}
	var ls []types.PointStakeLevel
	for _, lv := range lvs {
		ls = append(ls, types.PointStakeLevel{
			Id:        int(lv.Id),
			Title:     lv.Title,
			ElfName:   lv.ElfName,
			Rate:      lv.Rate.InexactFloat64(),
			Level:     int(lv.Level),
			Points:    int(lv.Points),
			Days:      lv.Days.InexactFloat64(),
			RenewDays: lv.RenewDays.InexactFloat64(),
		})
	}
	stake, err := l.svcCtx.StakePointsModel.FindCurrentLevel(l.ctx, req.RoleID)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		l.Errorw("GetStakeLevelList", logx.Field("err", err), logx.Field("role_id", req.RoleID))
		return nil, errs.New(errs.ErrDatabaseOperate, err)
	}
	var staking *types.StakeLevel
	var hasRenew bool
	if stake != nil {
		var (
			title     string
			level     int
			points    int
			days      float64
			renewDays float64
			canRenew  bool
			elfName   string
		)
		for _, lv := range lvs {
			if lv.Id == stake.LevelId {
				title = lv.Title
				level = int(lv.Level)
				points = int(lv.Points)
				elfName = lv.ElfName
				days = lv.Days.InexactFloat64()
				renewDays = lv.RenewDays.InexactFloat64()
				canRenew = stake.EndTime.Sub(time.Now()) <= time.Duration(lv.RenewDays.Mul(decimal.NewFromInt(int64(time.Hour*24))).IntPart()) && stake.Status == model.PointsStakeStatusStaking
				break
			}
		}
		hasRenew = stake.Status == model.PointsStakeStatusRenew

		staking = &types.StakeLevel{
			Id:        int(stake.LevelId),
			Title:     title,
			Level:     level,
			Points:    points,
			ElfName:   elfName,
			Days:      days,
			RenewDays: renewDays,
			StartTime: stake.StartTime.Unix(),
			EndTime:   stake.EndTime.Unix(),
			CanRenew:  canRenew,
		}
	}
	var renewLevel *types.StakeLevel
	if hasRenew {
		stk, err := l.svcCtx.StakePointsModel.FindRenewLevel(l.ctx, req.RoleID)
		if err != nil && !errors.Is(err, model.ErrNotFound) {
			l.Errorw("GetStakeLevelList", logx.Field("err", err), logx.Field("role_id", req.RoleID))
			return nil, errs.New(errs.ErrDatabaseOperate, err)
		}

		if stk != nil {
			var (
				title     string
				level     int
				points    int
				days      float64
				renewDays float64
				elfName   string
			)
			for _, lv := range lvs {
				if lv.Id == stk.LevelId {
					title = lv.Title
					level = int(lv.Level)
					elfName = lv.ElfName
					points = int(lv.Points)
					days = lv.Days.InexactFloat64()
					renewDays = lv.RenewDays.InexactFloat64()
					break
				}
			}
			renewLevel = &types.StakeLevel{
				Id:        int(stk.LevelId),
				Title:     title,
				Level:     level,
				ElfName:   elfName,
				Points:    points,
				Days:      days,
				RenewDays: renewDays,
				StartTime: stk.StartTime.Unix(),
				EndTime:   stk.EndTime.Unix(),
				CanRenew:  false,
			}
		}
	}
	return &types.GetStakeLevelListResp{
		State:      1,
		Staking:    staking,
		RenewLevel: renewLevel,
		Levels:     ls,
	}, nil
}
