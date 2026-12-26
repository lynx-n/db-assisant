package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"
	"gorm.io/gorm"
)

type OrganizationRepository interface {
	CreateOrganization(organization *models.Organization) error
	UpdateOrganization(organization models.Organization) error
	DeleteOrganization(id int64) error
	GetOrganizationById(id int64) (*models.Organization, error)
	ListOrganization(req models.ListOrganizationRequest) ([]models.Organization, int64, error)
	ListOrganizationByIds([]int64) ([]int64, error)
}

type organizationRepositoryImpl struct {
	db *gorm.DB
}

func NewOrganizationRepository() OrganizationRepository {
	return &organizationRepositoryImpl{
		db: db.DB,
	}
}

func (o organizationRepositoryImpl) CreateOrganization(org *models.Organization) error {
	res := o.db.Create(org)
	if res.Error != nil {
		return fmt.Errorf("create organization failed: %w", res.Error)
	}
	return nil
}

func (o organizationRepositoryImpl) UpdateOrganization(org models.Organization) error {
	res := o.db.Model(&models.Organization{}).
		Where("id = ?", org.ID).
		Updates(org)
	if res.Error != nil {
		return fmt.Errorf("update organization failed: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (o organizationRepositoryImpl) DeleteOrganization(id int64) error {
	// 开启事务
	tx := o.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("begin transaction failed: %w", tx.Error)
	}

	// 使用事务递归删除项目及其子项目
	if err := o.deleteOrganizationWithChildren(tx, id); err != nil {
		tx.Rollback() // 发生错误时回滚事务
		return err
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("commit transaction failed: %w", err)
	}

	return nil
}

func (o organizationRepositoryImpl) deleteOrganizationWithChildren(tx *gorm.DB, orgId int64) error {
	// 查询所有子项目
	var childrenIds []int64
	if err := tx.Model(&models.Organization{}).Where("parent_id = ?", orgId).Pluck("id", &childrenIds).Error; err != nil {
		return fmt.Errorf("delete organization failed: %w", err)
	}

	// 递归删除每个子组织
	for _, childId := range childrenIds {
		if err := o.deleteOrganizationWithChildren(tx, childId); err != nil {
			return err
		}
	}

	// 删除当前组织
	if err := tx.Delete(&models.Organization{}, "id = ?", orgId).Error; err != nil {
		return fmt.Errorf("delete organization failed: %w", orgId, err)
	}

	return nil
}

func (o organizationRepositoryImpl) GetOrganizationById(id int64) (*models.Organization, error) {
	var org models.Organization
	result := o.db.Where("id = ?", id).First(&org)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到项目
		}
		return nil, fmt.Errorf("查询项目失败: %w", result.Error)
	}

	// 查询子项目
	if err := o.loadChildOrganizations(&org); err != nil {
		return nil, fmt.Errorf("加载子项目失败: %w", err)
	}

	return &org, nil
}

func (r *organizationRepositoryImpl) loadChildOrganizations(org *models.Organization) error {
	var children []*models.Organization
	result := r.db.Where("parent_id = ?", org.ID).Find(&children)
	if result.Error != nil {
		return fmt.Errorf("查询子项目失败: %w", result.Error)
	}

	// 递归加载每个子项目的子项目
	for i := range children {
		if err := r.loadChildOrganizations(children[i]); err != nil {
			return err
		}
	}

	org.ChildOrganizations = children
	return nil
}

func (o organizationRepositoryImpl) ListOrganization(req models.ListOrganizationRequest) ([]models.Organization, int64, error) {
	var org []models.Organization
	var total int64
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	query := o.db.Model(&models.Organization{})

	if len(req.OrgIds) != 0 {
		query = query.Where("id in (?)", req.OrgIds)
	}

	if req.ParentId != 0 {
		query = query.Where("parent_id = ?", req.ParentId)
	}

	if req.ID != 0 {
		query = query.Where("id = ?", req.ID)
	}

	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}

	if req.RootOnly {
		query = query.Where("depth = 0")
	}

	query = query.Where("is_deleted = ?", 1)

	// 计算总记录数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("计算组织总数失败: %w", err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	result := query.Order("created_time DESC").Offset(offset).Limit(req.PageSize).Find(&org)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("查询组织列表失败: %w", result.Error)
	}

	for i := range org {
		if err := o.loadChildOrganizations(&org[i]); err != nil {
			return nil, 0, fmt.Errorf("加载子项目失败: %w", err)
		}
	}

	return org, total, nil
}

func (o organizationRepositoryImpl) ListOrganizationByIds(int64s []int64) ([]int64, error) {
	//TODO implement me
	panic("implement me")
}
