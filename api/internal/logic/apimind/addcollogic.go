package apimind

import (
	"context"
	"strings"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddColLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建集合
func NewAddColLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddColLogic {
	return &AddColLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddColLogic) AddCol(req *types.AddColReq) (resp *types.YapiResp, err error) {
	projectID := parseFlexibleInt64(req.ProjectId)
	if projectID <= 0 || strings.TrimSpace(req.Name) == "" {
		return &types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}, nil
	}

	now := time.Now().Unix()
	col := &domain.InterfaceCollection{
		Name:      strings.TrimSpace(req.Name),
		ProjectID: projectID,
		Desc:      req.Desc,
		AddTime:   now,
		UpTime:    now,
	}
	if err := l.svcCtx.Collections.Create(l.ctx, col); err != nil {
		return nil, err
	}

	out := okResp(colLite(*col))
	return &out, nil
}
