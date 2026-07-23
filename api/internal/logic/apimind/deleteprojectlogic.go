package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除项目
func NewDeleteProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteProjectLogic {
	return &DeleteProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteProjectLogic) DeleteProject(req *types.DelProjectReq) (resp *types.ProjectOpResp, err error) {
	if blocked, guardResp, err := rejectTemplateProjectWrite(l.ctx, l.svcCtx.Projects, req.Id); err != nil {
		return nil, err
	} else if blocked {
		return &types.ProjectOpResp{YapiResp: guardResp}, nil
	}
	code, msg, err := l.svcCtx.ProjectService.Delete(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if code == 0 {
		if err := l.svcCtx.AdvancedMocks.DeleteByProject(l.ctx, req.Id); err != nil {
			return nil, err
		}
		if err := l.svcCtx.AdvancedMockCases.DeleteByProject(l.ctx, req.Id); err != nil {
			return nil, err
		}
	}
	return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
