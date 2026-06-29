package main

import (
	"log"
	"os"

	"github.com/adi-darmawan/consolidation-engine/config"
	"github.com/adi-darmawan/consolidation-engine/controllers"
	"github.com/adi-darmawan/consolidation-engine/models"
	"github.com/adi-darmawan/consolidation-engine/routes"
	"github.com/adi-darmawan/consolidation-engine/services"
)

func main() {
	// 1. Inisialisasi Database
	db := config.ConnectDatabase()

	// Auto Migrate Tabel (Tambahkan models.ConsolidationGroup{})
err := db.AutoMigrate(&models.Order{}, &models.ConsolidationGroup{})
if err != nil {
	log.Fatalf("Gagal melakukan migrasi database: %v", err)
}

	// 3. Dependency Injection (Merakit komponen)
	consolidationService := services.NewConsolidationService(db)
	consolidationController := controllers.NewConsolidationController(consolidationService)

	// 4. Setup Router
	r := routes.SetupRouter(consolidationController)

	// 5. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}