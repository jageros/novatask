package job

import (
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"nova_task/internal/job/airdrop"
	"nova_task/internal/svc"
)

func BuildJobs(svcCtx *svc.ServiceContext) []service.Service {
	ss := []service.Service{
		newCorns(svcCtx),
	}
	airdropService, err := airdrop.NewAirdrop(svcCtx)
	if err != nil {
		logx.Errorw("airdrop service init error", logx.Field("err", err))
	} else {
		ss = append(ss, airdropService)
	}
	return ss
}
