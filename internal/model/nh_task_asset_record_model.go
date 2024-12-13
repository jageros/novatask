package model

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/stringx"
	"strings"
)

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

func (m *customNhTaskAssetRecordModel) Insert(ctx context.Context, data *NhTaskAssetRecord) (sql.Result, error) {
	rows := strings.Join(stringx.Remove(nhTaskAssetRecordFieldNames, "`id`"), ",")
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?)", m.table, rows)
	ret, err := m.conn.ExecCtx(ctx, query, data.Uid, data.EventId, data.AssetField, data.Count, data.Remark, data.ProvideUid, data.CreateTime)
	return ret, err
}
