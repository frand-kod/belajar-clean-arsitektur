package app

import (
	"belajar-clean-arsitektur/internal/delivery/http/handler"
	"belajar-clean-arsitektur/internal/provider"
	"database/sql"
)

type Container struct {
	// list container yang akan di muat

	UserHandler *handler.UserHandler
	// ProductHandler *handler.ProductHandler
}

func NewContainer(db *sql.DB) *Container {
	userHandler := provider.ProvideUserModule(db)
	return &Container{
		UserHandler: userHandler,
		//ProducHandler:productHandler
	}
}
func (c *Container) GetUserHandler() *handler.UserHandler {
	return c.UserHandler
}
