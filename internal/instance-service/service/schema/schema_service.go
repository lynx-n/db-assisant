package schema

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"
)

type SchemaService interface {
	CreateSchema(request *model.SchemaCreateRequest) (*model.Schema, error)
	GetSchemaByID(id string) (*model.Schema, error)
	ListSchemas(queryParams model.SchemaQueryParams) ([]model.Schema, int, error)
	UpdateSchema(request *model.SchemaUpdateRequest) error
	DeleteSchema(id string) error
}

type schemaService struct {
	schemaRepository   repository.SchemaRepository
	instanceRepository repository.InstanceRepository
	engines            *engine.Registry
}

// NewService 由组合根注入数据库引擎注册表；领域包不依赖 MySQL。
func NewSchemaService(engines *engine.Registry) SchemaService {
	return &schemaService{
		schemaRepository:   repository.NewSchemaRepository(db.DB),
		instanceRepository: repository.NewInstanceRepository(),
		engines:            engines,
	}
}

func (s *schemaService) engineFor(instanceID string) (*model.Instance, engine.SchemaManager, error) {
	instance, err := s.instanceRepository.GetInstanceByInstanceID(instanceID)
	if err != nil {
		return nil, nil, err
	}
	if instance == nil {
		return nil, nil, constant.ErrInstanceNotFound
	}
	dbEngine, err := s.engines.Get(instance.DBType)
	if err != nil {
		return nil, nil, err
	}
	schemas, err := engine.Schemas(dbEngine)
	if err != nil {
		return nil, nil, err
	}
	return instance, schemas, nil
}

// ListSchema 以 MySQL 的 information_schema 为准，并把结果同步到 t_db_schema。
// 这样平台自己的元数据（ID/创建时间）和数据库实时状态不会漂移。
func (s *schemaService) ListSchemas(queryParams model.SchemaQueryParams) ([]model.Schema, int, error) {
	if queryParams.InstanceID == "" {
		return nil, 0, constant.ErrInstanceIdEmpty
	}

	instance, dbEngine, err := s.engineFor(queryParams.InstanceID)
	if err != nil {
		return nil, 0, err
	}
	liveSchemas, err := dbEngine.List(context.Background(), instance)
	if err != nil {
		return nil, 0, err
	}
	existing, err := s.schemaRepository.ListAllSchemaByInstance(queryParams.InstanceID)
	if err != nil {
		return nil, 0, err
	}
	existingByName := make(map[string]*model.Schema, len(existing))
	for i := range existing {
		existingByName[existing[i].SchemaName] = &existing[i]
	}

	now := time.Now().Format(time.DateTime)
	schemaNames := make([]string, 0, len(liveSchemas))
	for i := range liveSchemas {
		schema := &liveSchemas[i]
		schemaNames = append(schemaNames, schema.SchemaName)
		if row, ok := existingByName[schema.SchemaName]; ok {
			schema.ID = row.ID
			schema.CreatedTime = row.CreatedTime
			schema.UpdatedTime = now
			if err := s.schemaRepository.UpdateSchema(schema); err != nil {
				return nil, 0, err
			}
			continue
		}
		schema.ID = uuid.NewString()
		schema.CreatedTime = now
		schema.UpdatedTime = now
		if err := s.schemaRepository.CreateSchema(schema); err != nil {
			return nil, 0, err
		}
	}

	// 清理数据库中已不存在的 Schema 元数据。
	if err := s.schemaRepository.DeleteSchemasNotIn(queryParams.InstanceID, schemaNames); err != nil {
		return nil, 0, err
	}

	filtered := make([]model.Schema, 0, len(liveSchemas))
	keyword := strings.ToLower(strings.TrimSpace(queryParams.SchemaName))
	for _, schema := range liveSchemas {
		if keyword != "" && !strings.Contains(strings.ToLower(schema.SchemaName), keyword) {
			continue
		}
		filtered = append(filtered, schema)
	}

	total := len(filtered)
	page, pageSize := normalizeSchemaPage(queryParams.Page, queryParams.PageSize)
	start := (page - 1) * pageSize
	if start >= total {
		return []model.Schema{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}

func (s *schemaService) CreateSchema(request *model.SchemaCreateRequest) (*model.Schema, error) {
	if request.InstanceID == "" {
		return nil, constant.ErrInstanceIdEmpty
	}
	if err := validateSchemaCreate(request); err != nil {
		return nil, err
	}

	instance, dbEngine, err := s.engineFor(request.InstanceID)
	if err != nil {
		return nil, err
	}
	exists, err := dbEngine.Exists(context.Background(), instance, request.SchemaName)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, constant.ErrSchemaAlreadyExists
	}
	if row, err := s.schemaRepository.GetSchemaByInstanceAndName(request.InstanceID, request.SchemaName); err != nil {
		return nil, err
	} else if row != nil {
		return nil, constant.ErrSchemaAlreadyExists
	}

	if err := dbEngine.Create(context.Background(), instance, request.SchemaName, request.Charset, request.Collation); err != nil {
		return nil, err
	}

	charset := request.Charset
	if charset == "" {
		charset = constant.DEFAULT_SCHEMA_CHARSET
	}
	collation := request.Collation
	if collation == "" {
		collation = constant.DEFAULT_SCHEMA_COLLATION
	}
	now := time.Now().Format(time.DateTime)
	schema := &model.Schema{
		ID:          uuid.NewString(),
		InstanceID:  request.InstanceID,
		SchemaName:  request.SchemaName,
		Charset:     charset,
		Collation:   collation,
		Tables:      0,
		Size:        "0",
		CreatedTime: now,
		UpdatedTime: now,
	}
	if err := s.schemaRepository.CreateSchema(schema); err != nil {
		// 元数据写入失败时补偿删除刚创建的库。
		if dropErr := dbEngine.Drop(context.Background(), instance, request.SchemaName); dropErr != nil {
			log.Printf("CreateSchema compensation drop %s failed: %v", request.SchemaName, dropErr)
		}
		return nil, err
	}
	return schema, nil
}

func (s *schemaService) GetSchemaByID(id string) (*model.Schema, error) {
	if strings.TrimSpace(id) == "" {
		return nil, constant.ErrSchemaNotExists
	}
	schema, err := s.schemaRepository.GetSchemaByID(id)
	if err != nil {
		return nil, err
	}
	if schema == nil {
		return nil, constant.ErrSchemaNotExists
	}

	instance, dbEngine, engineErr := s.engineFor(schema.InstanceID)
	if engineErr != nil {
		return schema, nil
	}
	liveSchemas, liveErr := dbEngine.List(context.Background(), instance)
	if liveErr != nil {
		return schema, nil
	}
	for _, live := range liveSchemas {
		if live.SchemaName != schema.SchemaName {
			continue
		}
		schema.Charset = live.Charset
		schema.Collation = live.Collation
		schema.Tables = live.Tables
		schema.Size = live.Size
		schema.UpdatedTime = time.Now().Format(time.DateTime)
		if err := s.schemaRepository.UpdateSchema(schema); err != nil {
			log.Printf("GetSchemaByID update %s failed: %v", schema.SchemaName, err)
		}
		return schema, nil
	}
	return schema, nil
}

func (s *schemaService) UpdateSchema(request *model.SchemaUpdateRequest) error {
	if request == nil || strings.TrimSpace(request.ID) == "" {
		return constant.ErrSchemaNotExists
	}
	schema, err := s.schemaRepository.GetSchemaByID(request.ID)
	if err != nil {
		return err
	}
	if schema == nil {
		return constant.ErrSchemaNotExists
	}
	instance, dbEngine, err := s.engineFor(schema.InstanceID)
	if err != nil {
		return err
	}
	if err := dbEngine.Alter(context.Background(), instance, schema.SchemaName, request.Charset, request.Collation); err != nil {
		return err
	}
	schema.Charset = request.Charset
	schema.Collation = request.Collation
	schema.UpdatedTime = time.Now().Format(time.DateTime)
	return s.schemaRepository.UpdateSchema(schema)
}

func (s *schemaService) DeleteSchema(id string) error {
	if strings.TrimSpace(id) == "" {
		return constant.ErrSchemaNotExists
	}
	schema, err := s.schemaRepository.GetSchemaByID(id)
	if err != nil {
		return err
	}
	if schema == nil {
		return constant.ErrSchemaNotExists
	}
	instance, dbEngine, err := s.engineFor(schema.InstanceID)
	if err != nil {
		return err
	}
	if err := dbEngine.Drop(context.Background(), instance, schema.SchemaName); err != nil {
		// 数据库已经不存在的场景按成功处理，只清理元数据。
		if !strings.Contains(strings.ToLower(err.Error()), "unknown database") {
			return err
		}
	}
	return s.schemaRepository.DeleteSchema(id)
}

func validateSchemaCreate(request *model.SchemaCreateRequest) error {
	if err := utils.ValidateSchemaName(request.SchemaName); err != nil {
		return err
	}
	if request.Charset != "" {
		if err := utils.ValidateCharset(request.Charset); err != nil {
			return err
		}
	}
	if request.Collation != "" {
		if err := utils.ValidateCharset(request.Collation); err != nil {
			return err
		}
	}
	return nil
}

func normalizeSchemaPage(page, pageSize int) (int, int) {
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
