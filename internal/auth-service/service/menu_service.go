package service

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/repository"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
	"log"
	"time"
)

type MenuService interface {
	CreateMenu(Menu *models.CreateMenuRequest) error
	UpdateMenu(Menu models.UpdateMenuRequest) error
	DeleteMenu(id int64) error
	GetMenuById(id int64) (*models.Menu, error)
	ListMenu(req models.ListMenuRequest) ([]models.Menu, int64, error)
	ListMenuByIds([]int64) ([]models.Menu, error)
}

type menuServiceImpl struct {
	menuRepository repository.MenuRepository
}

func (m menuServiceImpl) CreateMenu(req *models.CreateMenuRequest) error {
	log.Printf("create munu:%v\n")
	menu := &models.Menu{
		ID:             utils.MustGetUID(),
		Name:           req.Name,
		Code:           req.Code,
		Description:    req.Description,
		Type:           req.Type,
		ParentId:       req.ParentId,
		AncestorPath:   req.AncestorPath,
		Path:           req.Path,
		Component:      req.Component,
		Icon:           req.Icon,
		SortOrder:      req.SortOrder,
		IsVisible:      req.IsVisible,
		IsCache:        req.IsCache,
		IsAffix:        req.IsAffix,
		IsLink:         req.IsLink,
		LinkUrl:        req.LinkUrl,
		Redirect:       req.Redirect,
		PermissionCode: req.PermissionCode,
		Status:         req.Status,
		CreatedTime:    time.Now(),
		UpdatedTime:    time.Now(),
	}

	if req.ParentId != 0 {
		parentMenu, err := m.menuRepository.GetMenuById(req.ParentId)
		if err != nil {
			return err
		}

		if parentMenu == nil {
			return constant.AUTH_ERROR_MENU_NOT_FOUND
		}
	}

	return m.menuRepository.CreateMenu(menu)
}

func (m menuServiceImpl) UpdateMenu(req models.UpdateMenuRequest) error {
	log.Printf("create munu:%v\n")
	menu := &models.Menu{
		ID:             req.ID,
		Name:           req.Name,
		Code:           req.Code,
		Description:    req.Description,
		Type:           req.Type,
		ParentId:       req.ParentId,
		AncestorPath:   req.AncestorPath,
		Path:           req.Path,
		Component:      req.Component,
		Icon:           req.Icon,
		SortOrder:      req.SortOrder,
		IsVisible:      req.IsVisible,
		IsCache:        req.IsCache,
		IsAffix:        req.IsAffix,
		IsLink:         req.IsLink,
		LinkUrl:        req.LinkUrl,
		Redirect:       req.Redirect,
		PermissionCode: req.PermissionCode,
		Status:         req.Status,
		CreatedTime:    time.Now(),
		UpdatedTime:    time.Now(),
	}

	if req.ID != 0 {
		currentMenu, err := m.menuRepository.GetMenuById(req.ID)
		if err != nil {
			return err
		}

		if currentMenu == nil {
			return constant.AUTH_ERROR_MENU_NOT_FOUND
		}
	}

	if req.ParentId != 0 {
		parentMenu, err := m.menuRepository.GetMenuById(req.ParentId)
		if err != nil {
			return err
		}

		if parentMenu == nil {
			return constant.AUTH_ERROR_MENU_NOT_FOUND
		}
	}

	return m.menuRepository.UpdateMenu(menu)

}

func (m menuServiceImpl) DeleteMenu(id int64) error {
	//TODO implement me
	panic("implement me")
}

func (m menuServiceImpl) GetMenuById(id int64) (*models.Menu, error) {
	//TODO implement me
	panic("implement me")
}

func (m menuServiceImpl) ListMenu(req models.ListMenuRequest) ([]models.Menu, int64, error) {
	return m.menuRepository.ListMenu(req)
}

func (m menuServiceImpl) ListMenuByIds(ids []int64) ([]models.Menu, error) {
	return m.menuRepository.ListMenuByIds(ids)
}

func NewMenuService() MenuService {
	return &menuServiceImpl{
		menuRepository: repository.NewMenuRepository(),
	}
}
