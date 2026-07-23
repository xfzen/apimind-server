package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
)

func openProjectID(ctx context.Context, svcCtx *svc.ServiceContext, token string) (int64, *types.YapiResp, error) {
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
