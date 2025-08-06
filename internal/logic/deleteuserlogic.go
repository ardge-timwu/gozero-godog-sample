package logic

import (
    "context"
    "fmt"

    "user-service/internal/svc"
    "user-service/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type DeleteUserLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewDeleteUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteUserLogic {
    return &DeleteUserLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *DeleteUserLogic) DeleteUser(req *types.DeleteUserRequest) (resp *types.DeleteUserResponse, err error) {
    _, exists := users[req.ID]
    if !exists {
        return nil, fmt.Errorf("user with ID %d not found", req.ID)
    }
    
    delete(users, req.ID)
    
    return &types.DeleteUserResponse{
        Message: fmt.Sprintf("User with ID %d deleted successfully", req.ID),
    }, nil
}
