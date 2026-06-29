package config

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() *gorm.DB {
	// Kunci koneksi ke PostgreSQL
	dsn := "host=localhost user=postgres password=crazyengineer dbname=consolidation_db port=5432 sslmode=disable TimeZone=Asia/Jakarta"
	
	// Membuka koneksi dengan GORM dan memasang Peredam Suara (Silent Mode)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // <-- Ini penangkal log merah berisik
	})

	if err != nil {
		log.Fatalf("Gagal konek ke database: %v", err)
	}

	DB = db
	log.Println("Database terhubung dengan sukses (Silent Mode Aktif)!")
	
	return db
}