# Tasks - Bulk Create Verses

Checklist de tareas de implementación.

- [x] T1 — Modificar la interfaz y la implementación del repositorio en `internal/repository/content_repository.go` para soportar la creación por lotes dentro de una transacción, retornando solo `error`. Cubre: R1, R4.
- [x] T2 — Modificar la interfaz y la implementación del servicio en `internal/service/content_service.go` para validar y transferir el lote de versículos, retornando solo `error`. Cubre: R1, R2.
- [x] T3 — Modificar el handler en `internal/api/handlers/content_handler.go` para recibir un array de objetos y retornar HTTP 200 OK sin cuerpo en caso de éxito, actualizando también los comentarios de Swagger. Cubre: R1, R2, R3.
- [x] T4 — Modificar el archivo de pruebas `internal/api/handlers/content_handler_test.go` para enviar un lote de versículos y verificar la respuesta HTTP 200 OK. Cubre: R1, R2, R3.
- [x] T5 — Ejecutar `go test ./...` y verificar que la suite pase de manera exitosa. Cubre: R1, R2, R3, R4.
- [x] T6 — Regenerar la especificación Swagger (`swag init`) y comprobar la consistencia de los archivos en `docs/`. Cubre: R1.
- [x] T7 — Actualizar el archivo `docs/endpoints_list.json` con la nueva definición del endpoint POST `/api/v1/verses`. Cubre: R1.
