package service

import (
	"errors"
	"time"

	"backend-api-erp/internal/domain"
	"backend-api-erp/internal/repository"

	"gorm.io/gorm"
)

type RequestService interface {
	ListMine(applicantID uint64) ([]domain.Request, error)
	ListInbox(role string) ([]domain.Request, error)
	CreateDraft(in CreateRequestInput) (*domain.Request, error)
	UpdateDraft(id uint64, in UpdateRequestInput) (*domain.Request, error)
	Submit(id uint64) (*domain.Request, error)
	FindByID(id uint64) (*domain.Request, error)
}

type CreateRequestInput struct {
	ApplicantID    uint64
	CompanyID      uint64
	Title          string
	Description    string
	Amount         float64
	Currency       string
	PreApprovalRef string
}

type UpdateRequestInput struct {
	Title          string
	Description    string
	Amount         float64
	Currency       string
	PreApprovalRef string
}

type requestSvc struct {
	db    *gorm.DB
	reqs  repository.RequestRepository
	steps repository.ApprovalStepRepository
	audit repository.AuditLogRepository
}

func NewRequestService(db *gorm.DB, reqs repository.RequestRepository, steps repository.ApprovalStepRepository, audit repository.AuditLogRepository) RequestService {
	return &requestSvc{db: db, reqs: reqs, steps: steps, audit: audit}
}

func (s *requestSvc) ListMine(applicantID uint64) ([]domain.Request, error) {
	return s.reqs.ListMine(applicantID)
}
func (s *requestSvc) ListInbox(role string) ([]domain.Request, error) {
	return s.reqs.ListInbox(role)
}

func (s *requestSvc) CreateDraft(in CreateRequestInput) (*domain.Request, error) {
	req := &domain.Request{
		RequestNo:      time.Now().Format("REQ20060102150405"),
		ApplicantID:    in.ApplicantID,
		CompanyID:      in.CompanyID,
		Title:          in.Title,
		Description:    in.Description,
		Amount:         in.Amount,
		Currency:       ifEmpty(in.Currency, "IDR"),
		PreApprovalRef: in.PreApprovalRef,
		Status:         "DRAFT",
		CurrentStep:    0,
	}
	return req, s.reqs.Create(req)
}

func (s *requestSvc) UpdateDraft(id uint64, in UpdateRequestInput) (*domain.Request, error) {
	cur, err := s.reqs.FindByID(id)
	if err != nil {
		return nil, err
	}
	if cur.Status != "DRAFT" && cur.Status != "NEEDS_REVISION" {
		return nil, errors.New("cannot edit at this status")
	}
	cur.Title = in.Title
	cur.Description = in.Description
	cur.Amount = in.Amount
	cur.Currency = ifEmpty(in.Currency, "IDR")
	cur.PreApprovalRef = in.PreApprovalRef
	return cur, s.reqs.Update(cur)
}

func (s *requestSvc) Submit(id uint64) (*domain.Request, error) {
	cur, err := s.reqs.FindByID(id)
	if err != nil {
		return nil, err
	}
	if cur.PreApprovalRef == "" {
		return nil, errors.New("preApprovalRef required")
	}
	if cur.Status != "DRAFT" && cur.Status != "NEEDS_REVISION" {
		return nil, errors.New("invalid status")
	}
	now := time.Now()

	err = s.db.Transaction(func(tx *gorm.DB) error {
		reqRepo := s.reqs.WithTx(tx)
		stepRepo := s.steps.WithTx(tx)
		auditRepo := s.audit.WithTx(tx)

		cur.Status = "UNDER_REVIEW_PB1"
		cur.CurrentStep = 1
		cur.SubmittedAt = &now
		if err := reqRepo.Update(cur); err != nil {
			return err
		}

		// ensure step1 exists or create
		st := &domain.ApprovalStep{RequestID: cur.ID, StepOrder: 1, ApproverRole: "PB1", Decision: "PENDING"}
		if err := stepRepo.Create(st); err != nil { /* ignore dup key */
		}

		_ = auditRepo.Add(&domain.AuditLog{
			RequestID: cur.ID, Action: "SUBMIT", FromStatus: "DRAFT", ToStatus: "UNDER_REVIEW_PB1",
			CreatedAt: now,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cur, nil
}

func (s *requestSvc) FindByID(id uint64) (*domain.Request, error) {
	return s.reqs.FindByID(id)
}

func ifEmpty(v, d string) string {
	if v == "" {
		return d
	}
	return v
}
