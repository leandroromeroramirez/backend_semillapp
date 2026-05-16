
# AGENTS.md — Mapa de navegación para agentes de IA (Backend Go)

> Este archivo es el **punto de entrada** para cualquier agente de IA (LLM, Copilot o Agente Autónomo) que trabaje en este repositorio backend. NO es una biblia de reglas genéricas: es un **mapa operativo**. Lee solo lo que necesites cuando lo necesites (divulgación progresiva).

---

## 1. Antes de empezar (Obligatorio)

1. **Verificación del Entorno:** Ejecuta `go version` y luego el script de inicialización local `./init.sh` (o en su defecto `go mod tidy` y `go mod verify`). Asegúrate de que termine sin errores. Si falla, **detén el proceso** y resuelve el entorno antes de modificar una sola línea de código.
2. **Contexto de Sesión:** Lee `progress/current.md` para entender exactamente en qué estado quedó la última sesión de desarrollo.
3. **Control de Características:** Lee `feature_list.json`. Toda nueva funcionalidad marcada con `"sdd": true` pasa obligatoriamente por **Spec Driven Development (SDD)** (ver `docs/specs.md` y §4 de este archivo).
4. **Validación de Especificaciones:** Lee `docs/specs.md` antes de redactar, alterar o procesar cualquier especificación técnica o archivo de la tarea.

---

## 2. Mapa del Repositorio (Estándar Go)

| Archivo / Carpeta            | Qué contiene                                                                | Cuándo leerlo |
|------------------------------|-----------------------------------------------------------------------------|---------------|
| `feature_list.json`          | Lista de tareas del proyecto con estado (`pending` / `spec_ready` / `in_progress` / `done` / `blocked`) | Siempre, al iniciar la sesión |
| `progress/current.md`        | Estado, notas y bloqueos de la sesión de desarrollo actual                  | Siempre, al iniciar la sesión |
| `progress/history.md`        | Bitácora *append-only* (historial cronológico) de sesiones anteriores       | Si necesitas contexto histórico o entender decisiones pasadas |
| `specs/<feature>/`           | Carpeta por feature: `requirements.md` + `design.md` + `tasks.md`           | Antes de implementar cualquier feature con `"sdd": true` |
| `docs/architecture.md`       | Manifiesto de calidad: Qué significa "hacer un buen trabajo" en Go (CQRS, Capas) | Antes de diseñar o estructurar código |
| `docs/conventions.md`        | Reglas de estilo Go, manejo explícito de errores (`if err != nil`), structs y testing | Antes de escribir código |
| `docs/specs.md`              | Proceso SDD: Notación EARS, estructura de los 3 archivos y compuerta humana | Antes de redactar o validar un spec |
| `docs/verification.md`       | Métodos de verificación y trazabilidad de requerimientos vs endpoints/tests | Antes de declarar una tarea como `done` |
| `CHECKPOINTS.md`             | Criterios objetivos y técnicos de "estado final correcto" (Zero-allocs, concurrency) | Para auto-evaluar tu código antes del PR |
| `.gemini/agents/`            | Definiciones de roles y prompts de subagentes (`leader`, `spec_author`, etc.) | Si estás coordinando u orquestando subagentes |
| `cmd/`                       | Puntos de entrada de la aplicación (ej. `cmd/server/main.go`, migraciones)   | Durante la fase de inicialización o cableado |
| `internal/`                  | Código privado de la aplicación (capas de HTTP/gRPC handlers, Dominio, Repositorios) | Durante la fase de implementación |
| `pkg/`                       | Código público o librerías utilitarias compartidas (si aplica)              | Si se requiere exponer utilidades a otros servicios |

---

## 3. Reglas Duras (No Negociables)

*   **Enfoque Único:** Ejecuta **una sola feature a la vez**. Queda estrictamente prohibido mezclar refactorizaciones, correcciones de estilo o cambios de múltiples tareas en la misma sesión.
*   **Cero "Done" sin Cobertura:** No marques una tarea como `done` si los tests unitarios o de integración no están en verde. Ejecuta la suite completa (`go test ./...`) y asegura que la cobertura cumpla con el estándar mínimo del proyecto (80%).
*   **Respeto al Flujo SDD:** Toda feature con `"sdd": true` debe ser procesada obligatoriamente por el rol de `spec_author` y obtener **aprobación humana explícita** antes de generar código en `internal/` o `cmd/`.
*   **Compuerta de Aprobación Humana:** El agente con rol de `leader` detendrá de forma estricta el flujo en el estado `spec_ready` y esperará la interacción del usuario.
*   **Documentación en Tiempo Real:** Registra tus avances, hallazgos y cambios en `progress/current.md` **mientras** trabajas, no al final de la sesión.
*   **Higiene del Repositorio:** Deja el espacio de trabajo completamente limpio antes de dar por terminada la sesión (ver §5).
*   **Cero Inventiva:** Si desconoces el funcionamiento de una API interna, un query SQL, un mock o una regla de negocio, consulta primero en `docs/`. No asumas ni inventes soluciones fuera del estándar idiomático de Go.

---

## 4. Flujo de Trabajo (SDD)

pending → [spec_author] → spec_ready → ⏸ PAUSA HUMANA → in_progress → [implementer → reviewer] → done

1. El **leader** detecta la primera funcionalidad en estado `pending` que tenga la bandera `"sdd": true`.
2. El **leader** invoca al subagente **spec_author**, el cual genera la estructura `specs/<feature_name>/{requirements,design,tasks}.md` y actualiza el estado en `feature_list.json` a `spec_ready`.
3. **Pausa de Control:** El desarrollador humano inspecciona la especificación técnica en `specs/<feature_name>/` y otorga su aprobación (o solicita cambios/ajustes).
4. **Paso a Desarrollo:** Una vez aprobado por el humano, el **leader** cambia el estado de la tarea a `in_progress` y activa al **implementer**.
5. El **implementer** ejecuta las subtareas detalladas en `tasks.md` de forma secuencial y ordenada, marcando cada casilla completada con `[x]`.
6. El **reviewer** analiza el código de Go resultante, valida la trazabilidad del requerimiento (`R<n>`) contra los tests creados en los archivos `_test.go` y aprueba o rechaza el cambio.
7. **Cierre de Ciclo:** Tras la aprobación del revisor, el **implementer** actualiza el estado global de la feature a `done` y traslada la bitácora a `progress/history.md`.

---

## 5. Cierre de Sesión (Lifecycle)

Antes de suspender la ejecución o entregar el control al usuario, el agente debe ejecutar obligatoriamente los siguientes pasos:

1. **Garantía de Estabilidad:** Ejecuta `./init.sh` o el comando `go test -v -race ./...` (con detector de condiciones de carrera activado) y verifica que el 100% de los tests pasen exitosamente.
2. **Actualización del Estado:** Si la característica fue completada con éxito, cambia su `status` a `"done"` en `feature_list.json`.
3. **Consolidación del Historial:** Transfiere el contenido y resumen de los cambios de `progress/current.md` al final de `progress/history.md`.
4. **Reinicio de Plantilla:** Limpia el archivo `progress/current.md`, dejándolo vacío únicamente con su estructura o plantilla inicial para la siguiente sesión.
5. **Remoción de Basura:** Asegúrate de no dejar archivos temporales, logs residuales, instrucciones `print()` o `panic()` de depuración o comentarios `// TODO` huérfanos y sin el contexto de un ticket o issue válido. Corre siempre `go fmt ./...` antes de cerrar.

---

## 6. Si te Bloqueas

*   Detente inmediatamente. Relee los archivos de arquitectura, especificaciones y diseño pertinentes dentro de la carpeta `docs/`.
*   Si una herramienta interna, base de datos (PostgreSQL/SQLite), o pipeline de CI/CD no responde como se espera, **no diseñes un parche o workaround oculto**. Describe de forma detallada el motivo exacto del bloqueo en `progress/current.md`, cambia el estado de la tarea en `feature_list.json` a `"blocked"` y da por finalizada tu sesión para la intervención humana.
