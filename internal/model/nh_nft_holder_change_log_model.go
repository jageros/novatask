package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ NhNftHolderChangeLogModel = (*customNhNftHolderChangeLogModel)(nil)

type (
	// NhNftHolderChangeLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNhNftHolderChangeLogModel.
	NhNftHolderChangeLogModel interface {
		nhNftHolderChangeLogModel
		withSession(session sqlx.Session) NhNftHolderChangeLogModel
	}

	customNhNftHolderChangeLogModel struct {
		*defaultNhNftHolderChangeLogModel
	}
)

// NewNhNftHolderChangeLogModel returns a model for the database table.
func NewNhNftHolderChangeLogModel(conn sqlx.SqlConn) NhNftHolderChangeLogModel {
	return &customNhNftHolderChangeLogModel{
		defaultNhNftHolderChangeLogModel: newNhNftHolderChangeLogModel(conn),
	}
}

func (m *customNhNftHolderChangeLogModel) withSession(session sqlx.Session) NhNftHolderChangeLogModel {
	return NewNhNftHolderChangeLogModel(sqlx.NewSqlConnFromSession(session))
}
