package repository

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/pkg/middlerware/db"
	"fmt"
	"gorm.io/gorm"
)

type MenuRepository interface {
	CreateMenu(Menu *models.Menu) error
	UpdateMenu(Menu *models.Menu) error
	DeleteMenu(id int64) error
	GetMenuById(id int64) (*models.Menu, error)
	ListMenu(req models.ListMenuRequest) ([]models.Menu, int64, error)
	ListMenuByIds([]int64) ([]models.Menu, error)
}

type MenuRepositoryImpl struct {
	db *gorm.DB
}

func NewMenuRepository() MenuRepository {
	return &MenuRepositoryImpl{
		db: db.DB,
	}
}

func (o MenuRepositoryImpl) CreateMenu(menu *models.Menu) error {
	res := o.db.Create(menu)
	if res.Error != nil {
		return fmt.Errorf("create Menu failed: %w", res.Error)
	}
	return nil
}

func (o MenuRepositoryImpl) UpdateMenu(menu *models.Menu) error {
	res := o.db.Model(&models.Menu{}).
		Where("id = ?", menu.ID).
		Updates(menu)
	if res.Error != nil {
		return fmt.Errorf("update Menu failed: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (o MenuRepositoryImpl) DeleteMenu(id int64) error {
	// 开启事务
	tx := o.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("begin transaction failed: %w", tx.Error)
	}

	// 使用事务递归删除项目及其子项目
	if err := o.deleteMenuWithChildren(tx, id); err != nil {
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

func (o MenuRepositoryImpl) deleteMenuWithChildren(tx *gorm.DB, orgId int64) error {
	// 查询所有子项目
	var childrenIds []int64
	if err := tx.Model(&models.Menu{}).Where("parent_id = ?", orgId).Pluck("id", &childrenIds).Error; err != nil {
		return fmt.Errorf("delete Menu failed: %w", err)
	}

	// 递归删除每个子组织
	for _, childId := range childrenIds {
		if err := o.deleteMenuWithChildren(tx, childId); err != nil {
			return err
		}
	}

	// 删除当前组织
	if err := tx.Delete(&models.Menu{}, "id = ?", orgId).Error; err != nil {
		return fmt.Errorf("delete Menu failed: %w", orgId, err)
	}

	return nil
}

func (o MenuRepositoryImpl) GetMenuById(id int64) (*models.Menu, error) {
	var org models.Menu
	result := o.db.Where("id = ?", id).Where("is_deleted = ?", 0).First(&org)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // 未找到项目
		}
		return nil, fmt.Errorf("quert menu failed: %w", result.Error)
	}

	// 查询子项目
	if err := o.loadChildMenus(&org); err != nil {
		return nil, fmt.Errorf("load child menus failed: %w", err)
	}

	return &org, nil
}

func (r *MenuRepositoryImpl) loadChildMenus(org *models.Menu) error {
	var children []*models.Menu
	result := r.db.Where("parent_id = ?", org.ID).Find(&children)
	if result.Error != nil {
		return fmt.Errorf("load child menus failed: %w", result.Error)
	}

	// 递归加载每个子项目的子项目
	for i := range children {
		if err := r.loadChildMenus(children[i]); err != nil {
			return err
		}
	}

	org.ChildMenus = children
	return nil
}

func (o MenuRepositoryImpl) ListMenu(req models.ListMenuRequest) ([]models.Menu, int64, error) {
	var menus []models.Menu
	var total int64
	query := o.db.Model(&models.Menu{})

	if req.ID != 0 {
		query = query.Where("id = ?", req.ID)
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

	query = query.Where("is_deleted = ?", 0)

	// 计算总记录数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("get total failed: %w", err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	result := query.Order("created_time DESC").Offset(offset).Limit(req.PageSize).Find(&menus)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("查询组织列表失败: %w", result.Error)
	}

	for i := range menus {
		if err := o.loadChildMenus(&menus[i]); err != nil {
			return nil, 0, fmt.Errorf("加载子项目失败: %w", err)
		}
	}

	return menus, total, nil
}

func (o MenuRepositoryImpl) ListMenuByIds(ids []int64) ([]models.Menu, error) {
	var menus []models.Menu
	query := o.db.Model(&models.Menu{})

	query = query.Where("id in (?) ", ids)
	result := query.Order("created_time DESC").Find(&menus)
	if result.Error != nil {
		return nil, fmt.Errorf("query menus error: %w", result.Error)
	}

	return menus, nil
}
