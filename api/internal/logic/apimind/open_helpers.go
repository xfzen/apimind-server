package apimind

import (
	"context"
	"strconv"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	ecpintegration "apimind/internal/ecp"
)

func openProjectID(ctx context.Context, svcCtx *svc.ServiceContext, token string) (int64, *types.YapiResp, error) {
	if authorization, ok := ecpintegration.HTTPAuthorizationFromContext(ctx); ok && authorization.Principal.Kind == "service" && authorization.Resource.Type == "project" {
		projectID, err := strconv.ParseInt(authorization.Resource.ID, 10, 64)
		if err == nil && projectID > 0 {
			return projectID, nil, nil
		}
		return 0, &types.YapiResp{Errcode: 40022, Errmsg: "授权资源无效", Data: nil}, nil
	}
	if token == "" {
		return 0, &types.YapiResp{Errcode: 40022, Errmsg: "token 验证失败", Data: nil}, nil
	}
	projectID, err := svcCtx.Tokens.FindProjectIDByToken(ctx, token)
	if err != nil {
		return 0, nil, err
	}
	if projectID == 0 {
		return 0, &types.YapiResp{Errcode: 42014, Errmsg: "token 无效", Data: nil}, nil
	}
	return projectID, nil, nil
}
