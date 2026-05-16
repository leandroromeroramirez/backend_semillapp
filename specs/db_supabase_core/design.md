# Diseño: db_supabase_core

## Archivos a Crear / Modificar
- `internal/domain/models.go`: Alojará todos los structs inmutables y definirá la estructura exacta solicitada en `docs/modelo_data.md` (tipos básicos, tiempos como `time.Time`, y UUIDs como `string` o tipo dedicado).
- `internal/domain/errors.go`: Definición estructurada de errores (`var ErrNotFound = errors.New(...)`).
- `internal/config/config.go`: Agregar variable `SupabaseDBUrl` y leer `SUPABASE_DB_URL`.
- `internal/storage/postgres.go`: Patrón factoría `NewPostgresDB(ctx, url)` que retorne el handler de la base de datos.
- `db/migrations/001_initial_schema.sql`: Script de creación del esquema SQL con RLS, necesario para la persistencia real.

## Contratos y Datos
- **Dependencia externa**: Se incorporará `github.com/jackc/pgx/v5` o el driver `lib/pq` en el `go.mod`. Para un enfoque idiomático y de alto rendimiento recomendaremos usar `pgx/v5/pgxpool`.
- **Estructuras Inmutables**: Los modelos en `internal/domain` no contendrán lógica de negocio de infraestructura (sin métodos `Save()` atados al struct). Serán Data Transfer Objects inmutables lógicamente.

## Control de Errores
- **ErrNotFound**: `errors.New("resource not found")`
- **ErrUnauthorized**: `errors.New("unauthorized access")`
- **ErrConflict**: `errors.New("resource conflict")`

## Alternativas Consideradas
- **GORM vs pgx vs sqlc**: GORM añade un overhead significativo y rompe parcialmente la abstracción del dominio forzando el uso de sus tags en toda la capa. La solución idónea en este entorno limpio es `database/sql` nativo junto con el driver `pgx/v5`, permitiendo inyectar queries limpias en la capa `storage/` sin contaminar `domain/`.
