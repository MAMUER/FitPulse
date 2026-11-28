package shared

import (
	"database/sql"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/MAMUER/project/internal/logger"
)

var dbLog = logger.New("repository.postgres")

func EmptySurvey() (map[string]interface{}, bool, *time.Time, error) {
	return map[string]interface{}{}, false, nil, nil
}

func CloseRows(rows *sql.Rows) {
	if closeErr := rows.Close(); closeErr != nil {
		dbLog.Warn("failed to close result set", zap.Error(closeErr))
	}
}

func LogTxRollback(rollbackErr error) {
	if !errors.Is(rollbackErr, sql.ErrTxDone) {
		dbLog.Warn("failed to rollback transaction", zap.Error(rollbackErr))
	}
}

func RowsAffected(result sql.Result) int64 {
	n, err := result.RowsAffected()
	if err != nil {
		dbLog.Warn("failed to read affected rows count", zap.Error(err))
		return 0
	}
	return n
}
