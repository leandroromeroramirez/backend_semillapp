
# Spec Driven Development (SDD)

> Este proyecto sigue un flujo estilo Kiro: requirements → design → tasks → code.
> El código en Go no se escribe hasta que el spec técnico está aprobado por un humano.

## Estructura

Cada feature nueva (`"sdd": true` en `feature_list.json`) tiene una carpeta dedicada en cuanto deja el estado `pending`:


specs//
├── requirements.md   # QUÉ se necesita (EARS notation)
├── design.md         # CÓMO se construirá (Structs, Interfaces, Handlers en Go)
└── tasks.md          # PASOS concretos a implementar (Checklist ejecutable)


El `feature-name` coincide exactamente con el campo `name` de `feature_list.json`.

## Estados de una feature

| Estado         | Significado                                                    |
|----------------|----------------------------------------------------------------|
| `pending`      | Sin spec. El `spec_author` es el primero en actuar.            |
| `spec_ready`   | Spec redactado. Esperando aprobación humana. NO se toca código Go. |
| `in_progress`  | Spec aprobado. El subagente `implementer` está trabajando.     |
| `done`         | Código con `go test` en verde, `reviewer` aprobó, sesión cerrada. |
| `blocked`      | Atascado. Razón técnica documentada en `progress/current.md`.   |

## La puerta de aprobación humana

El flujo automático se detiene **una vez**: cuando el `spec_author` termina de redactar sus tres archivos Markdown, marca la feature como `spec_ready` y se detiene. El desarrollador humano lee `specs/<feature>/` y escribe "aprobado" (o solicita cambios).

Solo entonces el `leader` realiza la transición `spec_ready → in_progress` y arranca al `implementer`.


pending → [spec_author] → spec_ready → ⏸ HUMANO → in_progress → [implementer → reviewer] → done



## requirements.md — EARS estricto

Las requerimientos se redactan usando la sintaxis **EARS** (Easy Approach to Requirements Syntax). Cada requerimiento es un párrafo numerado con uno de estos cinco patrones idiomáticos:

| Patrón         | Plantilla                                                   |
|----------------|-------------------------------------------------------------|
| **Ubicuo**     | `El sistema DEBE <acción>.`                                 |
| **Evento**     | `CUANDO <disparador>, el sistema DEBE <acción>.`            |
| **Estado**     | `MIENTRAS <estado>, el sistema DEBE <acción>.`              |
| **Opcional**   | `DONDE <feature opcional>, el sistema DEBE <acción>.`       |
| **No deseado** | `SI <evento no deseado> ENTONCES el sistema DEBE <acción>.` |

Reglas duras:
- Cada requerimiento tiene un ID único y estable: `R1`, `R2`, ...
- Cada requerimiento DEBE ser verificable por al menos un test concreto de Go (`_test.go`).
- No mezcles varios `DEBE` en un mismo ítem. Si hay más de una acción, divídelo en múltiples IDs.
- Queda prohibido el uso de verbos ambiguos o blandos ("podría", "puede", "soporta"). Solo se permite `DEBE` / `NO DEBE`.

Ejemplo:


## R1
CUANDO un cliente realiza una petición HTTP POST a `/api/v1/notes` con un cuerpo JSON válido, el sistema DEBE retornar un estado HTTP 201 Created y el struct persistido en el cuerpo.

## R2
SI el JSON recibido en el cuerpo de la petición no contiene el campo obligatorio `title` ENTONCES el sistema DEBE responder con un estado HTTP 400 Bad Request y un mapa de errores explícito en formato JSON.



## design.md — decisiones técnicas en Go

Captura las definiciones técnicas **antes** de tirar líneas de código:

* **Ficheros:** Qué archivos dentro de `internal/` o `cmd/` se crean o modifican.
* **Contratos y Datos:** Qué nuevas `interfaces`, `structs` o firmas de funciones/métodos aparecen (ej. `type NoteRepository interface`).
* **Control de Errores:** Qué variables de error nombradas (ej. `var ErrNoteNotFound = errors.New(...)`) o tipos custom se añaden al paquete.
* **Rendimiento y Concurrencia:** Si la feature requiere el uso de *goroutines*, *channels* o *mutexes*, detalla cómo se garantizará la seguridad en memoria (Thread-Safety).
* **Alternativas:** Qué arquitectura, librería o enfoque alternativo se descartó y por qué (mínimo una alternativa obligatoria).

No reasignes los principios generales del proyecto — apóyate en `docs/architecture.md` y `docs/conventions.md`. El `design.md` documenta los puntos específicos donde tu feature interactúa con los límites de esas capas.

## tasks.md — checklist ejecutable

Pasos técnicos discretos en orden secuencial, cada uno con su respectiva casilla de verificación. Cada tarea (`T<n>`) debe referenciar explícitamente al menos un ID de requerimiento `R<n>` que mitiga o cubre.

Ejemplo:


- [ ] T1 — Definir struct `Note` e interfaz `Repository` en `internal/domain/note.go`. Cubre: R1.
- [ ] T2 — Implementar el Handler HTTP para el endpoint POST `/api/v1/notes` en `internal/ports/http.go`. Cubre: R1, R2.
- [ ] T3 — Añadir test de integración `TestCreateNote_Success` en `internal/ports/http_test.go`. Cubre: R1.
- [ ] T4 — Añadir test unitario de validación `TestCreateNote_MissingTitle` en `internal/ports/http_test.go`. Cubre: R2.



El subagente `implementer` marca con una `[x]` cada tarea conforme la completa en el editor. El `reviewer` rechazará el trabajo si detecta alguna casilla vacía `[ ]` que no tenga una justificación técnica documentada en `progress/impl_<name>.md`.

## Trazabilidad (Regla Dura)

* Cada función de prueba en tus archivos `_test.go` debe poder mapearse unívocamente a un requerimiento `R<n>` de su spec.
* Cada `R<n>` debe contar obligatoriamente con una red de seguridad de al menos un test en Go.
* El subagente `reviewer` audita esta correspondencia de forma estricta y emitirá un veredicto de cambios requeridos si hay brechas de cobertura.

El `implementer` documenta de forma obligatoria este mapeo de trazabilidad en el archivo `progress/impl_<name>.md`:


## Trazabilidad de Pruebas (Go)
- R1 → `TestCreateNote_Success` (Prueba de integración del puerto HTTP)
- R2 → `TestCreateNote_MissingTitle` (Prueba unitaria de validación del Handler)
- R3 → `TestNoteRepository_AtomicSave` (Prueba unitaria de persistencia en disco)



## Documentación de Endpoints (Regla Dura)

* Después de crear un endpoint nuevo o modificar uno existente, el archivo `docs/endpoints_list.json` DEBE ser actualizado obligatoriamente para documentar la nueva ruta, métodos, payloads y requerimientos de autorización.
* Adicionalmente, el programador o agente DEBE regenerar de forma obligatoria y automática la documentación de Swagger utilizando la herramienta `swag` (ej. ejecutando `go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/server/main.go`) para asegurar que los archivos autogenerados en `docs/` (`docs.go`, `swagger.json`, `swagger.yaml`) reflejen siempre los últimos cambios de la API.

## Cuándo NO aplica SDD

Las tareas técnicas o refactorizaciones globales marcadas con `"sdd": false` o que carezcan de la bandera `sdd` en el archivo `feature_list.json` NO generan la terna de archivos spec. La metodología SDD se aplica estrictamente hacia el desarrollo incremental de nuevas características del producto.

