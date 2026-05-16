# Diseño: groups_sessions_api

## Arquitectura

### 1. Modelos (Ya definidos en parte)
- Se utilizarán los structs `Group` y `Session` de `internal/domain/models.go`.
- Crearemos DTOs: `CreateGroupRequest`, `CreateSessionRequest`.

### 2. Base de Datos
- Crearemos `db/migrations/003_groups_sessions.sql`.
- `groups`: ID, organization_id, name, led_user_id, apoyo_user_id, program_id, etc.
- `sessions`: ID, group_id, pericope_id, status, scheduled_at, etc.
- Ambas con **Row Level Security (RLS)** apuntando a la organización del usuario autenticado.

### 3. Capas Backend
- **Repository:** `GroupRepository` para aislar lógica transaccional de grupos y sesiones.
- **Service:** `GroupService` implementará la validación de negocio (R2: validar si `led_user_id` pertenece a la organización antes de insertarlo).
- **Handler:** `GroupHandler` que mapeará los requests y respuestas usando la abstracción de Utils.

### 4. Seguridad
- Ambas rutas colgarán del router principal bajo el `AuthMiddleware` y `TenantMiddleware`.
