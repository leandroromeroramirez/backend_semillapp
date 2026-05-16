package repository

import (
	"context"
	"errors"

	"semillapp-backend/internal/domain"
)

// UserRepository define la interfaz para interactuar con los datos de usuarios
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
}

// userRepository implementa UserRepository (Mock inicial)
type userRepository struct {
	// Aquí inyectaríamos la conexión a MongoDB (ej. *mongo.Collection)
}

// NewUserRepository crea una nueva instancia de UserRepository
func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	// TODO: Implementar consulta a la base de datos
	return nil, errors.New("not implemented")
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	// TODO: Implementar inserción en la base de datos
	return errors.New("not implemented")
}
