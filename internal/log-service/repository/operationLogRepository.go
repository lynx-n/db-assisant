package repository

import (
	"DBAssistant/internal/log-service/models"
	"DBAssistant/pkg/db"
	"fmt"
	"strings"
)

// OperationLogRepository 操作日志仓库接口
type OperationLogRepository interface {
	// AddOperationLog 添加操作日志
	AddOperationLog(log *models.OperationLog) error
	// GetOperationLogs 获取操作日志列表
	GetOperationLogs(page, pageSize int, module, operationType, username, result, startTime, endTime string) ([]models.OperationLog, int64, error)
	// DeleteOperationLogs 删除操作日志
	DeleteOperationLogs(ids []string) error
	// ExportOperationLogs 导出操作日志
	ExportOperationLogs(ids []string) ([]models.OperationLog, error)
}

// operationLogRepository 操作日志仓库实现
type operationLogRepository struct {
	// 应用数据库管理器
	dbManager *db.DBManager
}

// NewOperationLogRepository 创建操作日志仓库
func NewOperationLogRepository() OperationLogRepository {
	return &operationLogRepository{
		dbManager: db.GetDBManager(),
	}
}

// AddOperationLog 添加操作日志
func (r *operationLogRepository) AddOperationLog(log *models.OperationLog) error {
	// 获取应用数据库连接
	db, err := r.dbManager.GetAppDBConnection()
	if err != nil {
		return fmt.Errorf("获取应用数据库连接失败: %w", err)
	}

	// 执行插入操作
	_, err = db.Exec(
		"INSERT INTO operation_logs (id, username, module, type, action, content, result, ip, user_agent, request_path, request_data, create_time) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		log.ID, log.Username, log.Module, log.Type, log.Action, log.Content, log.Result, log.IP, log.UserAgent, log.RequestPath, log.RequestData, log.CreateTime,
	)
	if err != nil {
		return fmt.Errorf("添加操作日志失败: %w", err)
	}

	return nil
}

// GetOperationLogs 获取操作日志列表
func (r *operationLogRepository) GetOperationLogs(page, pageSize int, module, operationType, username, result, startTime, endTime string) ([]models.OperationLog, int64, error) {
	// 获取应用数据库连接
	db, err := r.dbManager.GetAppDBConnection()
	if err != nil {
		return nil, 0, fmt.Errorf("获取应用数据库连接失败: %w", err)
	}

	// 构建查询条件
	whereClause := "WHERE 1=1"
	var args []interface{}

	if module != "" {
		whereClause += " AND module = ?"
		args = append(args, module)
	}
	if operationType != "" {
		whereClause += " AND type = ?"
		args = append(args, operationType)
	}
	if username != "" {
		whereClause += " AND username LIKE ?"
		args = append(args, "%"+username+"%")
	}
	if result != "" {
		whereClause += " AND result = ?"
		args = append(args, result)
	}
	if startTime != "" {
		whereClause += " AND create_time >= ?"
		args = append(args, startTime)
	}
	if endTime != "" {
		whereClause += " AND create_time <= ?"
		args = append(args, endTime)
	}

	// 查询总数
	var total int64
	countQuery := "SELECT COUNT(*) FROM operation_logs " + whereClause
	err = db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询操作日志总数失败: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	query := "SELECT id, username, module, type, action, content, result, ip, user_agent, request_path, request_data, create_time FROM operation_logs " +
		whereClause + " ORDER BY create_time DESC LIMIT ? OFFSET ?"
	queryArgs := append(args, pageSize, offset)

	rows, err := db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询操作日志列表失败: %w", err)
	}
	defer rows.Close()

	// 处理查询结果
	var logs []models.OperationLog
	for rows.Next() {
		var log models.OperationLog
		err := rows.Scan(
			&log.ID, &log.Username, &log.Module, &log.Type, &log.Action, &log.Content, &log.Result,
			&log.IP, &log.UserAgent, &log.RequestPath, &log.RequestData, &log.CreateTime,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描操作日志数据失败: %w", err)
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("处理操作日志结果集时出错: %w", err)
	}

	return logs, total, nil
}

// DeleteOperationLogs 删除操作日志
func (r *operationLogRepository) DeleteOperationLogs(ids []string) error {
	// 获取应用数据库连接
	db, err := r.dbManager.GetAppDBConnection()
	if err != nil {
		return fmt.Errorf("获取应用数据库连接失败: %w", err)
	}

	// 构建IN查询条件
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	// 执行删除操作
	_, err = db.Exec(
		"DELETE FROM operation_logs WHERE id IN ("+strings.Join(placeholders, ",")+")",
		args...,
	)
	if err != nil {
		return fmt.Errorf("删除操作日志失败: %w", err)
	}

	return nil
}

// ExportOperationLogs 导出操作日志
func (r *operationLogRepository) ExportOperationLogs(ids []string) ([]models.OperationLog, error) {
	// 获取应用数据库连接
	db, err := r.dbManager.GetAppDBConnection()
	if err != nil {
		return nil, fmt.Errorf("获取应用数据库连接失败: %w", err)
	}

	var query string
	var args []interface{}

	// 如果指定了ID列表，则只导出指定的日志
	if len(ids) > 0 {
		placeholders := make([]string, len(ids))
		args = make([]interface{}, len(ids))
		for i, id := range ids {
			placeholders[i] = "?"
			args[i] = id
		}
		query = "SELECT id, username, module, type, action, content, result, ip, user_agent, request_path, request_data, create_time FROM operation_logs WHERE id IN (" + strings.Join(placeholders, ",") + ") ORDER BY create_time DESC"
	} else {
		// 否则导出全部日志
		query = "SELECT id, username, module, type, action, content, result, ip, user_agent, request_path, request_data, create_time FROM operation_logs ORDER BY create_time DESC"
	}

	// 执行查询
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询操作日志失败: %w", err)
	}
	defer rows.Close()

	// 处理查询结果
	var logs []models.OperationLog
	for rows.Next() {
		var log models.OperationLog
		err := rows.Scan(
			&log.ID, &log.Username, &log.Module, &log.Type, &log.Action, &log.Content, &log.Result,
			&log.IP, &log.UserAgent, &log.RequestPath, &log.RequestData, &log.CreateTime,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描操作日志数据失败: %w", err)
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("处理操作日志结果集时出错: %w", err)
	}

	return logs, nil
}
