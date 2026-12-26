package repository

import (
	model "DBAssistant/internal/instance-service/models"

	"gorm.io/gorm"
)

// SchemaRepository 定义模式仓库接口
type SchemaRepository interface {
	CreateSchema(schema *model.Schema) error
	GetSchemaByID(id string) (*model.Schema, error)
	GetSchemaByInstanceAndName(instanceID, schemaName string) (*model.Schema, error)
	UpdateSchema(schema *model.Schema) error
	DeleteSchema(id string) error
	DeleteSchemasNotIn(instanceID string, schemaNames []string) error
	GetSchemaCount() (int64, error)
	ListSchemas(queryParams model.SchemaQueryParams) ([]model.Schema, int, error)
	ListAllSchemaByInstance(instanceID string) ([]model.Schema, error)
}

type schemaRepositoryImpl struct {
	db *gorm.DB
}

func NewSchemaRepository(db *gorm.DB) SchemaRepository {
	return &schemaRepositoryImpl{db: db}
}

func (dao *schemaRepositoryImpl) ListSchemas(queryParams model.SchemaQueryParams) ([]model.Schema, int, error) {
	page, pageSize := normalizePage(queryParams.Page, queryParams.PageSize)
	query := dao.db.Model(&model.Schema{})
	if queryParams.InstanceID != "" {
		query = query.Where("instance_id = ?", queryParams.InstanceID)
	}
	if queryParams.SchemaName != "" {
		query = query.Where("schema_name = ?", queryParams.SchemaName)
	}
	if queryParams.ID != "" {
		query = query.Where("id = ?", queryParams.ID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var schemas []model.Schema
	if err := query.Order("schema_name asc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&schemas).Error; err != nil {
		return nil, 0, err
	}
	return schemas, int(total), nil
}

func (dao *schemaRepositoryImpl) ListAllSchemaByInstance(instanceID string) ([]model.Schema, error) {
	var schemas []model.Schema
	if err := dao.db.Where("instance_id = ?", instanceID).Order("schema_name asc").Find(&schemas).Error; err != nil {
		return nil, err
	}
	return schemas, nil
}

func (dao *schemaRepositoryImpl) GetSchemaCount() (int64, error) {
	var count int64
	err := dao.db.Model(&model.Schema{}).Count(&count).Error
	return count, err
}

func (dao *schemaRepositoryImpl) CreateSchema(schema *model.Schema) error {
	return dao.db.Create(schema).Error
}

func (dao *schemaRepositoryImpl) GetSchemaByID(id string) (*model.Schema, error) {
	var schema model.Schema
	result := dao.db.Where("id = ?", id).First(&schema)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &schema, nil
}

func (dao *schemaRepositoryImpl) GetSchemaByInstanceAndName(instanceID, schemaName string) (*model.Schema, error) {
	var schema model.Schema
	result := dao.db.Where("instance_id = ? AND schema_name = ?", instanceID, schemaName).First(&schema)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &schema, nil
}

func (dao *schemaRepositoryImpl) UpdateSchema(schema *model.Schema) error {
	return dao.db.Save(schema).Error
}

func (dao *schemaRepositoryImpl) DeleteSchema(id string) error {
	return dao.db.Where("id = ?", id).Delete(&model.Schema{}).Error
}

func (dao *schemaRepositoryImpl) DeleteSchemasNotIn(instanceID string, schemaNames []string) error {
	query := dao.db.Where("instance_id = ?", instanceID)
	if len(schemaNames) > 0 {
		query = query.Where("schema_name NOT IN ?", schemaNames)
	}
	return query.Delete(&model.Schema{}).Error
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 1000 {
		pageSize = 1000
	}
	return page, pageSize
}
