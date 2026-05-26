package apimind

import (
	"context"
	"fmt"
	"strings"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CopyProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 复制项目
func NewCopyProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CopyProjectLogic {
	return &CopyProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CopyProjectLogic) CopyProject(req *types.CopyProjectReq) (resp *types.CopyProjectResp, err error) {
	project, err := l.svcCtx.Projects.Get(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return &types.CopyProjectResp{YapiResp: types.YapiResp{Errcode: 404, Errmsg: "项目不存在", Data: nil}}, nil
	}
	if strings.TrimSpace(project.Kind) == "template" {
		return &types.CopyProjectResp{YapiResp: templateGuardResp()}, nil
	}
	now := time.Now().Unix()
	project.ID = 0
	project.Name = fmt.Sprintf("%s Copy", project.Name)
	project.AddTime = now
	project.UpTime = now
	if err := l.svcCtx.Projects.Create(l.ctx, project); err != nil {
		return nil, err
	}
	return &types.CopyProjectResp{YapiResp: okResp(projectDetail(project))}, nil
}
