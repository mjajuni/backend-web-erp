package handlers

import (
	"time"

	"backend-api-erp/internal/domain"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ApprovalHandler struct{ db *gorm.DB }

func NewApprovalHandler(db *gorm.DB) *ApprovalHandler { return &ApprovalHandler{db} }

type noteReq struct{ Notes string }

func (h *ApprovalHandler) PB1Approve(c *fiber.Ctx) error {
	return h.transition(c, 1, "APPROVED", "UNDER_REVIEW_PB2", 2)
}
func (h *ApprovalHandler) PB1Return(c *fiber.Ctx) error {
	return h.transition(c, 1, "RETURNED", "NEEDS_REVISION", 0)
}
func (h *ApprovalHandler) PB2Approve(c *fiber.Ctx) error {
	return h.transition(c, 2, "APPROVED", "UNDER_REVIEW_BO", 3)
}
func (h *ApprovalHandler) PB2Return(c *fiber.Ctx) error {
	return h.transition(c, 2, "RETURNED", "NEEDS_REVISION", 0)
}
func (h *ApprovalHandler) BOApprove(c *fiber.Ctx) error {
	return h.transition(c, 3, "APPROVED", "APPROVED_FINAL", 0)
}
func (h *ApprovalHandler) BOReject(c *fiber.Ctx) error {
	return h.transition(c, 3, "REJECTED", "REJECTED", 0)
}

func (h *ApprovalHandler) transition(c *fiber.Ctx, step int, decision, nextStatus string, nextStep int) error {
	var req domain.Request
	if err := h.db.Preload("Steps").First(&req, c.Params("id")).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	if req.CurrentStep != step && step != 3 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid step"})
	}
	var body noteReq
	_ = c.BodyParser(&body)
	now := time.Now()
	err := h.db.Transaction(func(tx *gorm.DB) error {
		var st domain.ApprovalStep
		if err := tx.Where("request_id=? AND step_order=?", req.ID, step).First(&st).Error; err != nil {
			st = domain.ApprovalStep{RequestID: req.ID, StepOrder: step, ApproverRole: stepRole(step)}
		}
		st.Decision, st.DecisionAt, st.Notes = decision, &now, body.Notes
		if err := tx.Save(&st).Error; err != nil {
			return err
		}

		req.Status, req.CurrentStep = nextStatus, nextStep
		if nextStatus == "APPROVED_FINAL" {
			req.FinalizedAt = &now
		}
		return tx.Save(&req).Error
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(req)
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
