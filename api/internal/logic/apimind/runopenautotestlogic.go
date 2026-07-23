package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RunOpenAutoTestLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// OpenAPI 运行自动化测试
func NewRunOpenAutoTestLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RunOpenAutoTestLogic {
	return &RunOpenAutoTestLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RunOpenAutoTestLogic) RunOpenAutoTest(req *types.OpenRunAutoTestReq) (resp *types.YapiResp, err error) {
	data, code, msg, err := l.svcCtx.ColService.RunAutoTest(l.ctx, req.Id, req.Token, "")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return &types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}, nil
	}

	out := okResp(data)
	return &out, nil
}
