package metadata

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"

	"DBAssistant/pkg/executor"
	"DBAssistant/pkg/utils"
)

// Reader adapts the shared DBAssistant executor to the metadata queries required
// by the ported SQL audit rules. It owns no connection logic: every query goes
// through executor.Executor, and the caller keeps ownership of the connection.
type Reader struct {
	exec                executor.Executor
	lowerCaseTableNames bool
}

func NewReader(exec executor.Executor) *Reader {
	return &Reader{exec: exec}
}

func (r *Reader) IsLowerCaseTableNames() bool {
	return r.lowerCaseTableNames
}

func (r *Reader) SetLowerCaseTableNames(lowerCase bool) {
	r.lowerCaseTableNames = lowerCase
}

func (r *Reader) Exec(query string) (driver.Result, error) {
	return r.exec.Exec(query)
}

// Query returns named rows as sql.NullString, matching the shape expected by the
// rule session utilities.
func (r *Reader) Query(query string, args ...interface{}) ([]map[string]sql.NullString, error) {
	columns, rows, err := r.QueryWithContext(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]sql.NullString, 0, len(rows))
	for _, row := range rows {
		item := make(map[string]sql.NullString, len(columns))
		for i, column := range columns {
			item[column] = row[i]
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *Reader) QueryWithContext(ctx context.Context, query string, args ...interface{}) ([]string, [][]sql.NullString, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	rows, err := r.exec.Query(expandArgs(query, args...))
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, nil
	}

	columns := make([]string, 0, len(rows[0].Keys()))
	for _, key := range rows[0].Keys() {
		columns = append(columns, fmt.Sprint(key))
	}
	result := make([][]sql.NullString, 0, len(rows))
	for _, row := range rows {
		values := make([]sql.NullString, len(columns))
		for i, column := range columns {
			value, ok := row.Get(column)
			if !ok || value == nil {
				continue
			}
			values[i] = sql.NullString{String: fmt.Sprint(value), Valid: true}
		}
		result = append(result, values)
	}
	return columns, result, nil
}

// expandArgs replaces the small number of positional placeholders used by the
// rule metadata queries. The executor interface accepts raw SQL only.
func expandArgs(query string, args ...interface{}) string {
	if len(args) == 0 {
		return query
	}
	var builder strings.Builder
	var quote byte
	argIndex := 0
	for i := 0; i < len(query); i++ {
		c := query[i]
		if quote != 0 {
			builder.WriteByte(c)
			if c == '\\' && i+1 < len(query) {
				i++
				builder.WriteByte(query[i])
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
			builder.WriteByte(c)
			continue
		}
		if c == '?' && argIndex < len(args) {
			builder.WriteString(sqlLiteral(args[argIndex]))
			argIndex++
			continue
		}
		builder.WriteByte(c)
	}
	return builder.String()
}

func sqlLiteral(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return "NULL"
	case string:
		return utils.QuoteSQLString(v)
	case []byte:
		return utils.QuoteSQLString(string(v))
	case bool:
		if v {
			return "1"
		}
		return "0"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return fmt.Sprint(v)
	default:
		return utils.QuoteSQLString(fmt.Sprint(v))
	}
}
