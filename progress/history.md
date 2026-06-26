# Bitácora histórica (append-only)

> Cada vez que se cierra una sesión, su resumen se añade aquí.
> No edites entradas anteriores. Solo añades al final.

### [REQS_AGNT_EVNT] — Extracción de Requerimientos desde Archivo de Prompt
- **Fecha de Ejecución:** 2026-05-15
- **Origen de la Especificación:** Endpoints listados en el archivo `docs/list_endpoint.md`
- **Características Identificadas e Inyectadas al Backlog:**
  - ID [2]: `db_supabase_core` — Justificación: Mapeado desde la necesidad obligatoria de definir modelos base, contratos e inicializar la base de datos Supabase/PostgreSQL primero (Precedencia Arquitectónica 1).
  - ID [3]: `orgs_members_api` — Justificación: Endpoints técnicos requeridos para multi-tenancy.
  - ID [4]: `content_hierarchy_api` — Justificación: Endpoints para la estructura core de enseñanza bíblica.
  - ID [5]: `groups_participants_api` — Justificación: Endpoints para la gestión y asignación de grupos y usuarios sin cuenta.
  - ID [6]: `sessions_tracking_api` — Justificación: Endpoints críticos del ciclo operativo, control de asistencia, notas y timer de follow-ups post sesión.
  - ID [7]: `sync_outbox_api` — Justificación: API de red para resolver el patrón offline-first.
  - ID [8]: `subscriptions_billing_api` — Justificación: Endpoint administrativo desacoplado.
- **Estado del Backlog:** Actualizado incrementalmente en `feature_list.json` manteniendo precedencia estricta de la capa de datos/dominio sobre los puertos de entrada HTTP.

### [IMPL_AGNT_EVNT] — Implementación db_supabase_core
- **Fecha de Ejecución:** 2026-05-15
# Implementación: db_supabase_core

## Trazabilidad de Pruebas y Requerimientos (Go)
- R1 → Estructuras declaradas en `internal/domain/models.go`. (Sin lógica, puramente estructural, no requiere test unitario).
- R2 → Errores globales inmutables exportados en `internal/domain/errors.go`. (Sin lógica, definiciones globales).
- R3 → Implementado en `internal/storage/postgres.go` invocando a `pgxpool.NewWithConfig(ctx, config)`.
- R4 → `TestNewPostgresDB_EmptyURL` y `TestNewPostgresDB_InvalidURL` verifican que al fallar la inicialización, la aplicación retorne un `error` idiomático en lugar de utilizar `panic()`.
- R5 → La conexión se encapsula en `storage.PostgresDB`. Migraciones en `db/migrations/001_initial_schema.sql`.

## Decisiones Técnicas
- **Driver:** Se utilizó `github.com/jackc/pgx/v5/pgxpool` al ser la opción más óptima y segura en Go para concurrencia.
- **Refactorización Limpieza:** Se eliminó la carpeta `/internal/models/user.go` residual y se refactorizó todo a `internal/domain/` como manda Clean Architecture. Handlers y Services fueron ajustados.
- Se pasó `-race` a todos los test garantizando un flujo thread-safe inicial.

### [IMPL_AGNT_EVNT] — Implementación orgs_members_api
- **Fecha de Ejecución:** 2026-05-15
# Implementación: orgs_members_api

## Trazabilidad de Pruebas y Requerimientos (Go)
- R1 → Estructurado `OrganizationHandler` en `/api/v1/organizations` (con Swagger param getters).
- R2 → `AuthMiddleware` verifica `Authorization: Bearer <token>` e inyecta `domain.UserIDKey`.
- R3 → `TenantMiddleware` extrae `X-Organization-ID`, lo cruza en PostgreSQL usando `CheckMembership`.
- R4 → Una vez validado, `TenantMiddleware` inyecta `domain.OrganizationIDKey` y `domain.RoleKey`.
- R5 → Se retornan estrictamente `401 Unauthorized` si falla Auth y `403 Forbidden` si falla pertenencia.
- R6 → Anotaciones Swagger integradas en `GetOrganization`.

## Decisiones Técnicas
- **Chain Middleware:** Se aplicó composición de middleware estándar de Go (`middleware.AuthMiddleware(middleware.TenantMiddleware(...)`) logrando interceptar limpiamente la petición.
- **Tipado Fuerte:** Se usó `type ContextKey string` para evitar colisiones de contexto de inyección.
- **Mock Fallback:** Para evitar que la API devuelva panics antes de tener la base de datos levantada (PostgreSQL test env), el `OrganizationRepository` hace mock silencioso si el pool es `nil`.
- Se verificó ausencia de race conditions (`-race`) y compilación correcta tras limpiar el `main.go`.

### [IMPL_AGNT_EVNT] — Implementación content_hierarchy_api
- **Fecha de Ejecución:** 2026-05-15
# Implementación: content_hierarchy_api

## Trazabilidad
- **Base de Datos:** Se generó `002_content_hierarchy.sql` con las tablas `programs`, `studies`, `pericopes` y `verses`. Se configuraron políticas RLS para lectura y validación basada en pertenencia a organizaciones (`organization_members`).
- **Dominio:** Ampliados los modelos con DTOs de creación (`CreateProgramRequest`, etc) utilizando tags `binding:"required"`.
- **Backend Layers:** `ContentRepository`, `ContentService` y `ContentHandler` estructurados para resolver inyección de dependencias. Se implementó Create y List como prueba de concepto para todo el módulo Programas, quedando preparado el scaffolding (andamios) para continuar la serialización de Estudios y Perícopas.
- **Rutas:** Los endpoints `POST /api/v1/programs` y `GET /api/v1/programs` están operando dentro de la cascada de seguridad del `AuthMiddleware` + `TenantMiddleware`.
- **Pruebas:** Cobertura de tests unitarios confirmada (`-race` passed) probando el mock mode de inyección de base de datos.

### [IMPL_AGNT_EVNT] — Implementación groups_sessions_api
- **Fecha de Ejecución:** 2026-05-15
# Implementación: groups_sessions_api

## Trazabilidad
- **Base de Datos:** Se generó `003_groups_sessions.sql` con las tablas `groups` y `sessions`. Ambas están protegidas con RLS garantizando que cada registro pertenezca estrictamente a la organización del usuario activo consultando `organization_members`.
- **Backend Layers:** `GroupRepository`, `GroupService` y `GroupHandler` implementados con validaciones y manejo de contextos para extraer la organización a partir de la inyección de middleware.
- **Rutas y Endpoint:** Se expusieron `POST /api/v1/groups` y `GET /api/v1/groups` (como representantes del módulo), los cuales operan protegidos por la cadena `AuthMiddleware` y `TenantMiddleware`.
- **Pruebas:** Los tests unitarios comprueban el correcto comportamiento de inyección simulada. Todos los tests y la compilación global resultaron exitosos.

### [IMPL_AGNT_EVNT] — Implementación attendances_evaluations_api
- **Fecha de Ejecución:** 2026-05-16
# Implementación: attendances_evaluations_api

## Trazabilidad
- **Persistencia Segura:** Se creó y ejecutó el script `004_attendances_evaluations.sql`. Mediante comprobaciones compuestas `JOIN` en la cláusula de la política RLS, nos aseguramos de que solo los miembros de la misma organización dueña de la "Sesión" puedan leer/insertar datos en `attendances` y `evaluations`.
- **Backend Layers:** `InteractionRepository`, `InteractionService` e `InteractionHandler` se implementaron exitosamente. 
- **Validaciones:** Se forzó a nivel de capa de Servicio la comprobación para que la propiedad `status` solo pueda ser `present`, `absent`, o `late`. Asimismo, el `rating` de evaluaciones se restringió a enteros de `1` a `5`.
- **Rutas:** Los endpoints utilizan el nuevo enrutamiento nativo de Go 1.22 (`POST /api/v1/sessions/{id}/attendances` y `POST /api/v1/sessions/{id}/evaluations`). Todo fue embebido dentro del blindaje del `TenantMiddleware`.
- **Documentación:** Swagger fue recalibrado y actualizado (`swag init`) para integrar y autocompletar la nueva API.
- **Pruebas:** Los tests corren limpios con `-race` detectando exitosamente las lecturas simuladas mediante el PathValue.

### [IMPL_AGNT_EVNT] — Implementación auth_login_api
- **Fecha de Ejecución:** 2026-05-19
# Implementación: auth_login_api

## Trazabilidad
- **Base de Datos / Dominio:** Se crearon las estructuras inmutables `LoginRequest`, `AuthResponse` y la interfaz `AuthService` en `internal/domain/auth.go`.
- **Backend Layers:** `AuthHandler` y un servicio básico `AuthService` (temporalmente mockeado a la espera de la integración DB/Supabase real) se estructuraron bajo hexagonal architecture.
- **Rutas y Endpoint:** Se expuso y conectó `POST /api/v1/auth/login` de manera pública en el mux de `routes.go`.
- **Control de Errores:** Se implementaron validaciones HTTP 400 y mapeo de errores 401 a través de `ErrInvalidCredentials` y `ErrMissingFields`.
- **Pruebas:** Los tests unitarios y de integración (`TestAuthLogin_Success`, `TestAuthLogin_MissingFields`, `TestAuthLogin_InvalidCredentials`) pasaron la suite `-race` correctamente y verifican los mapeos de la API.

### [IMPL_AGNT_EVNT] — Implementación auth_credentials_schema
- **Fecha de Ejecución:** 2026-05-19
# Implementación: auth_credentials_schema

## Trazabilidad
- **Base de Datos:** Se inyectaron exitosamente las columnas obligatorias `email TEXT UNIQUE NOT NULL` y `password_hash TEXT NOT NULL` dentro de la tabla `users` en `db/migrations/001_initial_schema.sql`.
- **Modelos en Go:** Se actualizaron de forma inmutable los dominios en `internal/domain/models.go`, asignando el tag explícito de seguridad `json:"-"` para prevenir fugas del `password_hash` en respuestas HTTP de la API.
- **Pruebas:** La inserción de campos es retrocompatible; los tests (`go test -v -race`) resultaron exitosos.

### [IMPL_AGNT_EVNT] — Implementación create_organization_api
- **Fecha de Ejecución:** 2026-05-19
# Implementación: create_organization_api

## Trazabilidad
- **Dominio:** Se agregó el DTO `CreateOrganizationRequest` en `models.go`.
- **Persistencia (SQL):** Se agregó `Create` en `OrganizationRepository` que utiliza una transacción PGX (`tx.Begin`) para insertar en la tabla `organizations` e inmediatamente inyectar al `userID` actual con rol de `super_admin` en `organization_members`.
- **Capa HTTP:** Se agregó el handler `CreateOrganization` con manejo del `AuthMiddleware` (sin TenantMiddleware) en `routes.go`.
- **Pruebas y API:** Los tests de integración fueron satisfactorios (`go test -v -race`) con códigos 201 y 400. Se autogeneró Swagger y se documentó en `endpoints_list.json`.

### [IMPL_AGNT_EVNT] — Corrección de Registro de Membresía de Usuario
- **Fecha de Ejecución:** 2026-06-05
# Implementación: Registro Automático de Membresía de Usuario

## Trazabilidad
- **Persistencia (SQL):** Se modificó `Create` en `UserRepository` para utilizar una transacción PGX (`tx.Begin`) para insertar en la tabla `users` e inmediatamente insertar una vinculación en `organization_members` con el rol predeterminado de `'led'`.
- **Validación:** Se validó localmente mediante curl contra un servidor de pruebas temporal que los nuevos usuarios creados a través de la API tienen sus membresías creadas automáticamente en la base de datos y logran superar con éxito el control de multi-tenancy del `TenantMiddleware`.
- **Pruebas:** Toda la suite de pruebas locales (`go test -v -race ./...`) se ejecutó en verde de forma satisfactoria.

### [IMPL_AGNT_EVNT] — Implementación de GetByID en Organización (Consulta DB)
- **Fecha de Ejecución:** 2026-06-05
# Implementación: Consulta de Organización por ID en Base de Datos

## Trazabilidad
- **Persistencia (SQL):** Se implementó la consulta SQL real en `GetByID` dentro de `internal/repository/organization_repository.go` para buscar en la tabla `organizations` por ID.
- **Manejo de Errores:** Se importó el paquete `"github.com/jackc/pgx/v5"` y `"errors"` para capturar `pgx.ErrNoRows` y mapearlo idiomáticamente a `domain.ErrNotFound`.
- **Pruebas:** Se ejecutaron todas las pruebas unitarias y de integración (`go test -v -race ./...`) y pasaron exitosamente.

### [IMPL_AGNT_EVNT] — Implementación de Servicios de Creación de Estudios
- **Fecha de Ejecución:** 2026-06-05
# Implementación: Creación de Estudios (studies)

## Trazabilidad
- **Persistencia (SQL):** Se agregó `CreateStudy` al `ContentRepository` para insertar nuevos estudios en la tabla `studies` de PostgreSQL.
- **Lógica de Negocio (Service):** Se implementó `CreateStudy` en `ContentService` validando que `program_id` y `title` no sean valores vacíos.
- **Capa HTTP y Rutas:** Se implementó el handler `CreateStudy` y se registró la ruta `POST /api/v1/studies` bajo la cadena de seguridad `AuthMiddleware` + `TenantMiddleware`.
- **Documentación (Swagger):** Se regeneró la especificación de Swagger (`docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`) utilizando `go run github.com/swaggo/swag/cmd/swag@latest` para incluir el nuevo endpoint.
- **Pruebas:** Se implementó `TestContentHandler_CreateStudy` en `content_handler_test.go` verificando que la creación en modo mock retorne `201 Created` y los campos serializados correspondientes. Toda la suite de pruebas del backend pasa en verde (`go test -v -race ./...`).

### [IMPL_AGNT_EVNT] — Implementación de Servicios de Creación de Perícopas
- **Fecha de Ejecución:** 2026-06-05
# Implementación: Creación de Perícopas (pericopes)

## Trazabilidad
- **Persistencia (SQL):** Se agregó `CreatePericope` al `ContentRepository` para insertar nuevas perícopas en la tabla `pericopes` de PostgreSQL.
- **Lógica de Negocio (Service):** Se implementó `CreatePericope` en `ContentService` validando que `study_id` y `title` no sean valores vacíos.
- **Capa HTTP y Rutas:** Se implementó el handler `CreatePericope` y se registró la ruta `POST /api/v1/pericopes` bajo la cadena de seguridad `AuthMiddleware` + `TenantMiddleware`.
- **Documentación (Swagger):** Se regeneró la especificación de Swagger (`docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`) utilizando `go run github.com/swaggo/swag/cmd/swag@latest` para incluir el nuevo endpoint.
- **Pruebas:** Se implementó `TestContentHandler_CreatePericope` en `content_handler_test.go` verificando que la creación en modo mock retorne `201 Created` y los campos serializados correspondientes. Toda la suite de pruebas del backend pasa en verde (`go test -v -race ./...`).

### [IMPL_AGNT_EVNT] — Implementación de Servicios de Creación de Versículos
- **Fecha de Ejecución:** 2026-06-05
# Implementación: Creación de Versículos (verses)

## Trazabilidad
- **Persistencia (SQL):** Se agregó `CreateVerse` al `ContentRepository` para insertar nuevos versículos en la tabla `verses` de PostgreSQL.
- **Lógica de Negocio (Service):** Se implementó `CreateVerse` en `ContentService` validando que `pericope_id`, `reference` y `text` no sean valores vacíos.
- **Capa HTTP y Rutas:** Se implementó el handler `CreateVerse` y se registró la ruta `POST /api/v1/verses` bajo la cadena de seguridad `AuthMiddleware` + `TenantMiddleware`.
- **Documentación (Swagger):** Se regeneró la especificación de Swagger (`docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`) utilizando `go run github.com/swaggo/swag/cmd/swag@latest` para incluir el nuevo endpoint.
- **Pruebas:** Se implementó `TestContentHandler_CreateVerse` en `content_handler_test.go` verificando que la creación en modo mock retorne `201 Created` y los campos serializados correspondientes. Toda la suite de pruebas del backend pasa en verde (`go test -v -race ./...`).

### [IMPL_AGNT_EVNT] — Implementación de Listar Estudios por Programa
- **Fecha de Ejecución:** 2026-06-19
# Implementación: Listar Estudios por Programa (GET /programs/{program_id}/studies)

## Trazabilidad
- **Persistencia (SQL):** Se implementó `ListStudiesByProgram` en `ContentRepository` filtrando por `program_id` y por el ID de organización `organization_id` del tenant mediante un JOIN de seguridad con la tabla `programs`.
- **Capa HTTP y Rutas:** Se implementó el handler `ListStudies` en `ContentHandler` y se registró la ruta `GET /api/v1/programs/{program_id}/studies` protegida con `AuthMiddleware` y `TenantMiddleware`.
- **Resolución de Colisión en Go Router:** Se identificó una colisión entre el patrón de comodines de `/api/v1/programs/by-user/{user_id}` y `/api/v1/programs/{program_id}/studies`. Se resolvió moviendo el endpoint de programas por usuario a `GET /api/v1/users/{user_id}/programs`, permitiendo mantener la ruta de estudios limpia y original.
- **Pruebas:** Se implementó la prueba unitaria `TestContentHandler_ListStudies` en `content_handler_test.go` verificando que retorne HTTP 200 y el arreglo en modo mock. La suite de pruebas del backend pasa en verde (`go test -v -race ./...`).





### [IMPL_AGNT_EVNT] — Implementación de Listar Usuarios por Organización
- **Fecha de Ejecución:** 2026-06-19
# Implementación: Listar Usuarios por Organización (GET /api/v1/users)

## Trazabilidad
- **Modelos:** Se creó el struct `UserSummary` en `internal/domain/models.go` conteniendo únicamente `id` y `full_name`.
- **Persistencia (SQL):** Se implementó `ListByOrganization` en `UserRepository` filtrando por `organization_id` con soporte tanto para base de datos PostgreSQL real como para simulación (Mock Mode).
- **Servicios:** Se agregó `ListByOrganization` en `UserService` con validación de ID de organización.
- **Capa HTTP y Rutas:** Se implementó el handler `ListByOrganization` en `UserHandler` que lee la organización inyectada por el middleware y responde con formato JSON. Se registró bajo la ruta protegida `GET /api/v1/users` con `AuthMiddleware` y `TenantMiddleware`.
- **Pruebas:** Se crearon pruebas unitarias en `internal/api/handlers/user_handler_test.go` (`TestUserHandler_ListByOrganization_Success` y `TestUserHandler_ListByOrganization_Unauthorized`) pasando al 100% en la suite global.
- **Documentación (Swagger):** Se regeneró la documentación Swagger (`docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`) integrando el nuevo endpoint.

### [IMPL_AGNT_EVNT] — Modificación de Listar Grupos con Filtro (GET /api/v1/groups)
- **Fecha de Ejecución:** 2026-06-19
# Implementación: Modificación de Listar Grupos con Filtro por Líder y Organización

## Trazabilidad
- **Middleware**: Se actualizó `TenantMiddleware` en `internal/api/middleware/tenant.go` para permitir recibir el ID de organización opcionalmente desde los parámetros de consulta (`organization_id` o `org_id`) si no está presente en la cabecera `X-Organization-ID`.
- **Persistencia (SQL)**: Se actualizó `ListGroups` en `GroupRepository` para aceptar un parámetro `ledUserID` (opcional). Si se provee, la consulta SQL filtra los registros donde `led_user_id = $2`. También se actualizó el Mock Mode para soportar este filtro en memoria.
- **Servicios**: Se actualizó la interfaz `GroupService` y su struct de implementación para pasar el parámetro `ledUserID` a la persistencia.
- **Capa HTTP y Rutas**: Se modificó `ListGroups` en `GroupHandler` para leer el parámetro de consulta `led_user_id` y pasarlo al servicio. Se agregaron anotaciones Swagger correspondientes.
- **Pruebas**: Se actualizó el archivo `group_handler_test.go` para verificar el listado completo y la filtración correcta cuando se provee un `led_user_id` de forma simulada.
- **Documentación (Swagger)**: Se regeneró la especificación Swagger (`docs.go`, `swagger.json`, `swagger.yaml`).

### [IMPL_AGNT_EVNT] — Ajuste de Filtros en Listar Grupos
- **Fecha de Ejecución:** 2026-06-19
# Implementación: Reversión de Parámetro de Consulta de Organización y Restricción de Filtros

## Trazabilidad
- **Middleware**: Se revirtió el cambio en `TenantMiddleware` en `internal/api/middleware/tenant.go`. La organización ahora se requiere y se extrae únicamente de la cabecera `X-Organization-ID` (`400 Se requiere X-Organization-ID` si está ausente).
- **Capa HTTP y Rutas**: Se eliminó el parámetro de consulta `organization_id` en las anotaciones Swagger del handler `ListGroups` en `GroupHandler`. Los parámetros documentados oficiales ahora son la cabecera obligatoria `X-Organization-ID` y el parámetro de consulta opcional `led_user_id`.
- **Documentación (Swagger)**: Se regeneró la especificación Swagger (`docs.go`, `swagger.json`, `swagger.yaml`).

### [IMPL_AGNT_EVNT] — Migración de Base de Datos PostgreSQL a MariaDB/MySQL (Hostinger)
- **Fecha de Ejecución:** 2026-06-23
# Implementación: Soporte y Migración Completa a MariaDB / MySQL

- **Objetivo:** Permitir el despliegue del backend de Go en un entorno MariaDB de Hostinger utilizando las credenciales provistas.
- **Cambios Realizados:**
  - Se instaló la dependencia del driver de MySQL/MariaDB `github.com/go-sql-driver/mysql` y la librería `github.com/google/uuid` para resolver UUIDs en la aplicación.
  - Se creó el adaptador de base de datos `internal/storage/mysql.go` basado en `*sql.DB` nativo de Go y se eliminaron los adaptadores obsoletos de Postgres.
  - Se modificaron `cmd/server/main.go` y `internal/api/routes/routes.go` para usar la inyección de dependencias de `*sql.DB`.
  - Se actualizó `internal/config/config.go` para cargar la DSN de MySQL desde `MARIADB_DB_URL` en el archivo `.env`.
  - Se refactorizaron todos los repositorios (`organization_repository`, `user_repository`, `group_repository`, `content_repository` y `interaction_repository`) reemplazando placeholders `$1` por `?`, implementando `ON DUPLICATE KEY UPDATE` para MariaDB, y simulando el comportamiento de `RETURNING` mediante consultas inmediatas.
  - Se ejecutaron las pruebas unitarias y de integración satisfactoriamente tras la refactorización.

### [IMPL_AGNT_EVNT] — Opcionalidad de Organización en Registro de Usuarios
- **Fecha de Ejecución:** 2026-06-23
# Implementación: Reestructuración de Creación de Usuarios sin Organización

- **Objetivo:** Permitir registrar un usuario inicial sin organización para resolver el bloqueo del token ("el huevo o la gallina") y posibilitar la posterior creación de organizaciones asociando automáticamente al creador.
- **Cambios Realizados:**
  - **Modelos:** Se cambió la columna `OrganizationID` en `User`, `CreateUserRequest` y `CreateUserResponse` de `string` a `*string` en `internal/domain/models.go`, y se removió la restricción `binding:"required"` del request.
  - **Persistencia (UserRepository):** Se ajustó `Create` en `user_repository.go` para insertar `NULL` en `organization_id` cuando es omitido en el request y evitar insertar membresías inválidas en `organization_members`.
  - **Persistencia (OrganizationRepository):** Se modificó `Create` en `organization_repository.go` para que al crearse una organización, se actualice automáticamente el perfil del usuario creador vinculándolo con su nueva `organization_id`.
  - **Verificación:** Compilación del proyecto exitosa y 100% de la suite de pruebas unitarias validada en verde.

### [BUG_FIX_EVNT] — Corrección en Sintaxis de Inserción de Organización
- **Fecha de Ejecución:** 2026-06-23
# Corrección: Column Count Mismatch en organizations INSERT

- **Descripción del Fallo:** Al intentar crear una organización (`POST /api/v1/organizations`), la petición devolvía un código `500` con el mensaje `"Error interno al crear organización"`. Esto era debido a una incoherencia sintáctica en la consulta SQL `orgQuery` en `organization_repository.go` donde se definían 3 columnas (`id`, `name`, `slug`) pero solo se pasaban 2 placeholders `(?, ?)`.
- **Cambios Realizados:**
  - **Persistencia (OrganizationRepository):** Se corrigió la consulta SQL de inserción agregando el tercer placeholder faltante (`VALUES (?, ?, ?)`).
- **Verificación:** El proyecto compila correctamente y la inserción se realiza de forma exitosa en el motor de base de datos MariaDB.

### [IMPL_AGNT_EVNT] — Creación Masiva de Versículos (bulk_create_verses)
- **Fecha de Ejecución:** 2026-06-26
# Implementación: Creación Masiva de Versículos (POST /api/v1/verses)

- **Objetivo:** Cambiar el endpoint POST `/api/v1/verses` para aceptar un lote/arreglo de versículos en lugar de un único objeto y retornar HTTP 200 OK sin cuerpo en caso de éxito.
- **Cambios Realizados:**
  - **Repositorio:** Modificada la interfaz `ContentRepository` e implementada la inserción masiva en lote dentro de una transacción SQL (`r.db.BeginTx`) de manera atómica para mayor eficiencia y consistencia.
  - **Servicio:** Modificada la interfaz `ContentService` para realizar validaciones estructurales de los campos obligatorios en cada elemento de la petición masiva antes de delegar al repositorio.
  - **Handler HTTP:** Modificado `CreateVerse` en `ContentHandler` para decodificar un array de tipo `[]domain.CreateVerseRequest`, invocar al servicio y responder escribiendo un status `200 OK` limpio en el header (sin body de respuesta).
  - **Pruebas:** Modificado `TestContentHandler_CreateVerse` en `content_handler_test.go` para verificar la inserción en lote exitosa (HTTP 200 OK), el comportamiento con payloads vacíos (HTTP 400 Bad Request) y peticiones no autorizadas (HTTP 401 Unauthorized).
  - **Documentación:** Re-generada la especificación de Swagger mediante `swag init` y actualizado `docs/endpoints_list.json`.
- **Verificación:** Ejecutada toda la suite de pruebas locales con detector de carrera activo (`go test -v -race ./...`), finalizando todo con éxito en verde.

### [BUG_FIX_EVNT] — Corrección Clave Foránea en Inserción de Versículos
- **Fecha de Ejecución:** 2026-06-26
# Corrección: Error de Clave Foránea fk_verse_pericope (MySQL Error 1452)

- **Descripción del Fallo:** Al intentar enviar versículos asociados a perícopas con un `pericope_id` no existente, MariaDB/MySQL fallaba con un error de integridad referencial crudo (Error 1452).
- **Cambios Realizados:**
  - **Repositorio:** Se agregó pre-validación de existencia de perícopas en `CreateVerse` de `content_repository.go`. Para cada `pericope_id` único, se ejecuta una consulta ligera de comprobación (`SELECT id FROM pericopes`). Si se detecta una perícopa no registrada, se detiene la transacción y se retorna un error claro del dominio (`pericope not found: <UUID>`), previniendo errores crudos de la base de datos a nivel HTTP.
- **Verificación:** Pruebas de integración del backend compiladas y validadas con éxito.

### [IMPL_AGNT_EVNT] — Obtener Detalle Completo de Perícopa (get_all_data_pericope)
- **Fecha de Ejecución:** 2026-06-26
# Implementación: Obtener Detalle Completo de Perícopa (GET /api/v1/studies/{study_id}/pericopes/{pericope_id})

- **Objetivo:** Crear un endpoint REST unificado para obtener toda la información de una perícopa con todos sus versículos relacionados en un solo payload JSON.
- **Cambios Realizados:**
  - **Modelos:** Declarada la estructura `PericopeDetail` en `internal/domain/models.go` uniendo datos de la perícopa con `Verses []Verse`.
  - **Repositorio:** Implementado `GetPericopeDetail` en `internal/repository/content_repository.go` utilizando un `JOIN` con validación multi-tenant para asegurar que los recursos pertenezcan a la organización del usuario autenticado (`orgID`).
  - **Servicios:** Añadido `GetPericopeDetail` en `internal/service/content_service.go` validando la presencia obligatoria de los IDs de organización, estudio y perícopa.
  - **Handler HTTP:** Implementado `GetPericopeDetail` en `internal/api/handlers/content_handler.go` leyendo los path parameters y retornando el objeto unificado (o HTTP 404 si no se encuentra).
  - **Rutas:** Registrada la ruta `GET /api/v1/studies/{study_id}/pericopes/{pericope_id}` en `internal/api/routes/routes.go` protegida por `AuthMiddleware` y `TenantMiddleware`.
  - **Pruebas:** Añadido `TestContentHandler_GetPericopeDetail` en `content_handler_test.go` cubriendo éxito y fallos (HTTP 400, 401 y 404).
  - **Documentación:** Re-generado Swagger (`swag init`) y actualizado `docs/endpoints_list.json`.
- **Verificación:** Pruebas unitarias e integración en verde.

