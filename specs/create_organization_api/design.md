# Diseño Técnico: Crear Organización

## Ficheros Afectados
- [NEW/MODIFY] `internal/domain/organization.go`: Adición del struct DTO `CreateOrganizationRequest`.
- [MODIFY] `internal/repository/organization_repository.go`: Implementación del método `Create` que inserte en `organizations` y asocie al usuario creador en `organization_members` dentro de una misma transacción atómica.
- [MODIFY] `internal/service/organization_service.go`: Inclusión de la lógica de negocio para crear la organización e invocar el repositorio.
- [MODIFY] `internal/api/handlers/organization_handler.go`: Creación del endpoint `CreateOrganization` para mapear la petición POST.
- [MODIFY] `internal/api/routes/routes.go`: Enrutamiento del método POST hacia `/api/v1/organizations` protegiéndolo con `AuthMiddleware`.

## Contratos y Datos
- **Structs**:
  - `CreateOrganizationRequest`: struct con `Name` (`binding:"required"`).
- **Interfaces**:
  - `OrganizationService`: `CreateOrganization(ctx context.Context, userID string, req *domain.CreateOrganizationRequest) (*domain.Organization, error)`
  - `OrganizationRepository`: `Create(ctx context.Context, userID string, req *domain.CreateOrganizationRequest) (*domain.Organization, error)`

## Control de Errores y Transacciones
- Se debe manejar atómicamente en el repositorio (usando `tx` en pgx o simulación similar) la inserción en `organizations` y luego en `organization_members` para asegurar que no existan organizaciones sin administradores.

## Alternativas Descartadas
- No exigir autenticación para la creación. Se descarta dado que un multi-tenant requiere de un "dueño" asociado de forma mandatoria al instanciarse la organización.
