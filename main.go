package main

import (
	"log"
	"net/http"

	"clinicapi/di"
	"clinicapi/middleware"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	container, err := di.Init()
	if err != nil {
		log.Fatalf("Failed to start: %v", err)
	}

	handlers := container.Handlers

	// Auth
	http.Handle("/login", handlers.LoginHandler)
	http.Handle("/refresh", handlers.RefreshHandler)

	// REST endpoints (secured)
	http.Handle("/customers", middleware.AuthMiddleware(
		middleware.RequireMethodPermissions(middleware.MethodPermissions{
			http.MethodGet:    {"get:customers"},
			http.MethodPost:   {"create:customer"},
			http.MethodPut:    {"update:customer"},
			http.MethodDelete: {"delete:customer"},
		})(handlers.CustomerHandler),
	))

	http.Handle("/doctors", middleware.AuthMiddleware(
		middleware.RequireMethodPermissions(middleware.MethodPermissions{
			http.MethodGet:    {"get:doctors"},
			http.MethodDelete: {"delete:doctor"},
		})(handlers.DoctorHandler),
	))

	http.Handle("/hospitals", middleware.AuthMiddleware(
		middleware.RequireMethodPermissions(middleware.MethodPermissions{
			http.MethodGet:    {"get:hospitals"},
			http.MethodPost:   {"create:hospital"},
			http.MethodPut:    {"update:hospital"},
			http.MethodDelete: {"delete:hospital"},
		})(handlers.HospitalHandler),
	))

	http.Handle("/appointments", middleware.AuthMiddleware(
		middleware.RequireMethodPermissions(middleware.MethodPermissions{
			http.MethodGet:    {"get:appointments"},
			http.MethodPost:   {"create:appointment"},
			http.MethodPut:    {"update:appointment"},
			http.MethodDelete: {"delete:appointment"},
		})(handlers.AppointmentHandler),
	))

	log.Println("Server is running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
