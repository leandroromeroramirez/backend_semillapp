# Arquitectura — Qué significa "hacer un buen trabajo"

> Este documento define el estándar de calidad del backend. Los agentes revisores
> evalúan código contra este archivo. Si no está aquí, no es un requisito.

## Principios

1. **Capas claras (Hexagonal / Puertos y Adaptadores).** El proyecto se organiza estrictamente en tres paquetes dentro de `internal/`:
   - `domain/` — Modelos de negocio puros (`Note`) y definiciones de interfaces (puertos). No importa frameworks ni librerías de terceros.
   - `storage/` — Adaptadores de infraestructura para persistencia (archivos JSON o PostgreSQL/Supabase si se habilita).
   - `ports/http/` — Adaptadores de entrada para la API REST (Handlers, enrutamiento, parsing de JSON).
   No introducir capas ni abstracciones adicionales (servicios genéricos complejos, middlewares innecesarios, ORMs) hasta que haya una razón concreta documentada en `feature_list.json`.

2. **Sin dependencias externas complejas.** Se prioriza el uso estricto de la librería estándar de Go (`stdlib`). Para el servidor HTTP se usará el enrutador nativo `net/http` (Go 1.22+ con soporte de métodos estructurados). Si una feature requiere una dependencia externa pesada, primero se discute (estado `blocked`).

3. **Errores explícitos y tipados.** Fiel al diseño idiomático de Go, queda terminantemente prohibido ocultar errores o retornar `nil` en lugar de fallos reales. Las funciones que puedan fallar deben devolver variables de error nombradas y exportadas (ej. `var ErrNoteNotFound = errors.New("note not found")`) para permitir aserciones limpias con `errors.Is()`.

4. **Inmutabilidad en el paso de datos.** Los modelos de dominio en la capa `domain/` se tratan como estructuras inmutables en sus métodos de mutación. Modificar un atributo implica recibir los datos por valor o retornar una nueva instancia explícita mediante funciones factoría para evitar efectos secundarios debido al uso compartido de punteros en entornos concurrentes.

5. **Atomicidad en disco.** Toda escritura local orientada a persistencia JSON se hace primero escribiendo en un archivo temporal (`.notes.json.tmp`) en el mismo directorio y luego reemplazando el archivo original usando de forma atómica la función del sistema operativo `os.Rename()`. Nunca dejar el archivo principal corrupto o a medio escribir ante un pánico o interrupción del proceso.

## Integración con la App Móvil (Flutter) y Base de Datos

Este backend actúa como la capa de abstracción de seguridad, lógica y control de concurrencia entre la aplicación Flutter y la persistencia de datos (Supabase/PostgreSQL).

- **Catálogo de endpoints:** Se expone y documenta de forma estricta en `docs/list_endpoint.md`.
- **Inyección de Configuración:** Las credenciales y variables de entorno (como la URL de Supabase o el puerto del servidor) se cargan explícitamente al arranque en el archivo `main.go` usando `os.Getenv()`. Está prohibido hardcodear secretos en el repositorio.
- **Autenticación:** El middleware de la capa de puertos verificará y deserializará los tokens JWT inyectados en la cabecera `Authorization: Bearer <token>`. Las peticiones sin token o con firmas corruptas deben ser rechazadas inmediatamente con un código HTTP `401 Unauthorized`.

Cuando una feature requiera exponer o alterar un contrato de red, el `spec_author` DEBE:
1. Validar que el diseño de los structs JSON de entrada y salida esté mapeado en `docs/list_endpoint.md`.
2. Si se requiere una mutación en las tablas de la base de datos, el script de migración SQL debe declararse en la especificación antes de tocar el código.

## Flujo de datos


App Flutter (REST) ─→  ports/http/ (Handlers / Middleware JWT)
│
├─ Parsea JSON a structs de Go
│
└─→  domain/ (Modelos / Casos de Uso / Validaciones)
│
└─→  storage/ (Adaptadores)
│
├─ Local: .notes.json (Atomic write)
└─ Remoto: Supabase (SQL Nativo)



## Qué NO hacer

- No usar `panic()` para el flujo normal de control de errores de la aplicación o validaciones de entrada. El pánico queda reservado exclusivamente para fallos catastróficos de infraestructura al arrancar (ej. imposibilidad de enlazar el puerto TCP).
- No mezclar lógica de infraestructura HTTP (leer cabeceras, escribir códigos de estado HTTP) dentro del paquete `domain/` ni en la capa de `storage/`.
- No inicializar conexiones a la base de datos o lecturas de archivos I/O dentro de bucles de peticiones o de forma interna en los Handlers. Los clientes de storage se inicializan una sola vez en el `main.go` y se inyectan como dependencias a los componentes que los requieran.
- No utilizar la directiva `util` o crear paquetes cajón de sastre como `utils/` o `helpers/`. Cada función o struct debe tener una responsabilidad clara y habitar en su respectivo dominio conceptual.

