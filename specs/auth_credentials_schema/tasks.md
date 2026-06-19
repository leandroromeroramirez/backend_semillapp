# Tareas de Implementación

- [x] T1 — Modificar `db/migrations/001_initial_schema.sql` agregando `email` y `password_hash` a la tabla `users`. Cubre: R1, R2, R3.
- [x] T2 — Actualizar el struct `User` en `internal/domain/models.go` con los campos `Email` y `PasswordHash`, este último con el tag `json:"-"`. Cubre: R1, R4.
- [x] T3 — Validar que el servidor compile y los tests pasen con la nueva estructura de dominio sin afectar código existente. Cubre: R4.
