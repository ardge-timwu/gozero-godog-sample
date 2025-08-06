package logic

import (
    "context"
    "sync/atomic"

    "user-service/internal/svc"
    "user-service/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

// In-memory storage for demo purposes
var userID int64 = 0
var users = make(map[int64]*types.CreateUserResponse)

type CreateUserLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewCreateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserLogic {
    return &CreateUserLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *CreateUserLogic) CreateUser(req *types.CreateUserRequest) (resp *types.CreateUserResponse, err error) {
    // Simulate user creation
    id := atomic.AddInt64(&userID, 1)
    
    user := &types.CreateUserResponse{
        ID:    id,
        Name:  req.Name,
        Email: req.Email,
        Age:   req.Age,
    }
    
    users[id] = user
    
    return user, nil
}

