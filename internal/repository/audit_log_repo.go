package repository

import (
	"backend-api-erp/internal/domain"

	"gorm.io/gorm"
)

type AuditLogRepository interface {
	Add(log *domain.AuditLog) error
	WithTx(tx *gorm.DB) AuditLogRepository
}

type auditRepo struct{ db *gorm.DB }

func NewAuditLogRepository(db *gorm.DB) AuditLogRepository { return &auditRepo{db} }

func (r *auditRepo) WithTx(tx *gorm.DB) AuditLogRepository { return &auditRepo{db: tx} }

func (r *auditRepo) Add(l *domain.AuditLog) error { return r.db.Create(l).Error }
