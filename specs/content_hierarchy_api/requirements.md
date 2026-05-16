# Requerimientos: content_hierarchy_api

## R1
El sistema DEBE proveer endpoints RESTful en la ruta `/api/v1/programs` para la gestión CRUD (Crear, Listar, Obtener, Actualizar, Borrar) de Programas de enseñanza.

## R2
El sistema DEBE proveer endpoints RESTful en la ruta `/api/v1/studies` para gestionar Estudios, vinculando cada registro obligatoriamente a un `program_id`.

## R3
El sistema DEBE proveer endpoints RESTful en la ruta `/api/v1/pericopes` para gestionar Perícopas (lecciones o subdivisiones), vinculando cada registro obligatoriamente a un `study_id`.

## R4
El sistema DEBE proveer endpoints RESTful en la ruta `/api/v1/verses` para administrar los Versículos de referencia que conforman cada Perícopa.

## R5
CUANDO se realiza cualquier operación (GET/POST/PUT/DELETE) sobre esta jerarquía de datos, el sistema DEBE garantizar el aislamiento multi-tenant verificando que el recurso consultado pertenece inequívocamente al `organization_id` inyectado en el contexto por el `TenantMiddleware`.

## R6
SI un usuario envía datos JSON incompletos o violando reglas de negocio (ej. texto vacío, dependencias rotas), el sistema DEBE rechazar la petición devolviendo `400 Bad Request`.

## R7
El sistema DEBE documentar cada endpoint implementado mediante anotaciones estándar de Swagger.
