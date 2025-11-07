package main

import (
	"log"

	"backend-api-erp/internal/config"
	"backend-api-erp/internal/db"
	httpapi "backend-api-erp/internal/http" // <-- pakai router kamu
)

func main() {
	cfg := config.Load()

	gdb, err := db.Open(cfg.ConnectionString)
	if err != nil {
		log.Fatalf("DB connect error: %v", err)
	}

	app := httpapi.NewRouter(gdb, cfg)

	// (opsional) lihat daftar route untuk verifikasi
	for _, r := range app.GetRoutes() {
		log.Printf("%s %s", r.Method, r.Path)
	}

	log.Printf("API listening on :%s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
