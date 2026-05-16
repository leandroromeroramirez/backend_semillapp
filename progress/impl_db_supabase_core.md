# Implementación: db_supabase_core

## Trazabilidad de Pruebas y Requerimientos (Go)
- R1 → Estructuras declaradas en `internal/domain/models.go`. (Sin lógica, puramente estructural, no requiere test unitario).
- R2 → Errores globales inmutables exportados en `internal/domain/errors.go`. (Sin lógica, definiciones globales).
- R3 → Implementado en `internal/storage/postgres.go` invocando a `pgxpool.NewWithConfig(ctx, config)`.
- R4 → `TestNewPostgresDB_EmptyURL` y `TestNewPostgresDB_InvalidURL` verifican que al fallar la inicialización, la aplicación retorne un `error` idiomático en lugar de utilizar `panic()`.
- R5 → La conexión se encapsula en `storage.PostgresDB`. Migraciones en `db/migrations/001_initial_schema.sql`.

## Decisiones Técnicas
- **Driver:** Se utilizó `github.com/jackc/pgx/v5/pgxpool` al ser la opción más óptima y segura en Go para concurrencia.
- **Refactorización Limpieza:** Se eliminó la carpeta `/internal/models/user.go` residual y se refactorizó todo a `internal/domain/` como manda Clean Architecture. Handlers y Services fueron ajustados.
- Se pasó `-race` a todos los test garantizando un flujo thread-safe inicial.
