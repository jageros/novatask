package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ NhPioneerRewardsModel = (*customNhPioneerRewardsModel)(nil)

type (
	// NhPioneerRewardsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNhPioneerRewardsModel.
	NhPioneerRewardsModel interface {
		nhPioneerRewardsModel
		withSession(session sqlx.Session) NhPioneerRewardsModel
	}

	customNhPioneerRewardsModel struct {
		*defaultNhPioneerRewardsModel
	}
)

// NewNhPioneerRewardsModel returns a model for the database table.
func NewNhPioneerRewardsModel(conn sqlx.SqlConn) NhPioneerRewardsModel {
	return &customNhPioneerRewardsModel{
		defaultNhPioneerRewardsModel: newNhPioneerRewardsModel(conn),
	}
}

func (m *customNhPioneerRewardsModel) withSession(session sqlx.Session) NhPioneerRewardsModel {
	return NewNhPioneerRewardsModel(sqlx.NewSqlConnFromSession(session))
}
