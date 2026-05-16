package main

// @title semillApp Backend API
// @version 1.0
// @description API for managing churches, programs, groups, and sessions for semillApp.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

import (
	"context"
	"log"
	"net/http"

	"semillapp-backend/internal/api/routes"
	"semillapp-backend/internal/config"
	"semillapp-backend/internal/storage"
)

func main() {
	// 1. Cargar Configuración
	cfg := config.LoadConfig()
	log.Printf("Starting server on port %s", cfg.Port)

	// 2. Inicializar Conexiones
	ctx := context.Background()
	db, err := storage.NewPostgresDB(ctx, cfg.SupabaseDBUrl)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Successfully connected to Supabase PostgreSQL!")
	
	// Configurar router (las dependencias se inyectan dentro temporalmente)
	mux := routes.SetupRouter(db.Pool)

	// 3. Arrancar el Servidor
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatalf("Error starting server: %s", err)
	}
}
