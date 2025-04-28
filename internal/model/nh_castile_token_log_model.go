package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ NhCastileTokenLogModel = (*customNhCastileTokenLogModel)(nil)

type (
	// NhCastileTokenLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNhCastileTokenLogModel.
	NhCastileTokenLogModel interface {
		nhCastileTokenLogModel
		withSession(session sqlx.Session) NhCastileTokenLogModel
	}

	customNhCastileTokenLogModel struct {
		*defaultNhCastileTokenLogModel
	}
)

// NewNhCastileTokenLogModel returns a model for the database table.
func NewNhCastileTokenLogModel(conn sqlx.SqlConn) NhCastileTokenLogModel {
	return &customNhCastileTokenLogModel{
		defaultNhCastileTokenLogModel: newNhCastileTokenLogModel(conn),
	}
}

func (m *customNhCastileTokenLogModel) withSession(session sqlx.Session) NhCastileTokenLogModel {
	return NewNhCastileTokenLogModel(sqlx.NewSqlConnFromSession(session))
}
