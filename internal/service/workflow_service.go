package service

import (
	"errors"
	"time"

	"backend-api-erp/internal/domain"
	"backend-api-erp/internal/repository"

	"gorm.io/gorm"
)

type WorkflowService interface {
	ApprovePB1(id uint64, notes string) (*domain.Request, error)
	ReturnPB1(id uint64, notes string) (*domain.Request, error)
	ApprovePB2(id uint64, notes string) (*domain.Request, error)
	ReturnPB2(id uint64, notes string) (*domain.Request, error)
	ApproveBO(id uint64, notes string) (*domain.Request, error)
	RejectBO(id uint64, notes string) (*domain.Request, error)
}

type workflowSvc struct {
	db    *gorm.DB
	reqs  repository.RequestRepository
	steps repository.ApprovalStepRepository
	audit repository.AuditLogRepository
}

func NewWorkflowService(db *gorm.DB, reqs repository.RequestRepository, steps repository.ApprovalStepRepository, audit repository.AuditLogRepository) WorkflowService {
	return &workflowSvc{db: db, reqs: reqs, steps: steps, audit: audit}
}

func (s *workflowSvc) ApprovePB1(id uint64, notes string) (*domain.Request, error) {
	return s.transition(id, 1, "APPROVED", "UNDER_REVIEW_PB2", 2, notes)
}
func (s *workflowSvc) ReturnPB1(id uint64, notes string) (*domain.Request, error) {
	return s.transition(id, 1, "RETURNED", "NEEDS_REVISION", 0, notes)
}
func (s *workflowSvc) ApprovePB2(id uint64, notes string) (*domain.Request, error) {
	return s.transition(id, 2, "APPROVED", "UNDER_REVIEW_BO", 3, notes)
}
func (s *workflowSvc) ReturnPB2(id uint64, notes string) (*domain.Request, error) {
	return s.transition(id, 2, "RETURNED", "NEEDS_REVISION", 0, notes)
}
func (s *workflowSvc) ApproveBO(id uint64, notes string) (*domain.Request, error) {
	return s.transition(id, 3, "APPROVED", "APPROVED_FINAL", 0, notes)
}
func (s *workflowSvc) RejectBO(id uint64, notes string) (*domain.Request, error) {
	return s.transition(id, 3, "REJECTED", "REJECTED", 0, notes)
}

func (s *workflowSvc) transition(id uint64, step int, decision, nextStatus string, nextStep int, notes string) (*domain.Request, error) {
	cur, err := s.reqs.FindByID(id)
	if err != nil {
		return nil, err
	}

	// validasi step aktif (kecuali BO reject/approve yang memang step 3)
	if cur.CurrentStep != step && step != 3 {
		return nil, errors.New("invalid step")
	}

	now := time.Now()
	err = s.db.Transaction(func(tx *gorm.DB) error {
		reqRepo := s.reqs.WithTx(tx)
		stepRepo := s.steps.WithTx(tx)
		auditRepo := s.audit.WithTx(tx)

		// upsert step
		st, err := stepRepo.FindByRequestAndOrder(cur.ID, step)
		if err != nil {
			st = &domain.ApprovalStep{RequestID: cur.ID, StepOrder: step, ApproverRole: stepRole(step)}
		}
		st.Decision = decision
		st.DecisionAt = &now
		st.Notes = notes
		if err := stepRepo.Upsert(st); err != nil {
			return err
		}

		// request
		cur.Status = nextStatus
		cur.CurrentStep = nextStep
		if nextStatus == "APPROVED_FINAL" {
			cur.FinalizedAt = &now
		}
		if err := reqRepo.Update(cur); err != nil {
			return err
		}

		// audit
		_ = auditRepo.Add(&domain.AuditLog{
			RequestID: cur.ID, Action: "TRANSITION",
			FromStatus: "", ToStatus: nextStatus, MetaJSON: "", CreatedAt: now,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cur, nil
}

func stepRole(step int) string {
	if step == 1 {
		return "PB1"
	}
	if step == 2 {
		return "PB2"
	}
	return "BO"
}
