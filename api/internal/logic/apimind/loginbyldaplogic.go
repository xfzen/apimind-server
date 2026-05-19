package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginByLdapLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// LDAP 用户登录
func NewLoginByLdapLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginByLdapLogic {
	return &LoginByLdapLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginByLdapLogic) LoginByLdap(req *types.LdapLoginReq) (resp *types.LoginResp, err error) {
	if !l.svcCtx.Config.Yapi.LDAPEnabled {
		return &types.LoginResp{YapiResp: types.YapiResp{Errcode: 401, Errmsg: "LDAP 登录未开启", Data: nil}}, nil
	}
	return &types.LoginResp{YapiResp: types.YapiResp{Errcode: 401, Errmsg: "LDAP 登录未配置", Data: nil}}, nil
}
