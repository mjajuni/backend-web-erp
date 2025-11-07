package handlers

import (
	"time"

	"backend-api-erp/internal/domain"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type RequestHandler struct{ db *gorm.DB }

func NewRequestHandler(db *gorm.DB) *RequestHandler { return &RequestHandler{db} }

func (h *RequestHandler) Mine(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint64)
	var rows []domain.Request
	h.db.
		Preload("Applicant").
		Preload("Company").
		Where("applicant_id = ?", uid).
		Order("id desc").
		Find(&rows)
	return c.JSON(rows)
}

func (h *RequestHandler) Inbox(c *fiber.Ctx) error {
	role := c.Locals("role").(string)
	var rows []domain.Request

	q := h.db.
		Preload("Applicant"). // <-- tambah ini
		Preload("Company").   // <-- tambah ini
		Order("id DESC")      // optional biar konsisten

	switch role {
	case "PB1":
		q = q.Where("status IN ('SUBMITTED','UNDER_REVIEW_PB1')")
	case "PB2":
		q = q.Where("status IN ('UNDER_REVIEW_PB2')")
	case "BO":
		q = q.Where("status IN ('UNDER_REVIEW_BO')")
	default:
		return c.JSON([]domain.Request{})
	}

	if err := q.Find(&rows).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(rows)
}

func (h *RequestHandler) Create(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint64)
	var in struct {
		Title, Description, Currency, PreApprovalRef string
		Amount                                       float64
		CompanyID                                    uint64
	}
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	req := domain.Request{
		RequestNo:      time.Now().Format("REQ20060102150405"),
		ApplicantID:    uid,
		CompanyID:      in.CompanyID,
		Title:          in.Title,
		Description:    in.Description,
		Amount:         in.Amount,
		Currency:       ifEmpty(in.Currency, "IDR"),
		PreApprovalRef: in.PreApprovalRef,
		Status:         "DRAFT",
		CurrentStep:    0,
	}
	if err := h.db.Create(&req).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(req)
}

func (h *RequestHandler) Detail(c *fiber.Ctx) error {
	var req domain.Request
	if err := h.db.
		Preload("Applicant"). // <-- tambah ini
		Preload("Company").   // <-- tambah ini
		Preload("Steps").
		First(&req, c.Params("id")).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(req)
}

func (h *RequestHandler) Update(c *fiber.Ctx) error {
	var req domain.Request
	if err := h.db.First(&req, c.Params("id")).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	if req.Status != "DRAFT" && req.Status != "NEEDS_REVISION" {
		return c.Status(400).JSON(fiber.Map{"error": "cannot edit at this status"})
	}
	var in struct {
		Title, Description, Currency, PreApprovalRef string
		Amount                                       float64
	}
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	req.Title, req.Description, req.Currency, req.PreApprovalRef, req.Amount =
		in.Title, in.Description, ifEmpty(in.Currency, "IDR"), in.PreApprovalRef, in.Amount
	if err := h.db.Save(&req).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(req)
}

func (h *RequestHandler) Submit(c *fiber.Ctx) error {
	var req domain.Request
	if err := h.db.First(&req, c.Params("id")).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	if req.PreApprovalRef == "" {
		return c.Status(400).JSON(fiber.Map{"error": "preApprovalRef required"})
	}
	if req.Status != "DRAFT" && req.Status != "NEEDS_REVISION" {
		return c.Status(400).JSON(fiber.Map{"error": "invalid status"})
	}
	now := time.Now()
	req.Status, req.CurrentStep, req.SubmittedAt = "UNDER_REVIEW_PB1", 1, &now
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&req).Error; err != nil {
			return err
		}
		step := domain.ApprovalStep{RequestID: req.ID, StepOrder: 1, ApproverRole: "PB1", Decision: "PENDING"}
		return tx.Create(&step).Error
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(req)
}

func (h *RequestHandler) UploadAttachment(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"info": "implement multipart upload + storage path"})
}

func ifEmpty(v, d string) string {
	if v == "" {
		return d
	}
	return v
}
