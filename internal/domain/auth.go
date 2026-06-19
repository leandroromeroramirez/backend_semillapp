package domain

import (
	"context"
	"errors"
)

// Errores de dominio para autenticación
var (
	ErrInvalidCredentials = errors.New("credenciales inválidas")
	ErrMissingFields      = errors.New("campos obligatorios faltantes")
)

// LoginRequest encapsula los datos necesarios para autenticar un usuario.
type LoginRequest struct {
	UserName string `json:"user_name" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse encapsula los datos retornados tras un inicio de sesión exitoso.
type AuthResponse struct {
	Token string `json:"token"`
}

// AuthService define el puerto primario (casos de uso) para la autenticación.
type AuthService interface {
	// Login valida las credenciales y devuelve un token JWT en caso de éxito.
	// Si las credenciales son inválidas, devuelve ErrInvalidCredentials.
	Login(ctx context.Context, userName, password string) (string, error)
}
