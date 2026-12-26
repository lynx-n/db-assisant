package repository

import (
	"DBAssistant/internal/ticketService/model"
	"gorm.io/gorm"
)

// TicketRepository 处理工单数据的存储和检索
type TicketRepository struct {
	db *gorm.DB
}

// NewTicketRepository 创建一个新的TicketRepository实例
func NewTicketRepository(db *gorm.DB) *TicketRepository {
	return &TicketRepository{
		db: db,
	}
}

// Create 创建新工单
func (r *TicketRepository) Create(ticket *model.Ticket) (*model.Ticket, error) {
	err := r.db.Create(ticket).Error
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

// GetByID 根据ID获取工单
func (r *TicketRepository) GetByID(id uint64) (*model.Ticket, error) {
	var ticket model.Ticket
	err := r.db.First(&ticket, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &ticket, nil
}

// List 获取工单列表
func (r *TicketRepository) List(conditions map[string]interface{}) ([]*model.Ticket, error) {
	var tickets []*model.Ticket

	query := r.db.Model(&model.Ticket{})

	// 添加查询条件
	for key, value := range conditions {
		query = query.Where(key+" = ?", value)
	}

	// 按创建时间倒序排序
	query = query.Order("created_at DESC")

	err := query.Find(&tickets).Error
	if err != nil {
		return nil, err
	}

	return tickets, nil
}

// Update 更新工单
func (r *TicketRepository) Update(ticket *model.Ticket) error {
	return r.db.Save(ticket).Error
}

// Delete 删除工单
func (r *TicketRepository) Delete(id uint64) error {
	return r.db.Delete(&model.Ticket{}, id).Error
}
