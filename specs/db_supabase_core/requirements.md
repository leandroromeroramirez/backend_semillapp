# Requerimientos: db_supabase_core

## R1
El sistema DEBE declarar en el paquete `internal/domain` todos los structs inmutables que representan las entidades clave (Organization, User, Program, Study, Pericope, Verse, Group, Session) con sus respectivas etiquetas (`json` y `db`).

## R2
El sistema DEBE exponer variables de error tipadas y globales dentro de `internal/domain` (como `ErrNotFound` y `ErrUnauthorized`) para garantizar el control de flujo idiomático.

## R3
CUANDO se invoque la función de inicialización de la base de datos, el sistema DEBE establecer una conexión tipo pool (`*pgxpool.Pool` o `*sql.DB`) contra PostgreSQL extrayendo la URL de la variable de entorno `SUPABASE_DB_URL`.

## R4
SI la conexión a la base de datos no puede ser establecida o el comando `Ping` falla ENTONCES el sistema DEBE retornar un error descriptivo encapsulado sin ejecutar `panic()`.

## R5
El sistema DEBE proveer un repositorio base estructurado (ej. `internal/storage/postgres.go`) que encapsule la conexión SQL y garantice el aislamiento de la infraestructura frente a los modelos de dominio.
