# Tareas: attendances_evaluations_api

- [x] T1 — Escribir el script SQL `db/migrations/004_attendances_evaluations.sql` con RLS para asistencias y evaluaciones (Cubre: R3).
- [x] T2 — Actualizar `internal/domain/models.go` integrando las estructuras de `Attendance` y `Evaluation` con sus DTOs (Cubre: R4).
- [x] T3 — Implementar las operaciones base de base de datos en la capa de repositorio (ej. `internal/repository/interaction_repository.go`).
- [x] T4 — Crear la validación estricta de negocio (ENUM de status, referencialidad) en la capa de servicio (ej. `internal/service/interaction_service.go`).
- [x] T5 — Construir `internal/api/handlers/interaction_handler.go` consumiendo `r.PathValue("id")` (Cubre: R1, R2).
- [x] T6 — Decorar los métodos del handler con notaciones Swagger (`@Param id path string true...`) (Cubre: R5).
- [x] T7 — Mapear los endpoints protegidos en `internal/api/routes/routes.go`.
- [x] T8 — Elaborar la suite de tests en `interaction_handler_test.go` verificando aislamientos (Cubre: R5).
