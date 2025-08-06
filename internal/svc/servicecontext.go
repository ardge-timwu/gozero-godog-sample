package svc

import (
    "user-service/internal/config"
)

type ServiceContext struct {
    Config config.Config
    // Add your dependencies here, like database connections, redis clients, etc.
}

func NewServiceContext(c config.Config) *ServiceContext {
    return &ServiceContext{
        Config: c,
    }
}

