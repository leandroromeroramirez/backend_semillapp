# CHECKPOINTS — Evaluación del estado final (Backend Go)

> En sistemas multi-agente no se evalúa el camino, se evalúa el destino.
> Estos son los puntos de control objetivos que un juez (humano o IA) utiliza
> para decidir si el código y el repositorio del backend están sanos.

---

## C1 — El arnés está completo

- [ ] Existen los 4 archivos base de control en la raíz: `AGENTS.md`, `init.sh`, `feature_list.json`, y `progress/current.md`.
- [ ] Existen los 4 documentos maestros de ingeniería: `docs/architecture.md`, `docs/conventions.md`, `docs/spec.md`, y `docs/verification.md`.
- [ ] El script de inicialización técnica `./init.sh` se ejecuta y termina con código de salida `0` (exit code 0).

## C2 — El estado es coherente

- [ ] Existe como máximo una única funcionalidad (feature) con estado `in_progress` en `feature_list.json`.
- [ ] Toda feature marcada como `done` cuenta con pruebas asociadas en archivos `_test.go` que pasan con éxito.
- [ ] El archivo `progress/current.md` está completamente limpio o describe con precisión la sesión de desarrollo activa (no arrastra basura ni resúmenes de sesiones pasadas).

## C3 — El código respeta la arquitectura Go

- [ ] La estructura del código en `internal/` y `cmd/` contiene única y exclusivamente los paquetes autorizados y mapeados en `docs/architecture.md` (Domain, Storage, Ports).
- [ ] El archivo `go.mod` no contiene dependencias externas complejas, pesadas o no autorizadas por la arquitectura del proyecto.
- [ ] Queda erradicado del código cualquier uso de `print()`, `println()`, `fmt.Print()` o `panic()` huérfanos utilizados para depuración temporal, así como comentarios `// TODO` que no estén vinculados a un identificador de ticket válido.

## C4 — La verificación es real e idiomática

- [ ] Por cada archivo fuente `.go` con lógica de negocio o de infraestructura existe un archivo hermano de pruebas con el sufijo `_test.go`.
- [ ] Las pruebas que requieren I/O simulan operaciones en disco utilizando la utilidad nativa `t.TempDir()`, evitando por completo mocks artificiales del sistema de archivos.
- [ ] El comando `go test -v -race -cover ./...` se ejecuta con éxito, arroja 0 fallos, no detecta condiciones de carrera y certifica que la cobertura del código modificado es igual o superior al **80%**.
- [ ] Si la feature modifica o añade endpoints, la documentación de Swagger se regeneró mediante `swag init` y compila correctamente sin warnings de sintaxis.

## C5 — La sesión se cerró correctamente (Lifecycle)

- [ ] No existen archivos huérfanos, temporales o binarios compilados sospechosos desprotegidos fuera de las exclusiones del `.gitignore` (ej. archivos `.tmp`, ejecutables locales).
- [ ] El archivo `progress/history.md` cuenta con el registro cronológico incremental de la sesión que se está cerrando.
- [ ] La última funcionalidad trabajada refleja fielmente su estado real (`done` o `blocked`) en el archivo maestro de control.

## C6 — Spec Driven Development (SDD)

- [ ] Toda feature con la bandera `"sdd": true` en estado `spec_ready`, `in_progress` o `done` posee su carpeta de especificación técnica `specs/<name>/` con la terna obligatoria: `requirements.md`, `design.md`, y `tasks.md`.
- [ ] El archivo `requirements.md` utiliza estrictamente la sintaxis de la notación **EARS** (ver `docs/spec.md`).
- [ ] Toda feature finalizada (`done`) que requería SDD tiene el 100% de sus casillas técnicas marcadas como completadas `[x]` dentro de su archivo `tasks.md`.
- [ ] Cada identificador de requerimiento `R<n>` listado en las especificaciones está cubierto y mapeado explícitamente a una función de prueba unitaria o de integración verificable en los archivos `_test.go`.

---

**Cómo usar este archivo:** El agente encargado de la revisión técnica (`.gemini/agents/reviewer.md` o el validador del CI/CD) recorre de forma exhaustiva cada una de estas casillas de verificación, marcando con una `[x]` las cumplidas y rechazando de forma fulminante el cierre de la sesión o la integración del código si detecta un solo recuadro en blanco `[ ]` dentro de los criterios C1 al C6.