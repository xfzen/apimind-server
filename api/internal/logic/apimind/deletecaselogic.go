package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除用例
func NewDeleteCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCaseLogic {
	return &DeleteCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCaseLogic) DeleteCase(req *types.DelCaseReq) (resp *types.YapiResp, err error) {
	if req.Caseid <= 0 {
		return &types.YapiResp{Errcode: 400, Errmsg: "caseid不能为空", Data: nil}, nil
	}
	if err := l.svcCtx.Cases.SoftDelete(l.ctx, req.Caseid); err != nil {
		return nil, err
	}

	out := okResp(true)
	return &out, nil
}
