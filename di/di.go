package di

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"clinicapi/handlers"
	"clinicapi/repositories"
	"clinicapi/services"
	"os"
)

type Container struct {
	DB       *sqlx.DB
	Repos    *repositories.Repositories
	Services *services.Services
	Handlers *handlers.Handler
}

func Init() (*Container, error) {
	db, err := sqlx.Connect("postgres", os.Getenv("DB_STRING"))
	if err != nil {
		return nil, err
	}

	repos := repositories.NewRepositories(db)
	services := services.NewServices(repos)
	handler := handlers.NewHandler(services)

	return &Container{
		DB:       db,
		Repos:    repos,
		Services: services,
		Handlers: handler,
	}, nil
}
