package postgres

import (
	"database/sql"
	"time"
)

const (
	selectPrefix = "SELECT "

	fromPrefix = " FROM "

	wherePrefix = " WHERE "
)

func BuildDateRangeQuery(table, columns, userIDColumn, userID string, from, to *time.Time, limit int) (string, []interface{}) {

	var query string

	var args []interface{}

	switch {

	case from != nil && to != nil:

		query = selectPrefix + columns + fromPrefix + table + wherePrefix + userIDColumn + " = $1 AND recorded_at >= $2 AND recorded_at <= $3 ORDER BY recorded_at DESC LIMIT $4"

		args = []interface{}{userID, *from, *to, limit}

	case from != nil:

		query = selectPrefix + columns + fromPrefix + table + wherePrefix + userIDColumn + " = $1 AND recorded_at >= $2 ORDER BY recorded_at DESC LIMIT $3"

		args = []interface{}{userID, *from, limit}

	case to != nil:

		query = selectPrefix + columns + fromPrefix + table + wherePrefix + userIDColumn + " = $1 AND recorded_at <= $2 ORDER BY recorded_at DESC LIMIT $3"

		args = []interface{}{userID, *to, limit}

	default:

		query = selectPrefix + columns + fromPrefix + table + wherePrefix + userIDColumn + " = $1 ORDER BY recorded_at DESC LIMIT $2"

		args = []interface{}{userID, limit}

	}

	return query, args

}

func ScanRows[T any](rows *sql.Rows, scanFunc func(*sql.Rows) (T, error)) ([]T, error) {

	var results []T

	for rows.Next() {

		item, err := scanFunc(rows)

		if err != nil {

			return nil, err

		}

		results = append(results, item)

	}

	if err := rows.Err(); err != nil {

		return nil, err

	}

	return results, nil

}
