# Design - Get All Data Pericope

Este documento detalla el diseño técnico para la implementación del endpoint para obtener el detalle de una perícopa con sus versículos en Go.

## Cambios Propuestos

### Componentes y Ficheros Modificados / Creados

1. **`internal/domain/models.go`**
   - Crear el struct `PericopeDetail` para unificar los datos de la perícopa con sus versículos:
     ```go
     type PericopeDetail struct {
         ID         string    `json:"id"`
         StudyID    string    `json:"study_id"`
         Title      string    `json:"title"`
         Context    string    `json:"context"`
         OrderIndex int       `json:"order_index"`
         CreatedAt  time.Time `json:"created_at"`
         UpdatedAt  time.Time `json:"updated_at"`
         Verses     []Verse   `json:"verses"`
     }
     ```

2. **`internal/repository/content_repository.go`**
   - Añadir método a la interfaz `ContentRepository` y a su implementación:
     - Firma: `GetPericopeDetail(ctx context.Context, orgID string, studyID string, pericopeID string) (*domain.PericopeDetail, error)`
     - Lógica:
       - En Mock Mode (`r.db == nil`), retornar un objeto simulado `domain.PericopeDetail` con algunos versículos de prueba.
       - En modo normal, realizar una consulta `SELECT` sobre la perícopa que verifique que el `study_id` y el `pericope_id` coinciden, y que a través del estudio pertenezca a la organización `orgID` (mediante un `JOIN` con la tabla `studies` y `programs`). Si no se encuentra, retornar `domain.ErrNotFound`.
       - Consultar todos los versículos vinculados a dicha perícopa: `SELECT id, pericope_id, reference, text, order_index, created_at, updated_at FROM verses WHERE pericope_id = ? ORDER BY order_index ASC`.
       - Rellenar el slice `Verses` en la estructura final `PericopeDetail`.

3. **`internal/service/content_service.go`**
   - Añadir método a `ContentService` y a su implementación:
     - Firma: `GetPericopeDetail(ctx context.Context, orgID string, studyID string, pericopeID string) (*domain.PericopeDetail, error)`
     - Lógica: Validar que `orgID`, `studyID` y `pericopeID` no sean cadenas vacías. Invocar al repositorio.

4. **`internal/api/handlers/content_handler.go`**
   - Implementar el handler `GetPericopeDetail`.
   - Lógica:
     - Extraer `orgID` del contexto (`domain.OrganizationIDKey`).
     - Extraer `study_id` y `pericope_id` desde los path parameters utilizando `r.PathValue("study_id")` y `r.PathValue("pericope_id")`.
     - Validar que ambos parámetros no estén vacíos.
     - Invocar al servicio.
     - Si retorna un error que coincide con `domain.ErrNotFound`, responder con `HTTP 404 Not Found`.
     - Si tiene éxito, retornar `HTTP 200 OK` con el JSON de `PericopeDetail`.
     - Documentar con comentarios de Swagger.

5. **`internal/api/routes/routes.go`**
   - Registrar la ruta: `GET /api/v1/studies/{study_id}/pericopes/{pericope_id}`
   - Protegerla encadenando `middleware.AuthMiddleware` y `middleware.TenantMiddleware(orgRepo)`.

6. **`internal/api/handlers/content_handler_test.go`**
   - Crear el test unitario `TestContentHandler_GetPericopeDetail` para validar la respuesta correcta del endpoint en modo Mock, y verificar escenarios de parámetros faltantes o no encontrados.

## Swagger Annotation Changes
En `content_handler.go` agregaremos:
```go
// GetPericopeDetail obtiene el detalle completo de una perícopa incluyendo sus versículos.
// @Summary Obtener Detalle de Perícopa
// @Description Retorna la información de la perícopa especificada y la lista de todos sus versículos asociados
// @Tags content
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param study_id path string true "ID del Estudio"
// @Param pericope_id path string true "ID de la Perícopa"
// @Success 200 {object} domain.PericopeDetail
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/studies/{study_id}/pericopes/{pericope_id} [get]
```

## Alternativas Descartadas
- **Endpoints Separados:** Mantener el cliente Flutter realizando múltiples peticiones independientes (ej. `GET /pericopes/{id}` y `GET /pericopes/{id}/verses`). Se descarta por el impacto negativo en el rendimiento de red del dispositivo móvil offline-first al sincronizar datos.
