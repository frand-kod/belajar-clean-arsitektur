package http

import (
	"belajar-clean-arsitektur/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

// Ini adalah "Kontrak". Siapapun yang mau pakai MapRoutes
// harus punya fungsi GetUserHandler.
type AppContainer interface {
	GetUserHandler() *handler.UserHandler
	// Besok tinggal tambah: GetProductHandler() *handler.ProductHandler
}

func MapRoutes(r *gin.Engine, container AppContainer) {
	//grouping api
	userHandler := container.GetUserHandler()
	v1 := r.Group("/api/v1")
	{
		// endpoint definition
		// arahkan endpoint ke handler nya

		v1.POST("/users", userHandler.Create)
		v1.GET("/users/:id", userHandler.GetByID)
		v1.GET("/users", userHandler.GetAllUsers)
		v1.PUT("/users/:id", userHandler.Update)
		v1.DELETE("/users/:id", userHandler.Delete)
		v1.DELETE("/users", userHandler.Purge)

	}

}
