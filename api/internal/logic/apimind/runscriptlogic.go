package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RunScriptLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 运行断言脚本
func NewRunScriptLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RunScriptLogic {
	return &RunScriptLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RunScriptLogic) RunScript(req *types.RunScriptReq) (resp *types.YapiResp, err error) {
	data, err := l.svcCtx.ColService.RunScript(l.ctx, req.Response, req.Records, req.Script, req.Params, req.ColId, req.InterfaceId)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}
	out := okResp(data)
	return &out, nil
}
