package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ NhRequestServerLogModel = (*customNhRequestServerLogModel)(nil)

type (
	// NhRequestServerLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNhRequestServerLogModel.
	NhRequestServerLogModel interface {
		nhRequestServerLogModel
		withSession(session sqlx.Session) NhRequestServerLogModel
	}

	customNhRequestServerLogModel struct {
		*defaultNhRequestServerLogModel
	}
)

// NewNhRequestServerLogModel returns a model for the database table.
func NewNhRequestServerLogModel(conn sqlx.SqlConn) NhRequestServerLogModel {
	return &customNhRequestServerLogModel{
		defaultNhRequestServerLogModel: newNhRequestServerLogModel(conn),
	}
}

func (m *customNhRequestServerLogModel) withSession(session sqlx.Session) NhRequestServerLogModel {
	return NewNhRequestServerLogModel(sqlx.NewSqlConnFromSession(session))
}
