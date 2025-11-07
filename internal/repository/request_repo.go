package repository

import (
	"backend-api-erp/internal/domain"

	"gorm.io/gorm"
)

type RequestRepository interface {
	Create(req *domain.Request) error
	Update(req *domain.Request) error
	FindByID(id uint64) (*domain.Request, error)

	ListMine(applicantID uint64) ([]domain.Request, error)
	ListInbox(role string) ([]domain.Request, error)

	WithTx(tx *gorm.DB) RequestRepository
}

type requestRepo struct{ db *gorm.DB }

func NewRequestRepository(db *gorm.DB) RequestRepository { return &requestRepo{db} }

func (r *requestRepo) WithTx(tx *gorm.DB) RequestRepository { return &requestRepo{db: tx} }

func (r *requestRepo) Create(req *domain.Request) error { return r.db.Create(req).Error }

func (r *requestRepo) Update(req *domain.Request) error { return r.db.Save(req).Error }

func (r *requestRepo) FindByID(id uint64) (*domain.Request, error) {
	var m domain.Request
	if err := r.db.Preload("Steps").First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *requestRepo) ListMine(applicantID uint64) ([]domain.Request, error) {
	var rows []domain.Request
	if err := r.db.Where("applicant_id = ?", applicantID).Order("id desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *requestRepo) ListInbox(role string) ([]domain.Request, error) {
	var rows []domain.Request
	switch role {
	case "PB1":
		r.db.Where("status IN ('SUBMITTED','UNDER_REVIEW_PB1')").Find(&rows)
	case "PB2":
		r.db.Where("status = 'UNDER_REVIEW_PB2'").Find(&rows)
	case "BO":
		r.db.Where("status = 'UNDER_REVIEW_BO'").Find(&rows)
	default:
		rows = []domain.Request{}
	}
	return rows, nil
}
