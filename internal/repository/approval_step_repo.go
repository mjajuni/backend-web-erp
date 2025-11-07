package repository

import (
	"backend-api-erp/internal/domain"

	"gorm.io/gorm"
)

type ApprovalStepRepository interface {
	FindByRequestAndOrder(requestID uint64, stepOrder int) (*domain.ApprovalStep, error)
	Upsert(step *domain.ApprovalStep) error
	Create(step *domain.ApprovalStep) error
	WithTx(tx *gorm.DB) ApprovalStepRepository
}

type stepRepo struct{ db *gorm.DB }

func NewApprovalStepRepository(db *gorm.DB) ApprovalStepRepository { return &stepRepo{db} }

func (r *stepRepo) WithTx(tx *gorm.DB) ApprovalStepRepository { return &stepRepo{db: tx} }

func (r *stepRepo) FindByRequestAndOrder(requestID uint64, stepOrder int) (*domain.ApprovalStep, error) {
	var s domain.ApprovalStep
	if err := r.db.Where("request_id=? AND step_order=?", requestID, stepOrder).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *stepRepo) Upsert(s *domain.ApprovalStep) error { return r.db.Save(s).Error }

func (r *stepRepo) Create(s *domain.ApprovalStep) error { return r.db.Create(s).Error }
