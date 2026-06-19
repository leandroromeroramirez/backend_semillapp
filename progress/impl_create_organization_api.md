# Trazabilidad de Pruebas: create_organization_api

- **R1** (Creación de org) → `TestOrganizationHandler_CreateOrganization_Success`. Verifica que envíe un JSON válido y el mock devuelva 201 Created.
- **R2** (Asignar rol) → Implementado en la transacción atómica en `OrganizationRepository.Create` (`tx.Exec` en `organization_members`).
- **R3** (Validación payload) → `TestOrganizationHandler_CreateOrganization_BadRequest`. Verifica que al enviar un body inválido o un `name` vacío, responda 400 Bad Request.
- **R4** (Protección JWT) → El handler se configuró utilizando el middleware `AuthMiddleware` en `internal/api/routes/routes.go`.
