# Diseño Técnico: Esquema de Credenciales

## Ficheros Afectados
- [MODIFY] `db/migrations/001_initial_schema.sql`: Modificación de la tabla `users` para incluir `email` y `password_hash`. (Al estar en versión inicial 001, extenderemos la definición directamente antes de crear un nuevo archivo de migración, ya que el proyecto apenas está estableciendo sus cimientos).
- [MODIFY] `internal/domain/models.go`: Actualización del struct `User` (o creación de `UserCredential` si se decidiera separar, pero se unificará en `User` por simplicidad).

## Contratos y Datos
Se agregarán las columnas a la tabla `users`:
```sql
email TEXT UNIQUE NOT NULL,
password_hash TEXT NOT NULL
```

El modelo en Go se actualizará a:
```go
type User struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"` // JSON ignore por seguridad
	FullName     string    `json:"full_name" db:"full_name"`
	AvatarURL    *string   `json:"avatar_url" db:"avatar_url"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
```

## Control de Errores y Seguridad
- El campo `password_hash` nunca debe enviarse al cliente web/móvil en la serialización JSON, por lo que usará el tag `json:"-"`.
- Constraint SQL `UNIQUE` sobre el `email` para evitar duplicados.

## Alternativas Descartadas
- Crear una tabla `user_credentials` separada (`user_id`, `password_hash`). Se descarta por el momento para mantener la simplicidad del join, dado que la relación es estrictamente 1:1 y el sistema no requiere múltiples métodos de autenticación desconectados del perfil principal por ahora.
