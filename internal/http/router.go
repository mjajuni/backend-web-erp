package http

import (
	"backend-api-erp/internal/config"
	"backend-api-erp/internal/http/handlers"
	mw "backend-api-erp/internal/http/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/gorm"
)

func NewRouter(gdb *gorm.DB, cfg config.Config) *fiber.App {
	app := fiber.New()

	// ✅ PASANG CORS PALING AWAL
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000", // frontend Next.js
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))

	app.Use(recover.New(), logger.New())

	auth := handlers.NewAuthHandler(gdb, cfg)
	req := handlers.NewRequestHandler(gdb)
	apr := handlers.NewApprovalHandler(gdb)

	app.Post("/api/auth/login", auth.Login)

	api := app.Group("/api", mw.JWTAuth(cfg))
	api.Get("/me", auth.Me)

	reqs := api.Group("/requests")
	reqs.Get("/mine", req.Mine)
	reqs.Get("/inbox", req.Inbox)
	reqs.Post("/", mw.RequireRole("APPLICANT"), req.Create)
	reqs.Get("/:id", req.Detail)
	reqs.Put("/:id", mw.RequireRole("APPLICANT"), req.Update)
	reqs.Post("/:id/submit", mw.RequireRole("APPLICANT"), req.Submit)
	reqs.Post("/:id/attachments", req.UploadAttachment)

	aprv := api.Group("/approvals")
	aprv.Post("/:id/pb1/approve", mw.RequireRole("PB1"), apr.PB1Approve)
	aprv.Post("/:id/pb1/return", mw.RequireRole("PB1"), apr.PB1Return)
	aprv.Post("/:id/pb2/approve", mw.RequireRole("PB2"), apr.PB2Approve)
	aprv.Post("/:id/pb2/return", mw.RequireRole("PB2"), apr.PB2Return)
	aprv.Post("/:id/bo/approve", mw.RequireRole("BO"), apr.BOApprove)
	aprv.Post("/:id/bo/reject", mw.RequireRole("BO"), apr.BOReject)

	return app
}
