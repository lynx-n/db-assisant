package repository

import (
	"DBAssistant/internal/query-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"
	"gorm.io/gorm"
	"strings"
	"time"
)

// QueryRepository 查询仓库接口
type QueryRepository interface {
	SaveSQL(sql *models.SavedSQL) error
	UpdateSQL(sql *models.SavedSQL) error
	DeleteSQL(id string) error
	GetSQLById(id string) (*models.SavedSQL, error)
	GetSavedSQLList(instanceId, database string) ([]models.SavedSQL, error)
	SaveQueryHistory(history *models.QueryHistory) error
	GetQueryHistory(instanceId string, page, pageSize int, schemaName string) ([]models.QueryHistory, int64, error)
}

// queryRepositoryImpl 查询仓库实现
type queryRepositoryImpl struct {
	// 数据库连接池管理器
	db *gorm.DB
}

// NewQueryRepository 创建查询仓库
func NewQueryRepository() QueryRepository {
	return &queryRepositoryImpl{
		db: db.DB,
	}
}

// SaveSQL 保存SQL查询
func (r *queryRepositoryImpl) SaveSQL(sql *models.SavedSQL) error {
	// 使用GORM创建记录
	result := r.db.Create(sql)
	if result.Error != nil {
		return fmt.Errorf("保存SQL失败: %w", result.Error)
	}

	return nil
}

// UpdateSQL 更新已保存的SQL
func (r *queryRepositoryImpl) UpdateSQL(sql *models.SavedSQL) error {
	// 设置更新时间
	sql.UpdateTime = time.Now()

	// 使用GORM更新记录
	result := r.db.Model(&models.SavedSQL{}).Where("id = ?", sql.ID).Updates(
		map[string]interface{}{
			"title":       sql.Title,
			"content":     sql.Content,
			"scope":       sql.Scope,
			"update_time": sql.UpdateTime,
		})

	if result.Error != nil {
		return fmt.Errorf("更新SQL失败: %w", result.Error)
	}

	return nil
}

// DeleteSQL 删除已保存的SQL
func (r *queryRepositoryImpl) DeleteSQL(id string) error {
	// 使用GORM删除记录
	result := r.db.Delete(&models.SavedSQL{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("删除SQL失败: %w", result.Error)
	}

	return nil
}

// GetSQLByID 根据ID获取保存的SQL
func (r *queryRepositoryImpl) GetSQLById(id string) (*models.SavedSQL, error) {
	// 查询记录
	var savedSQL models.SavedSQL
	result := r.db.Where("id = ?", id).First(&savedSQL)

	// 处理查询结果
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到记录
		}
		return nil, fmt.Errorf("查询SQL失败: %w", result.Error)
	}

	return &savedSQL, nil
}

// GetSavedSQLList 获取已保存的SQL列表
func (r *queryRepositoryImpl) GetSavedSQLList(instanceId, database string) ([]models.SavedSQL, error) {
	var sqlList []models.SavedSQL

	// 构建查询条件
	query := r.db.Where("scope = 'all'")

	// 如果实例ID和数据库名称不为空，添加OR条件
	if instanceId != "" && database != "" {
		query = query.Or("scope = 'current' AND instance_id = ? AND database_name = ?", instanceId, database)
	}

	// 执行查询并按创建时间降序排序
	result := query.Order("create_time DESC").Find(&sqlList)

	if result.Error != nil {
		return nil, fmt.Errorf("查询SQL列表失败: %w", result.Error)
	}

	return sqlList, nil
}

// SaveQueryHistory 保存查询历史记录
func (r *queryRepositoryImpl) SaveQueryHistory(history *models.QueryHistory) error {
	// 使用GORM创建记录
	result := r.db.Create(history)

	if result.Error != nil {
		return fmt.Errorf("保存查询历史记录失败: %w", result.Error)
	}

	return nil
}

// GetQueryHistory 获取查询历史记录
func (r *queryRepositoryImpl) GetQueryHistory(instanceId string, page, pageSize int, schemaName string) ([]models.QueryHistory, int64, error) {
	var historyList []models.QueryHistory
	var total int64

	// 构建基础查询
	query := r.db.Model(&models.QueryHistory{}).Where("instance_id = ?", instanceId)

	// 添加关键词搜索条件
	if schemaName != "" {
		query = query.Where("schema_name = ?", schemaName)
	}

	// 计算总记录数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("计算查询历史记录总数失败: %w", err)
	}

	// 分页查询记录并按创建时间降序排序
	offset := (page - 1) * pageSize
	result := query.Order("create_time DESC").Offset(offset).Limit(pageSize).Find(&historyList)

	if result.Error != nil {
		return nil, 0, fmt.Errorf("查询历史记录失败: %w", result.Error)
	}

	return historyList, total, nil
}

// getQueryType 获取SQL查询类型
func getQueryType(sqlQuery string) string {
	sqlQuery = strings.TrimSpace(sqlQuery)
	sqlUpper := strings.ToUpper(sqlQuery)

	if strings.HasPrefix(sqlUpper, "SELECT") {
		return "SELECT"
	} else if strings.HasPrefix(sqlUpper, "INSERT") {
		return "INSERT"
	} else if strings.HasPrefix(sqlUpper, "UPDATE") {
		return "UPDATE"
	} else if strings.HasPrefix(sqlUpper, "DELETE") {
		return "DELETE"
	} else if strings.HasPrefix(sqlUpper, "CREATE") {
		return "CREATE"
	} else if strings.HasPrefix(sqlUpper, "ALTER") {
		return "ALTER"
	} else if strings.HasPrefix(sqlUpper, "DROP") {
		return "DROP"
	} else if strings.HasPrefix(sqlUpper, "TRUNCATE") {
		return "TRUNCATE"
	} else if strings.HasPrefix(sqlUpper, "SHOW") {
		return "SHOW"
	} else if strings.HasPrefix(sqlUpper, "EXPLAIN") {
		return "EXPLAIN"
	} else if strings.HasPrefix(sqlUpper, "DESC") || strings.HasPrefix(sqlUpper, "DESCRIBE") {
		return "DESC"
	} else {
		return "OTHER"
	}
}
