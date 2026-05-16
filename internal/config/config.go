package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config almacena la configuración de la aplicación
type Config struct {
	Port          string
	SupabaseDBUrl string
}

// LoadConfig lee la configuración de las variables de entorno
func LoadConfig() *Config {
	_ = godotenv.Load() // Ignoramos el error si no existe el archivo .env

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbUrl := os.Getenv("SUPABASE_DB_URL")
	if dbUrl == "" {
		dbUrl = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	}

	return &Config{
		Port:          port,
		SupabaseDBUrl: dbUrl,
	}
}
