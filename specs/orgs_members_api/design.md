# Diseño: orgs_members_api

## Arquitectura por Capas

### 1. Middlewares (`internal/api/middleware/`)
- `AuthMiddleware`: Intercepta el header `Authorization: Bearer <token>`, lo valida (o hace bypass si se configura para dev temporal) y guarda el `user_id` en el contexto.
- `TenantMiddleware`: Intercepta el parámetro de ruta o header (ej. `X-Organization-ID`), cruza el dato contra la base de datos `organization_members` asegurando que `user_id` pertenece al tenant, y guarda el `organization_id` validado en el contexto.

### 2. Capa de Presentación / Adaptadores HTTP (`internal/api/handlers/`)
- `OrganizationHandler`: Convierte peticiones HTTP en llamadas a servicio (ej. `GetOrganization`, `CreateOrganization`, `ListUserOrganizations`). Responde utilizando `pkg/utils/response.go`.
- Incluirá los comentarios declarativos estándar de Swagger (`// @Summary ...`).

### 3. Capa de Negocio (`internal/service/`)
- `OrganizationService`: Implementa las reglas. Por ejemplo, al crear una organización, debe transaccionalmente asignar al creador como `super_admin` en `organization_members`.

### 4. Capa de Persistencia (`internal/repository/`)
- `OrganizationRepository`: Ejecuta queries de PostgreSQL puros utilizando `*pgxpool.Pool` para `SELECT`, `INSERT`, `UPDATE` respetando siempre el RLS (aunque el backend actuará en modo de servicio; el filtrado por `organization_id` explícito en las queries es obligatorio por seguridad adicional "Defense in Depth").

## Seguridad y Respuestas
- Las inyecciones en el contexto usarán tipos fuertemente tipados (`type contextKey string`).
- Respuestas estándar: `{"status": "success", "data": {...}}` o `{"status": "error", "message": "unauthorized"}`.
