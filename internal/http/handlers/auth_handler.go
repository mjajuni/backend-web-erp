package handlers

import (
	"time"

	"backend-api-erp/internal/config"
	"backend-api-erp/internal/domain"
	"backend-api-erp/internal/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg config.Config
}

func NewAuthHandler(db *gorm.DB, cfg config.Config) *AuthHandler { return &AuthHandler{db, cfg} }

type loginReq struct{ Email, Password string }

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var in loginReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	var u domain.User
	if err := h.db.Where("email = ? AND is_active = 1", in.Email).First(&u).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}
	// TODO: verifikasi bcrypt: in.Password vs u.PasswordHash
	tok, _ := utils.Sign(h.cfg.JWTSecret, u.ID, u.Role, u.CompanyID, 8*time.Hour)
	return c.JSON(fiber.Map{"token": tok, "user": fiber.Map{"id": u.ID, "name": u.Name, "role": u.Role}})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"user_id": c.Locals("uid"),
		"role":    c.Locals("role"),
		"company": c.Locals("company"),
	})
}
