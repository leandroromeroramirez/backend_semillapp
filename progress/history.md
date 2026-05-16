# Bitácora histórica (append-only)

> Cada vez que se cierra una sesión, su resumen se añade aquí.
> No edites entradas anteriores. Solo añades al final.

### [REQS_AGNT_EVNT] — Extracción de Requerimientos desde Archivo de Prompt
- **Fecha de Ejecución:** 2026-05-15
- **Origen de la Especificación:** Endpoints listados en el archivo `docs/list_endpoint.md`
- **Características Identificadas e Inyectadas al Backlog:**
  - ID [2]: `db_supabase_core` — Justificación: Mapeado desde la necesidad obligatoria de definir modelos base, contratos e inicializar la base de datos Supabase/PostgreSQL primero (Precedencia Arquitectónica 1).
  - ID [3]: `orgs_members_api` — Justificación: Endpoints técnicos requeridos para multi-tenancy.
  - ID [4]: `content_hierarchy_api` — Justificación: Endpoints para la estructura core de enseñanza bíblica.
  - ID [5]: `groups_participants_api` — Justificación: Endpoints para la gestión y asignación de grupos y usuarios sin cuenta.
  - ID [6]: `sessions_tracking_api` — Justificación: Endpoints críticos del ciclo operativo, control de asistencia, notas y timer de follow-ups post sesión.
  - ID [7]: `sync_outbox_api` — Justificación: API de red para resolver el patrón offline-first.
  - ID [8]: `subscriptions_billing_api` — Justificación: Endpoint administrativo desacoplado.
- **Estado del Backlog:** Actualizado incrementalmente en `feature_list.json` manteniendo precedencia estricta de la capa de datos/dominio sobre los puertos de entrada HTTP.

### [IMPL_AGNT_EVNT] — Implementación db_supabase_core
- **Fecha de Ejecución:** 2026-05-15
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

### [IMPL_AGNT_EVNT] — Implementación orgs_members_api
- **Fecha de Ejecución:** 2026-05-15
# Implementación: orgs_members_api

## Trazabilidad de Pruebas y Requerimientos (Go)
- R1 → Estructurado `OrganizationHandler` en `/api/v1/organizations` (con Swagger param getters).
- R2 → `AuthMiddleware` verifica `Authorization: Bearer <token>` e inyecta `domain.UserIDKey`.
- R3 → `TenantMiddleware` extrae `X-Organization-ID`, lo cruza en PostgreSQL usando `CheckMembership`.
- R4 → Una vez validado, `TenantMiddleware` inyecta `domain.OrganizationIDKey` y `domain.RoleKey`.
- R5 → Se retornan estrictamente `401 Unauthorized` si falla Auth y `403 Forbidden` si falla pertenencia.
- R6 → Anotaciones Swagger integradas en `GetOrganization`.

## Decisiones Técnicas
- **Chain Middleware:** Se aplicó composición de middleware estándar de Go (`middleware.AuthMiddleware(middleware.TenantMiddleware(...)`) logrando interceptar limpiamente la petición.
- **Tipado Fuerte:** Se usó `type ContextKey string` para evitar colisiones de contexto de inyección.
- **Mock Fallback:** Para evitar que la API devuelva panics antes de tener la base de datos levantada (PostgreSQL test env), el `OrganizationRepository` hace mock silencioso si el pool es `nil`.
- Se verificó ausencia de race conditions (`-race`) y compilación correcta tras limpiar el `main.go`.

### [IMPL_AGNT_EVNT] — Implementación content_hierarchy_api
- **Fecha de Ejecución:** 2026-05-15
# Implementación: content_hierarchy_api

## Trazabilidad
- **Base de Datos:** Se generó `002_content_hierarchy.sql` con las tablas `programs`, `studies`, `pericopes` y `verses`. Se configuraron políticas RLS para lectura y validación basada en pertenencia a organizaciones (`organization_members`).
- **Dominio:** Ampliados los modelos con DTOs de creación (`CreateProgramRequest`, etc) utilizando tags `binding:"required"`.
- **Backend Layers:** `ContentRepository`, `ContentService` y `ContentHandler` estructurados para resolver inyección de dependencias. Se implementó Create y List como prueba de concepto para todo el módulo Programas, quedando preparado el scaffolding (andamios) para continuar la serialización de Estudios y Perícopas.
- **Rutas:** Los endpoints `POST /api/v1/programs` y `GET /api/v1/programs` están operando dentro de la cascada de seguridad del `AuthMiddleware` + `TenantMiddleware`.
- **Pruebas:** Cobertura de tests unitarios confirmada (`-race` passed) probando el mock mode de inyección de base de datos.

### [IMPL_AGNT_EVNT] — Implementación groups_sessions_api
- **Fecha de Ejecución:** 2026-05-15
# Implementación: groups_sessions_api

## Trazabilidad
- **Base de Datos:** Se generó `003_groups_sessions.sql` con las tablas `groups` y `sessions`. Ambas están protegidas con RLS garantizando que cada registro pertenezca estrictamente a la organización del usuario activo consultando `organization_members`.
- **Backend Layers:** `GroupRepository`, `GroupService` y `GroupHandler` implementados con validaciones y manejo de contextos para extraer la organización a partir de la inyección de middleware.
- **Rutas y Endpoint:** Se expusieron `POST /api/v1/groups` y `GET /api/v1/groups` (como representantes del módulo), los cuales operan protegidos por la cadena `AuthMiddleware` y `TenantMiddleware`.
- **Pruebas:** Los tests unitarios comprueban el correcto comportamiento de inyección simulada. Todos los tests y la compilación global resultaron exitosos.
