package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MetaCapabilitiesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 公开能力元数据
func NewMetaCapabilitiesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MetaCapabilitiesLogic {
	return &MetaCapabilitiesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MetaCapabilitiesLogic) MetaCapabilities() (resp *types.MetaCapabilitiesResp, err error) {
	enterpriseAdminURL := ""
	enterpriseAuthStartPath := ""
	if l.svcCtx.Config.Enterprise.Enabled {
		enterpriseAdminURL = l.svcCtx.Config.Enterprise.AdminURL
		enterpriseAuthStartPath = "/api/enterprise/auth/start"
	}

	return &types.MetaCapabilitiesResp{
		Errcode: 0,
		Errmsg:  "成功！",
		Data: types.MetaCapabilitiesData{
			Storage:                      "mongodb",
			HttpContract:                 "yapi-http-v1",
			MockEnabled:                  true,
			McpEnabled:                   l.svcCtx.Config.MCP.Enabled,
			McpAuthEnabled:               l.svcCtx.Config.MCP.AuthEnabled,
			EnterpriseEnabled:            l.svcCtx.Config.Enterprise.Enabled,
			EnterpriseAdminURL:           enterpriseAdminURL,
			EnterpriseAuthStartPath:      enterpriseAuthStartPath,
			EnterpriseLegacyAuthCompat:   l.svcCtx.Config.Enterprise.Enabled && l.svcCtx.Config.Enterprise.LegacyAuthCompat && !l.svcCtx.Config.Enterprise.LegacyAuthCutoff,
			EnterpriseLegacyAuthDeadline: l.svcCtx.Config.Enterprise.LegacyAuthDeadline,
		},
	}, nil
}
