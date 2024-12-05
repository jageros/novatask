package svc

import (
	"nova_task/internal/config"
	"nova_task/internal/model"
)

type ServiceContext struct {
	Config    config.Config
	TaskModel model.NhTaskModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		TaskModel: model.NewNhTaskModel(c.MySql.Conn()),
	}
}
