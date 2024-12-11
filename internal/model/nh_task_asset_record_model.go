package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ NhTaskAssetRecordModel = (*customNhTaskAssetRecordModel)(nil)

type (
	// NhTaskAssetRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNhTaskAssetRecordModel.
	NhTaskAssetRecordModel interface {
		nhTaskAssetRecordModel
		withSession(session sqlx.Session) NhTaskAssetRecordModel
	}

	customNhTaskAssetRecordModel struct {
		*defaultNhTaskAssetRecordModel
	}
)

// NewNhTaskAssetRecordModel returns a model for the database table.
func NewNhTaskAssetRecordModel(conn sqlx.SqlConn) NhTaskAssetRecordModel {
	return &customNhTaskAssetRecordModel{
		defaultNhTaskAssetRecordModel: newNhTaskAssetRecordModel(conn),
	}
}

func (m *customNhTaskAssetRecordModel) withSession(session sqlx.Session) NhTaskAssetRecordModel {
	return NewNhTaskAssetRecordModel(sqlx.NewSqlConnFromSession(session))
}
