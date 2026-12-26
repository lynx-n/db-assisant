package metadata

import (
	"context"
	"fmt"
	"strconv"
)

type ExplainWithWarningsResult struct {
	Plan     []*ExplainRecord
	Warnings []*WarningsRecord
}

type ExplainRecord struct {
	ID           string `json:"id"`
	SelectType   string `json:"select_type"`
	Table        string `json:"table"`
	Partitions   string `json:"partitions"`
	Type         string `json:"type"`
	PossibleKeys string `json:"possible_keys"`
	Key          string `json:"key"`
	KeyLen       string `json:"key_len"`
	Ref          string `json:"ref"`
	Rows         int64  `json:"rows"`
	Filtered     string `json:"filtered"`
	Extra        string `json:"extra"`
}

const (
	ExplainRecordExtraUsingFilesort         = "Using filesort"
	ExplainRecordExtraUsingTemporary        = "Using temporary"
	ExplainRecordExtraUsingIndexForSkipScan = "Using index for skip scan"
	ExplainRecordExtraUsingWhere            = "Using where"

	ExplainRecordAccessTypeAll        = "ALL"
	ExplainRecordAccessTypeIndex      = "index"
	ExplainRecordAccessTypeIndexMerge = "index_merge"

	ExplainRecordPrimaryKey = "PRIMARY"
)

type WarningsRecord struct {
	Level   string `json:"level"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (r *Reader) GetExplainRecord(query string) ([]*ExplainRecord, error) {
	columns, rows, err := r.QueryWithContext(context.Background(), fmt.Sprintf("EXPLAIN %s", query))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no explain record for sql %s", query)
	}

	records := make([]*ExplainRecord, 0, len(rows))
	for _, row := range rows {
		item := make(map[string]string, len(columns))
		for i, column := range columns {
			item[column] = row[i].String
		}
		rowsCount, _ := strconv.ParseInt(item["rows"], 10, 64)
		records = append(records, &ExplainRecord{
			ID:           item["id"],
			SelectType:   item["select_type"],
			Table:        item["table"],
			Partitions:   item["partitions"],
			Type:         item["type"],
			PossibleKeys: item["possible_keys"],
			Key:          item["key"],
			KeyLen:       item["key_len"],
			Ref:          item["ref"],
			Rows:         rowsCount,
			Filtered:     item["filtered"],
			Extra:        item["Extra"],
		})
	}
	return records, nil
}

func (r *Reader) ShowWarningsRecord() ([]*WarningsRecord, error) {
	columns, rows, err := r.QueryWithContext(context.Background(), "SHOW WARNINGS")
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}

	records := make([]*WarningsRecord, 0, len(rows))
	for _, row := range rows {
		item := make(map[string]string, len(columns))
		for i, column := range columns {
			item[column] = row[i].String
		}
		records = append(records, &WarningsRecord{
			Level:   item["Level"],
			Code:    item["Code"],
			Message: item["Message"],
		})
	}
	return records, nil
}

func (r *Reader) ExplainTree(query string) (string, error) {
	_, rows, err := r.QueryWithContext(context.Background(), fmt.Sprintf("EXPLAIN FORMAT=TREE %s", query))
	if err != nil {
		return "", err
	}
	if len(rows) == 0 || len(rows[0]) == 0 {
		return "", fmt.Errorf("no explain tree record for sql %s", query)
	}
	return rows[0][0].String, nil
}
