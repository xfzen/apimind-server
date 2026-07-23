package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取分组信息
func NewGetGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupLogic {
	return &GetGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetGroupLogic) GetGroup(req *types.GroupGetReq) (resp *types.GroupGetResp, err error) {
	group, code, msg, err := l.svcCtx.GroupService.Get(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return &types.GroupGetResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
	}
	data := groupInfo(group)
	if data.Typ == "private" {
		data.GroupName = "个人空间"
	}
	return &types.GroupGetResp{
		YapiResp: okResp(data),
		Data:     data,
	}, nil
}
