package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config almacena la configuración de la aplicación
type Config struct {
	Port       string
	MariaDBUrl string
}

// LoadConfig lee la configuración de las variables de entorno
func LoadConfig() *Config {
	_ = godotenv.Load() // Ignoramos el error si no existe el archivo .env

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbUrl := os.Getenv("MARIADB_DB_URL")
	if dbUrl == "" {
		dbUrl = "root:root@tcp(127.0.0.1:3306)/semillapp?parseTime=true"
	}

	return &Config{
		Port:       port,
		MariaDBUrl: dbUrl,
	}
}
