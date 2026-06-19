# Diseño: attendances_evaluations_api

## Arquitectura

### 1. Base de Datos e Infraestructura
- Se creará el archivo de migración `004_attendances_evaluations.sql` con las tablas:
  - `attendances`: ID, session_id, user_id, status (`ENUM('present', 'absent', 'late')`), created_at.
  - `evaluations`: ID, session_id, user_id, notes, rating, created_at.
- Como la relación hacia la organización es indirecta (attendance -> session -> group -> organization), se utilizarán subconsultas o funciones en las reglas de RLS de PostgreSQL para asegurar el Multi-Tenancy.

### 2. Modelos (Dominio)
- En `internal/domain/models.go` se añadirán:
  - `Attendance`, `Evaluation`.
  - `CreateAttendanceRequest`, `CreateEvaluationRequest`.

### 3. Capas Backend
- **Repository:** `AttendanceRepository` y `EvaluationRepository` (o agrupados en `SessionInteractionRepository`) que realicen la inserción validando la integridad referencial.
- **Service:** Validación de que el estado enviado en el payload (`present`, `absent`, `late`) esté dentro del ENUM y manejo de errores lógicos.
- **Handler:** `SessionInteractionHandler` atado a los métodos HTTP correspondientes, parseando `{id}` desde el path param de la URL de Go 1.22 (`r.PathValue("id")`).

### 4. Seguridad
- Las rutas se registrarán utilizando las cadenas preestablecidas: `AuthMiddleware` + `TenantMiddleware`.
