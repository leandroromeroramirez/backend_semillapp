# Tareas: orgs_members_api

- [x] T1 — Crear las constantes de contexto (`type contextKey string`) en `internal/domain/context.go` para `user_id` y `organization_id`.
- [x] T2 — Implementar `AuthMiddleware` en `internal/api/middleware/auth.go` que extraiga un JWT básico (Cubre: R2, R5).
- [x] T3 — Implementar `TenantMiddleware` en `internal/api/middleware/tenant.go` verificando permisos en DB (Cubre: R3, R4, R5).
- [x] T4 — Crear los métodos en `OrganizationRepository` (Cubre persistencia).
- [x] T5 — Crear la lógica en `OrganizationService`, asegurando transacciones al crear org + miembro.
- [x] T6 — Escribir `OrganizationHandler` con todos los endpoints REST y anotaciones Swagger (Cubre: R1, R6).
- [x] T7 — Registrar las nuevas rutas (`/api/v1/organizations`) en `internal/api/routes/routes.go` aplicando los middlewares.
- [x] T8 — Añadir pruebas en `internal/api/handlers/organization_handler_test.go` validando respuestas HTTP 200, 401 y 403 con `httptest.NewRecorder()`.
