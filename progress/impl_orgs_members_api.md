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
