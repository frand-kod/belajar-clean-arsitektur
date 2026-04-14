package app

import (
	"belajar-clean-arsitektur/internal/delivery/http"
	"belajar-clean-arsitektur/internal/infrastructure/database"
	"github.com/gin-gonic/gin"
	"log"
)

func Run() {
	// 1. Konek Database
	db, err := database.NewMySQLConnection()
	if err != nil {
		log.Fatalf("Gagal inisialisasi database: %v", err)
	}
	log.Println("Database Connected...")

	// 2. Rakit Container (DI)
	container := NewContainer(db)
	log.Printf("Modules Initialized. Handler at: %p", container.UserHandler)

	// 3. Setup Web Server
	r := gin.Default()

	// 4. Daftarkan Routes
	http.MapRoutes(r, container)

	// 5. Jalankan!
	log.Println("Server starts on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server gagal jalan: %v", err)
	}
}
