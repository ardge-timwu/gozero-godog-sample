package logic

import (
    "context"
    "fmt"

    "user-service/internal/svc"
    "user-service/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
    return &GetUserLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *GetUserLogic) GetUser(req *types.GetUserRequest) (resp *types.GetUserResponse, err error) {
    user, exists := users[req.ID]
    if !exists {
        return nil, fmt.Errorf("user with ID %d not found", req.ID)
    }
    
    return &types.GetUserResponse{
        ID:    user.ID,
        Name:  user.Name,
        Email: user.Email,
        Age:   user.Age,
    }, nil
}

