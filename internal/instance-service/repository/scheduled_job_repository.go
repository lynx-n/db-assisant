package repository

import (
	"errors"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/middlerware/db"

	"gorm.io/gorm"
)

type ScheduledJobRepository interface {
	ListJobs(page, pageSize int) ([]model.ScheduledJob, int, error)
	GetJob(id int64) (*model.ScheduledJob, error)
	GetJobByHandler(handlerKey string) (*model.ScheduledJob, error)
	CreateJob(job *model.ScheduledJob) error
	UpdateJob(job *model.ScheduledJob) error
	DeleteJob(id int64) error

	ListDueJobs(now time.Time, limit int) ([]model.ScheduledJob, error)
	ClaimJob(id int64, now, next time.Time) (bool, error)
	FinishJob(id int64, status, message string, at time.Time) error
	SkipJob(id int64, next time.Time, reason string) error
	HasRunningRun(jobID int64) (bool, error)

	CreateRun(run *model.ScheduledJobRun) error
	UpdateRun(run *model.ScheduledJobRun) error
	ListJobRuns(jobID int64, page, pageSize int) ([]model.ScheduledJobRun, int, error)
}

type scheduledJobRepositoryImpl struct {
	db *gorm.DB
}

func NewScheduledJobRepository() ScheduledJobRepository {
	return &scheduledJobRepositoryImpl{db: db.DB}
}

func (r *scheduledJobRepositoryImpl) ListJobs(page, pageSize int) ([]model.ScheduledJob, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var total int64
	if err := r.db.Model(&model.ScheduledJob{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var jobs []model.ScheduledJob
	if err := r.db.Order("id asc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&jobs).Error; err != nil {
		return nil, 0, err
	}
	return jobs, int(total), nil
}

func (r *scheduledJobRepositoryImpl) GetJob(id int64) (*model.ScheduledJob, error) {
	var job model.ScheduledJob
	err := r.db.First(&job, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *scheduledJobRepositoryImpl) GetJobByHandler(handlerKey string) (*model.ScheduledJob, error) {
	var job model.ScheduledJob
	err := r.db.Where("handler_key = ?", handlerKey).First(&job).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *scheduledJobRepositoryImpl) CreateJob(job *model.ScheduledJob) error {
	return r.db.Create(job).Error
}

func (r *scheduledJobRepositoryImpl) UpdateJob(job *model.ScheduledJob) error {
	return r.db.Save(job).Error
}

func (r *scheduledJobRepositoryImpl) DeleteJob(id int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("job_id = ?", id).Delete(&model.ScheduledJobRun{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.ScheduledJob{}, id).Error
	})
}

func (r *scheduledJobRepositoryImpl) ListDueJobs(now time.Time, limit int) ([]model.ScheduledJob, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var jobs []model.ScheduledJob
	err := r.db.Where("enabled = ? AND next_run_at IS NOT NULL AND next_run_at <= ?", true, now).
		Order("next_run_at asc").Limit(limit).Find(&jobs).Error
	return jobs, err
}

func (r *scheduledJobRepositoryImpl) ClaimJob(id int64, now, next time.Time) (bool, error) {
	result := r.db.Model(&model.ScheduledJob{}).
		Where("id = ? AND enabled = ? AND next_run_at IS NOT NULL AND next_run_at <= ?", id, true, now).
		Updates(map[string]any{
			"next_run_at": next,
			"last_run_at": now,
			"last_status": model.ScheduledJobStatusRunning,
			"last_error":  "",
			"updated_at":  now,
		})
	return result.RowsAffected > 0, result.Error
}

func (r *scheduledJobRepositoryImpl) FinishJob(id int64, status, message string, at time.Time) error {
	return r.db.Model(&model.ScheduledJob{}).Where("id = ?", id).Updates(map[string]any{
		"last_status": status,
		"last_error":  message,
		"last_run_at": at,
		"updated_at":  time.Now(),
	}).Error
}

func (r *scheduledJobRepositoryImpl) SkipJob(id int64, next time.Time, reason string) error {
	return r.db.Model(&model.ScheduledJob{}).Where("id = ?", id).Updates(map[string]any{
		"next_run_at": next,
		"last_status": model.ScheduledJobStatusSkipped,
		"last_error":  reason,
		"updated_at":  time.Now(),
	}).Error
}

func (r *scheduledJobRepositoryImpl) HasRunningRun(jobID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.ScheduledJobRun{}).
		Where("job_id = ? AND status = ?", jobID, model.ScheduledJobStatusRunning).
		Count(&count).Error
	return count > 0, err
}

func (r *scheduledJobRepositoryImpl) CreateRun(run *model.ScheduledJobRun) error {
	return r.db.Create(run).Error
}

func (r *scheduledJobRepositoryImpl) UpdateRun(run *model.ScheduledJobRun) error {
	return r.db.Save(run).Error
}

func (r *scheduledJobRepositoryImpl) ListJobRuns(jobID int64, page, pageSize int) ([]model.ScheduledJobRun, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	query := r.db.Model(&model.ScheduledJobRun{}).Where("job_id = ?", jobID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var runs []model.ScheduledJobRun
	if err := query.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&runs).Error; err != nil {
		return nil, 0, err
	}
	return runs, int(total), nil
}
