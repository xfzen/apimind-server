package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

type ApimindPingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApimindPingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApimindPingLogic {
	return &ApimindPingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApimindPingLogic) ApimindPing() error {
	// todo: add your logic here and delete this line

	return nil
}
