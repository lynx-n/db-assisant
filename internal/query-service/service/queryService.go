package service

import (
	"DBAssistant/internal/query-service/models"
	"DBAssistant/internal/query-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/executor"
	"DBAssistant/pkg/utils"
	"errors"
	"fmt"
	"github.com/emirpasic/gods/maps/linkedhashmap"
	"log"
	"time"

	"github.com/google/uuid"
)

type QueryService interface {
	ExecuteQuery(req *models.QueryRequest) (*models.QueryResponse, error)
	GetExecutionPlan(req *models.ExecutionPlanRequest) ([]linkedhashmap.Map, error)
	KillSession(req *models.KillSessionRequest) error
	SaveSQL(req *models.SaveSQLRequest) (*models.SavedSQL, error)
	UpdateSQL(req *models.UpdateSQLRequest) error
	DeleteSQL(req *models.DeleteSQLRequest) error
	GetSQLById(id string) (*models.SavedSQL, error)
	GetSavedSQLList(instanceId, database string) ([]models.SavedSQL, error)
	GetQueryHistory(req *models.QueryHistoryRequest) (*models.QueryHistoryResponse, error)
	AddQueryHistory(req *models.AddHistoryRequest) (*models.QueryHistory, error)
}

type queryService struct {
	queryRepo repository.QueryRepository
}

func NewQueryService() QueryService {
	return &queryService{
		queryRepo: repository.NewQueryRepository(),
	}
}

// AddQueryHistory 添加查询历史记录
func (s *queryService) AddQueryHistory(req *models.AddHistoryRequest) (*models.QueryHistory, error) {
	// 创建新的查询历史记录
	history := &models.QueryHistory{
		ID:          uuid.New().String(),
		InstanceID:  req.InstanceID,
		SchemaName:  req.SchemaName,
		SQL:         req.SQL,
		Status:      req.Status,
		Result:      req.Result,
		ExecuteTime: req.ExecuteTime,
		CreateTime:  time.Now(),
	}

	// 调用仓库方法保存历史记录
	err := s.queryRepo.SaveQueryHistory(history)
	if err != nil {
		return nil, fmt.Errorf("添加查询历史记录失败: %w", err)
	}

	return history, nil
}

// ExecuteQuery 执行SQL查询
func (s *queryService) ExecuteQuery(req *models.QueryRequest) (*models.QueryResponse, error) {
	if req.InstanceID == "" {
		return nil, errors.New("instance Id is required")
	}
	if req.SchemaName == "" {
		return nil, errors.New("database name is required")
	}
	if req.SQL == "" {
		return nil, errors.New("SQL statement is required")
	}
	isQuerySQL, err := utils.IsQuerySQL(req.SQL)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	if !isQuerySQL {
		return nil, errors.New("SQL is not a query statement")
	}

	// 使用executor直接执行查询
	executor, err := executor.NewExecutor(req.InstanceID, req.SchemaName, constant.ACCOUNT_QUERY_TYPE)
	if err != nil {
		log.Printf("创建执行器失败: %v", err)
		// 记录失败的查询历史
		s.recordQueryHistory(req, "error", fmt.Sprintf("创建执行器失败: %v", err), 0)
		return nil, fmt.Errorf("创建执行器失败: %w", err)
	}
	defer executor.Close()

	startTime := time.Now()

	// 执行查询
	result, err := executor.Query(req.SQL)
	if err != nil {
		// 记录失败的查询历史
		s.recordQueryHistory(req, constant.QUERY_STATUS_FAILED, err.Error(), time.Since(startTime).Seconds())
		return nil, fmt.Errorf("执行查询失败: %w", err)
	}

	// 构建查询响应
	queryData := &models.QueryResponse{
		Result:      result,
		ExecuteTime: time.Since(startTime).Seconds(),
	}

	// 记录成功的查询历史
	s.recordQueryHistory(req, constant.QUERY_STATUS_SUCCESS, constant.QUERY_MESSAGE_SUCCESS, queryData.ExecuteTime)

	return queryData, nil
}

// GetExecutionPlan 获取SQL执行计划
func (s *queryService) GetExecutionPlan(req *models.ExecutionPlanRequest) ([]linkedhashmap.Map, error) {
	if req.InstanceID == "" {
		return nil, errors.New("instance Id is required")
	}
	if req.SchemaName == "" {
		return nil, errors.New("database name is required")
	}
	if req.SQL == "" {
		return nil, errors.New("SQL statement is required")
	}

	// 创建执行器
	executor, err := executor.NewExecutor(req.InstanceID, req.SchemaName, constant.ACCOUNT_QUERY_TYPE)
	if err != nil {
		return nil, fmt.Errorf("创建执行器失败: %w", err)
	}
	defer executor.Close()

	// 添加EXPLAIN关键字并执行查询
	explainSQL := "EXPLAIN " + req.SQL
	result, err := executor.Query(explainSQL)
	if err != nil {
		return nil, fmt.Errorf("获取执行计划失败: %w", err)
	}

	return result, nil
}

// KillSession 终止会话
func (s *queryService) KillSession(req *models.KillSessionRequest) error {
	if req.InstanceID == "" {
		return errors.New("instance Id is required")
	}
	if req.SessionId == "" {
		return errors.New("session Id is required")
	}

	// 创建执行器
	executor, err := executor.NewExecutor(req.InstanceID, "", constant.ACCOUNT_CHANGE_TYPE)
	if err != nil {
		return fmt.Errorf("创建执行器失败: %w", err)
	}
	defer executor.Close()

	// 执行终止会话命令
	killSQL := fmt.Sprintf("KILL %s", req.SessionId)
	_, err = executor.Exec(killSQL)
	if err != nil {
		return fmt.Errorf("终止会话失败: %w", err)
	}

	return nil
}

// SaveSQL 保存SQL查询
func (s *queryService) SaveSQL(req *models.SaveSQLRequest) (*models.SavedSQL, error) {
	if req.Title == "" {
		return nil, errors.New("title is required")
	}
	if req.Content == "" {
		return nil, errors.New("SQL content is required")
	}
	if req.Scope == "" {
		return nil, errors.New("scope is required")
	}

	// 如果范围是current，则实例ID和数据库名称是必需的
	if req.Scope == "current" {
		if req.InstanceID == "" {
			return nil, errors.New("instance Id is required for current scope")
		}
		if req.SchemaName == "" {
			return nil, errors.New("database name is required for current scope")
		}
	}

	// 创建保存的SQL记录
	savedSQL := &models.SavedSQL{
		ID:         uuid.New().String(),
		Title:      req.Title,
		Content:    req.Content,
		Scope:      req.Scope,
		InstanceID: req.InstanceID,
		SchemaName: req.SchemaName,
		CreateTime: time.Now(),
		UpdateTime: time.Now(),
	}

	// 保存到数据库
	err := s.queryRepo.SaveSQL(savedSQL)
	if err != nil {
		return nil, err
	}

	return savedSQL, nil
}

// UpdateSQL 更新已保存的SQL
func (s *queryService) UpdateSQL(req *models.UpdateSQLRequest) error {
	if req.ID == "" {
		return errors.New("SQL Id is required")
	}
	if req.Title == "" {
		return errors.New("title is required")
	}
	if req.Content == "" {
		return errors.New("SQL content is required")
	}
	if req.Scope == "" {
		return errors.New("scope is required")
	}

	// 查找现有SQL
	existingSQL, err := s.queryRepo.GetSQLById(req.ID)
	if err != nil {
		return err
	}
	if existingSQL == nil {
		return errors.New("SQL not found")
	}

	// 更新字段
	existingSQL.Title = req.Title
	existingSQL.Content = req.Content
	existingSQL.Scope = req.Scope
	existingSQL.UpdateTime = time.Now()

	// 保存更新
	return s.queryRepo.UpdateSQL(existingSQL)
}

// DeleteSQL 删除已保存的SQL
func (s *queryService) DeleteSQL(req *models.DeleteSQLRequest) error {
	if req.ID == "" {
		return errors.New("SQL Id is required")
	}

	return s.queryRepo.DeleteSQL(req.ID)
}

// GetSQLByID 根据ID获取保存的SQL
func (s *queryService) GetSQLById(id string) (*models.SavedSQL, error) {
	if id == "" {
		return nil, errors.New("SQL Id is required")
	}

	// 从仓库中获取SQL
	return s.queryRepo.GetSQLById(id)
}

// GetSavedSQLList 获取已保存的SQL列表
func (s *queryService) GetSavedSQLList(instanceId, database string) ([]models.SavedSQL, error) {
	// 获取所有全局SQL和指定实例/数据库的SQL
	return s.queryRepo.GetSavedSQLList(instanceId, database)
}

// GetQueryHistory 获取查询历史记录
func (s *queryService) GetQueryHistory(req *models.QueryHistoryRequest) (*models.QueryHistoryResponse, error) {
	if req.InstanceID == "" {
		return nil, errors.New("instance Id is required")
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	// 获取历史记录及总数
	records, total, err := s.queryRepo.GetQueryHistory(
		req.InstanceID,
		req.Page,
		req.PageSize,
		req.SchemaName,
	)
	if err != nil {
		return nil, err
	}

	return &models.QueryHistoryResponse{
		Total:   total,
		Records: records,
	}, nil
}

// recordQueryHistory 记录查询历史
func (s *queryService) recordQueryHistory(req *models.QueryRequest, status, result string, executeTime float64) {
	history := &models.QueryHistory{
		ID:          uuid.New().String(),
		InstanceID:  req.InstanceID,
		SchemaName:  req.SchemaName,
		SQL:         req.SQL,
		Status:      status,
		Result:      result,
		ExecuteTime: executeTime,
		CreateTime:  time.Now(),
	}

	err := s.queryRepo.SaveQueryHistory(history)
	if err != nil {
		log.Printf("Failed to save query history: %v", err)
	}
}
