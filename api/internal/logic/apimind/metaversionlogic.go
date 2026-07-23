package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/buildinfo"

	"github.com/zeromicro/go-zero/core/logx"
)

type MetaVersionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 公开构建版本元数据
func NewMetaVersionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MetaVersionLogic {
	return &MetaVersionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MetaVersionLogic) MetaVersion() (resp *types.MetaVersionResp, err error) {
	info := buildinfo.Current()
	return &types.MetaVersionResp{
		Errcode: 0,
		Errmsg:  "成功！",
		Data: types.MetaVersionData{
			Version:   info.Version,
			Commit:    info.Commit,
			BuildTime: info.BuildTime,
		},
	}, nil
}
