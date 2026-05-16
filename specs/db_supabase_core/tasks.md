# Tareas: db_supabase_core

- [x] T1 — Descargar e instalar el driver de PostgreSQL (`go get github.com/jackc/pgx/v5/pgxpool`).
- [x] T2 — Definir `ErrNotFound`, `ErrUnauthorized` y `ErrConflict` en `internal/domain/errors.go`. Cubre: R2.
- [x] T3 — Declarar todos los structs (Organization, User, Group, etc.) en `internal/domain/models.go`. Cubre: R1.
- [x] T4 — Actualizar `internal/config/config.go` para parsear `SUPABASE_DB_URL`. Cubre: R3.
- [x] T5 — Implementar la conexión y Ping en `internal/storage/postgres.go`. Cubre: R3, R4, R5.
- [x] T6 — Crear script `db/migrations/001_initial_schema.sql` con el modelo ER y RLS. Cubre: R5.
- [x] T7 — Escribir pruebas unitarias en `internal/storage/postgres_test.go` verificando que un URL inválido retorne error sin hacer `panic()`. Cubre: R4.
