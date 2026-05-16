# Tareas: groups_sessions_api

- [x] T1 — Crear migración `db/migrations/003_groups_sessions.sql` para las tablas `groups` y `sessions` con políticas RLS (Cubre: R1, R3).
- [x] T2 — Agregar DTOs `CreateGroupRequest` y `CreateSessionRequest` a `internal/domain/models.go` con reglas binding.
- [x] T3 — Implementar métodos base de DB en `internal/repository/group_repository.go` (Cubre persistencia).
- [x] T4 — Crear la lógica de validación (miembros activos de org) en `internal/service/group_service.go` (Cubre: R2).
- [x] T5 — Escribir los endpoints en `internal/api/handlers/group_handler.go` devolviendo éxito y errores estructurados.
- [x] T6 — Incluir anotaciones de Swagger para `/groups` y `/sessions` en el handler (Cubre: R5).
- [x] T7 — Registrar las rutas protegidas en `internal/api/routes/routes.go` bajo el TenantMiddleware.
- [x] T8 — Elaborar tests unitarios usando el `httptest.NewRecorder` en `internal/api/handlers/group_handler_test.go` en mock mode.
