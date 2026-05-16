package domain

// ContextKey define un tipo seguro para las claves inyectadas en el context.Context.
type ContextKey string

const (
	// UserIDKey es la clave utilizada para almacenar el ID del usuario autenticado.
	UserIDKey ContextKey = "user_id"

	// OrganizationIDKey es la clave utilizada para almacenar el ID de la organización.
	OrganizationIDKey ContextKey = "organization_id"

	// RoleKey almacena el rol del usuario dentro de la organización.
	RoleKey ContextKey = "role"
)
