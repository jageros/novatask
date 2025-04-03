package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ MsGameServerModel = (*customMsGameServerModel)(nil)

type (
	// MsGameServerModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMsGameServerModel.
	MsGameServerModel interface {
		msGameServerModel
		withSession(session sqlx.Session) MsGameServerModel
	}

	customMsGameServerModel struct {
		*defaultMsGameServerModel
	}
)

// NewMsGameServerModel returns a model for the database table.
func NewMsGameServerModel(conn sqlx.SqlConn) MsGameServerModel {
	return &customMsGameServerModel{
		defaultMsGameServerModel: newMsGameServerModel(conn),
	}
}

func (m *customMsGameServerModel) withSession(session sqlx.Session) MsGameServerModel {
	return NewMsGameServerModel(sqlx.NewSqlConnFromSession(session))
}
