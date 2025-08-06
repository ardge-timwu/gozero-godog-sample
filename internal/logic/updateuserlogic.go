package logic

import (
    "context"
    "fmt"

    "user-service/internal/svc"
    "user-service/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
    return &UpdateUserLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *UpdateUserLogic) UpdateUser(req *types.UpdateUserRequest) (resp *types.UpdateUserResponse, err error) {
    user, exists := users[req.ID]
    if !exists {
        return nil, fmt.Errorf("user with ID %d not found", req.ID)
    }
    
    // Update fields if provided
    if req.Name != "" {
        user.Name = req.Name
    }
    if req.Email != "" {
        user.Email = req.Email
    }
    if req.Age > 0 {
        user.Age = req.Age
    }
    
    users[req.ID] = user
    
    return &types.UpdateUserResponse{
        ID:    user.ID,
        Name:  user.Name,
        Email: user.Email,
        Age:   user.Age,
    }, nil
}

