package service

import (
	"DBAssistant/internal/log-service/models"
	"DBAssistant/internal/log-service/repository"
	"errors"
	"time"

	"github.com/google/uuid"
)

// OperationLogService 操作日志服务接口
type OperationLogService interface {
	// AddOperationLog 添加操作日志
	AddOperationLog(req *models.AddOperationLogRequest) (*models.OperationLog, error)
	// GetOperationLogs 获取操作日志列表
	GetOperationLogs(req *models.OperationLogRequest) (*models.OperationLogResponse, error)
	// DeleteOperationLogs 删除操作日志
	DeleteOperationLogs(req *models.DeleteOperationLogRequest) error
	// ExportOperationLogs 导出操作日志
	ExportOperationLogs(req *models.ExportOperationLogRequest) ([]models.OperationLog, error)
}

// operationLogService 操作日志服务实现
type operationLogService struct {
	logRepo repository.OperationLogRepository
}

// NewOperationLogService 创建操作日志服务
func NewOperationLogService() OperationLogService {
	return &operationLogService{
		logRepo: repository.NewOperationLogRepository(),
	}
}

// AddOperationLog 添加操作日志
func (s *operationLogService) AddOperationLog(req *models.AddOperationLogRequest) (*models.OperationLog, error) {
	if req.Username == "" {
		return nil, errors.New("用户名不能为空")
	}
	if req.Module == "" {
		return nil, errors.New("模块不能为空")
	}
	if req.Type == "" {
		return nil, errors.New("操作类型不能为空")
	}
	if req.Action == "" {
		return nil, errors.New("操作动作不能为空")
	}

	// 创建操作日志
	log := &models.OperationLog{
		ID:          uuid.New().String(),
		Username:    req.Username,
		Module:      req.Module,
		Type:        req.Type,
		Action:      req.Action,
		Content:     req.Content,
		Result:      req.Result,
		IP:          req.IP,
		UserAgent:   req.UserAgent,
		RequestPath: req.RequestPath,
		RequestData: req.RequestData,
		CreateTime:  time.Now(),
	}

	// 保存操作日志
	err := s.logRepo.AddOperationLog(log)
	if err != nil {
		return nil, err
	}

	return log, nil
}

// GetOperationLogs 获取操作日志列表
func (s *operationLogService) GetOperationLogs(req *models.OperationLogRequest) (*models.OperationLogResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	// 获取操作日志列表
	logs, total, err := s.logRepo.GetOperationLogs(
		req.Page,
		req.PageSize,
		req.Module,
		req.Type,
		req.Username,
		req.Result,
		req.StartTime,
		req.EndTime,
	)
	if err != nil {
		return nil, err
	}

	return &models.OperationLogResponse{
		Total:   total,
		Records: logs,
	}, nil
}

// DeleteOperationLogs 删除操作日志
func (s *operationLogService) DeleteOperationLogs(req *models.DeleteOperationLogRequest) error {
	if len(req.Ids) == 0 {
		return errors.New("日志ID列表不能为空")
	}

	// 删除操作日志
	return s.logRepo.DeleteOperationLogs(req.Ids)
}

// ExportOperationLogs 导出操作日志
func (s *operationLogService) ExportOperationLogs(req *models.ExportOperationLogRequest) ([]models.OperationLog, error) {
	// 导出操作日志
	return s.logRepo.ExportOperationLogs(req.Ids)
}
