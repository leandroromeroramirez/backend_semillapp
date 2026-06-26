# Tasks - Get All Data Pericope

Checklist de tareas de implementación.

- [x] T1 — Definir el struct `PericopeDetail` en `internal/domain/models.go`. Cubre: R1.
- [x] T2 — Agregar el método `GetPericopeDetail` a la interfaz `ContentRepository` e implementarlo en `internal/repository/content_repository.go` (soporte normal y Mock). Cubre: R1, R2.
- [x] T3 — Agregar el método `GetPericopeDetail` a la interfaz `ContentService` e implementarlo en `internal/service/content_service.go`. Cubre: R1, R2.
- [x] T4 — Crear e implementar el handler `GetPericopeDetail` en `internal/api/handlers/content_handler.go` con anotaciones de Swagger. Cubre: R1, R2, R3.
- [x] T5 — Registrar la nueva ruta `GET /api/v1/studies/{study_id}/pericopes/{pericope_id}` en `internal/api/routes/routes.go`. Cubre: R1, R3.
- [x] T6 — Crear y validar los tests en `internal/api/handlers/content_handler_test.go` para cubrir los flujos exitosos y de error. Cubre: R1, R2, R3.
- [x] T7 — Ejecutar la suite de pruebas completa `go test -v -race ./...` para verificar la estabilidad. Cubre: R1, R2, R3.
- [x] T8 — Regenerar la especificación Swagger (`swag init`) y actualizar `docs/endpoints_list.json`. Cubre: R1.
