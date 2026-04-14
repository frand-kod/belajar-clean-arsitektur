package provider

import (
	"belajar-clean-arsitektur/internal/delivery/http/handler"
	"belajar-clean-arsitektur/internal/repository/mysql"
	"belajar-clean-arsitektur/internal/usecase"
	"database/sql"
)

func ProvideUserModule(db *sql.DB) *handler.UserHandler {
	repo := mysql.NewUserRepo(db)
	usecase := usecase.NewUserUsecase(repo)
	return handler.NewUserHandler(usecase)

}
