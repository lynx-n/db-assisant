package executor

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/emirpasic/gods/maps/linkedhashmap"
)

type MySQLExecutor struct {
	db *sql.DB
}

func NewMySQLExecutor(db *sql.DB) *MySQLExecutor {
	return &MySQLExecutor{db: db}
}

func (m *MySQLExecutor) Close() {
	if m.db != nil {
		_ = m.db.Close()
	}
}

func (m *MySQLExecutor) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.db.PingContext(ctx)
}

func (m *MySQLExecutor) Exec(query string) (driver.Result, error) {
	return m.db.Exec(query)
}

func (m *MySQLExecutor) Query(query string) ([]linkedhashmap.Map, error) {
	rows, err := m.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	values := make([]sql.NullString, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range columns {
		valuePtrs[i] = &values[i]
	}

	var results []linkedhashmap.Map
	for rows.Next() {
		err := rows.Scan(valuePtrs...)
		if err != nil {
			return nil, err
		}

		orderedMap := linkedhashmap.New()
		nameCounts := make(map[string]int)
		usedNames := make(map[string]bool)
		for i, col := range columns {
			originalCol := col
			count := nameCounts[originalCol]
			newCol := originalCol

			if count > 0 {
				newCol = fmt.Sprintf("%s_%d", originalCol, count)
			}

			for usedNames[newCol] {
				count++
				newCol = fmt.Sprintf("%s_%d", originalCol, count)
			}

			nameCounts[originalCol] = count + 1
			usedNames[newCol] = true
			col = newCol

			if values[i].Valid {
				orderedMap.Put(col, values[i].String)
			} else {
				orderedMap.Put(col, nil)
			}
		}
		results = append(results, *orderedMap)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (m MySQLExecutor) GetConnectionID() string {
	var id string
	if err := m.db.QueryRow("SELECT CONNECTION_ID()").Scan(&id); err != nil {
		return ""
	}
	return id
}
