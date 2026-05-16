# Tareas: content_hierarchy_api

- [x] T1 — Crear migración `db/migrations/002_content_hierarchy.sql` con las tablas `programs`, `studies`, `pericopes`, `verses` y políticas RLS (Cubre: Seguridad DB).
- [x] T2 — Agregar structs complementarios (si faltan) y DTOs de Request en `internal/domain/models.go` (Cubre: Tipado estricto).
- [x] T3 — Implementar métodos base CRUD en `internal/repository/content_repository.go` utilizando `pgxpool` (Cubre: Persistencia).
- [x] T4 — Crear la interfaz y lógica en `internal/service/content_service.go` inyectando reglas de validación estructural.
- [x] T5 — Escribir los manejadores en `internal/api/handlers/content_handler.go` aplicando validación de payload JSON.
- [x] T6 — Incluir anotaciones `@Summary` y `@Tags` de Swagger en todos los métodos del handler (Cubre: R7).
- [x] T7 — Conectar los handlers al router HTTP en `internal/api/routes/routes.go` aplicando `AuthMiddleware` y `TenantMiddleware` (Cubre: R5).
- [x] T8 — Elaborar pruebas unitarias en `internal/api/handlers/content_handler_test.go` utilizando `httptest.NewRecorder` simulando el Contexto inyectado.
