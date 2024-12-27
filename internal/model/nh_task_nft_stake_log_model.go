package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ NhTaskNftStakeLogModel = (*customNhTaskNftStakeLogModel)(nil)

type (
	// NhTaskNftStakeLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNhTaskNftStakeLogModel.
	NhTaskNftStakeLogModel interface {
		nhTaskNftStakeLogModel
		withSession(session sqlx.Session) NhTaskNftStakeLogModel
	}

	customNhTaskNftStakeLogModel struct {
		*defaultNhTaskNftStakeLogModel
	}
)

// NewNhTaskNftStakeLogModel returns a model for the database table.
func NewNhTaskNftStakeLogModel(conn sqlx.SqlConn) NhTaskNftStakeLogModel {
	return &customNhTaskNftStakeLogModel{
		defaultNhTaskNftStakeLogModel: newNhTaskNftStakeLogModel(conn),
	}
}

func (m *customNhTaskNftStakeLogModel) withSession(session sqlx.Session) NhTaskNftStakeLogModel {
	return NewNhTaskNftStakeLogModel(sqlx.NewSqlConnFromSession(session))
}
