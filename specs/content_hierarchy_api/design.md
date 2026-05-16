# Diseño: content_hierarchy_api

## Arquitectura

### 1. Modelos de Dominio y DTOs (`internal/domain/`)
- Se verificarán/expandirán los structs `Program`, `Study`, `Pericope`, y `Verse` en `models.go`.
- Se definirán DTOs para la creación (`CreateProgramRequest`, `CreateStudyRequest`, etc.) para separar lo que se recibe de lo que persiste.

### 2. Infraestructura y Migraciones (`db/migrations/`)
- Archivo `002_content_hierarchy.sql`:
  - `programs`: ID, organization_id, title, description, order.
  - `studies`: ID, program_id, title, description, order.
  - `pericopes`: ID, study_id, title, context, order.
  - `verses`: ID, pericope_id, reference, text, order.
  - **RLS**: Cada tabla filtrará `SELECT` / `INSERT` validando que pertenezcan a la organización del usuario autenticado cruzando con `organization_members`.

### 3. Capa de Repositorio (`internal/repository/`)
- `ContentRepository` será una interfaz con métodos agrupados o separada en pequeños repositorios (`ProgramRepository`, `StudyRepository`). Optaremos por separación lógica o agrupación semántica (`ContentRepository` general) dependiendo del tamaño de los métodos.
- Todas las consultas SQL incluirán por seguridad implícita el `organization_id` inyectado desde el contexto.

### 4. Capa de Servicio (`internal/service/`)
- Validará las reglas del negocio (ej. "Para crear un Estudio, el Programa asociado debe existir y pertenecer a mi organización").

### 5. Capa de Presentación (`internal/api/handlers/`)
- Handlers con funciones atadas a rutas estándar.
- Anotaciones Swagger.
- Se reutilizará el empaquetado de éxito y error de `pkg/utils`.
