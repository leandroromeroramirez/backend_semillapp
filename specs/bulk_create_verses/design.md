# Design - Bulk Create Verses

Este documento detalla el diseño técnico para la implementación de la creación masiva de versículos en Go, con respuesta exitosa HTTP 200 OK sin contenido.

## Cambios Propuestos

### Componentes y Ficheros Modificados

1. **`internal/domain/models.go`**
   - No requiere cambios estructurales en `CreateVerseRequest` ni `Verse`, pero se usará `[]domain.CreateVerseRequest` en las capas superiores.

2. **`internal/repository/content_repository.go`**
   - Modificar la firma del método `CreateVerse` en la interfaz `ContentRepository` y su implementación en `contentRepository`.
   - Firma: `CreateVerse(ctx context.Context, verses []domain.CreateVerseRequest) error`
   - Lógica:
     - En Mock Mode (`r.db == nil`), no realiza operaciones SQL y retorna `nil`.
     - En modo normal, abrir una transacción SQL (`r.db.BeginTx`), realizar la inserción de cada versículo en un bucle dentro de la transacción, y hacer `Commit()`. Si ocurre un error, hacer `Rollback()` y retornar dicho error.

3. **`internal/service/content_service.go`**
   - Modificar la firma en la interfaz `ContentService` y su implementación `contentService`.
   - Firma: `CreateVerse(ctx context.Context, reqs []domain.CreateVerseRequest) error`
   - Lógica:
     - Validar que el array de peticiones no esté vacío (si lo está, retornar error).
     - Iterar sobre cada elemento del array y validar que los campos requeridos (`PericopeID`, `Reference`, `Text`) no estén vacíos.
     - Invocar al repositorio.

4. **`internal/api/handlers/content_handler.go`**
   - Modificar el método `CreateVerse`.
   - Lógica:
     - Decodificar el cuerpo de la petición en `[]domain.CreateVerseRequest`.
     - Si la decodificación falla, retornar HTTP 400 Bad Request.
     - Invocar al servicio.
     - Si es exitoso, responder escribiendo únicamente el encabezado HTTP 200 OK (`w.WriteHeader(http.StatusOK)`).
     - Modificar los tags de Swagger para reflejar el cambio de un objeto de entrada a un array y la respuesta exitosa `200` sin tipo de objeto.

5. **`internal/api/handlers/content_handler_test.go`**
   - Modificar el test `TestContentHandler_CreateVerse` para enviar una lista de versículos y verificar el retorno de HTTP 200 OK.

## Swagger Annotation Changes
El endpoint `/api/v1/verses` cambiará su documentación Swagger en `content_handler.go`:
```go
// CreateVerse maneja la creación masiva de versículos dentro de una perícopa.
// @Summary Crear Versículos en Lote
// @Description Crea múltiples versículos vinculados a perícopas existentes
// @Tags content
// @Accept json
// @Produce json
// @Param X-Organization-ID header string true "ID de la Organización"
// @Param verses body []domain.CreateVerseRequest true "Datos de los Versículos"
// @Success 200 "OK"
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/verses [post]
```

## Alternativas Descartadas
- **Retornar el objeto completo:** Descartado a petición del usuario para simplificar el tráfico de red, respondiendo únicamente con un `200 OK` si la carga es satisfactoria.
