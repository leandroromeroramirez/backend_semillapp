# Tareas de Implementación

- [x] T1 — Definir el struct `CreateOrganizationRequest` y agregar las firmas de los métodos en las interfaces del dominio (Service y Repository) en `internal/domain/organization.go` (si aplica) o en el propio modelo de `models.go`. Cubre: R1.
- [x] T2 — Implementar la función `Create` en `OrganizationRepository` (`internal/repository/organization_repository.go`) gestionando la transacción para insertar en `organizations` y en `organization_members`. Cubre: R1, R2.
- [x] T3 — Implementar `CreateOrganization` en `OrganizationService` (`internal/service/organization_service.go`). Cubre: R1.
- [x] T4 — Crear el controlador HTTP `CreateOrganization` en `internal/api/handlers/organization_handler.go` validando el body. Cubre: R3.
- [x] T5 — Proteger el endpoint POST `/api/v1/organizations` en `internal/api/routes/routes.go` asegurando que requiera token JWT (`AuthMiddleware`) pero NO `TenantMiddleware` (ya que el usuario apenas la está creando). Cubre: R4.
- [x] T6 — Añadir pruebas unitarias/integración en `internal/api/handlers/organization_handler_test.go` validando el estado HTTP 201 Created y 400 Bad Request. Cubre: R1, R2, R3, R4.
- [x] T7 — Añadir anotaciones Swagger al handler y regenerar `docs/endpoints_list.json`. Cubre: R1.
