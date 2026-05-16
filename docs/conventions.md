# Convenciones de código

> Homogeneidad extrema. La IA predice mejor cuando el repositorio se parece
> a sí mismo en todas partes.

## Estilo Go

- **Versión:** Go 1.22+ (haciendo uso de enrutamiento estructurado en `net/http` y tipos genéricos si es necesario).
- **Formato:** Reglas oficiales y estrictas de `go fmt` (u herramientas automáticas como `goimports`).
- **Imports:** Agrupados y ordenados en tres bloques separados por una línea en blanco:
  1. Paquetes de la librería estándar (`stdlib`).
  2. Paquetes externos de terceros (ej. drivers de bases de datos).
  3. Paquetes locales internos del proyecto (`github.com/tu_usuario/semillapp/...`).
- **Strings:** Comillas dobles `"..."` siempre para cadenas de texto comunes. Comillas invertidas (backticks) `` `...` `` exclusivamente para cadenas multilínea, expresiones regulares o etiquetas de structs (JSON tags).
- **Concatenación:** Evitar el operador `+` en bucles o flujos críticos. Usar `fmt.Sprintf` para legibilidad o `strings.Builder` si se requiere optimización de alto rendimiento.

## Nombres y Visibilidad

En Go, la visibilidad se define mediante la capitalización de la primera letra.

| Tipo / Componente       | Convención        | Ejemplo               |
|-------------------------|-------------------|-----------------------|
| Archivos / Carpetas     | `snake_case`      | `storage_json.go`     |
| Paquetes (`package`)    | `lowercase` corto | `storage`, `domain`   |
| Públicos (Exportados)   | `PascalCase`      | `Note`, `LoadNotes`   |
| Privados (No exportados)| `camelCase`       | `note`, `atomicWrite` |
| Constantes              | `camelCase` o PC  | `defaultNotesPath`    |

*Nota: Se prohíbe el uso de `UPPER_SNAKE_CASE` para constantes. Go utiliza `camelCase` o `PascalCase` dependiendo de si se desea exportar la constante fuera del paquete.*

## Estructura de archivo

Cada archivo dentro de `internal/` o `cmd/` empieza con el nombre del paquete, seguido de los bloques de imports ordenados limpiamente:

```go
package storage

import (
	"encoding/json"
	"os"

	"[github.com/tu_usuario/semillapp/internal/domain](https://github.com/tu_usuario/semillapp/internal/domain)"
)

```

## Tests

* **Ubicación:** Un archivo de pruebas por cada módulo, ubicado en la misma carpeta y con el sufijo `_test.go` (ej. `storage_json_test.go`).
* **Aislamiento de I/O:** Cada test que requiera interactuar con el sistema de archivos debe generar un directorio temporal usando `t.TempDir()` provisto por el SDK nativo, el cual se destruye automáticamente al finalizar el test.
* **Estructura:** Se prefiere el uso de *Table-Driven Tests* combinados con `t.Run("Nombre del caso", func(t *testing.T) { ... })` para evaluar múltiples escenarios (éxito, fallos, bordes).
* **Nombres de test:** Siempre empiezan con el prefijo `Test` seguido del método o comportamiento en PascalCase: `TestLoadNotes_FileNotFound` o `TestSaveNotes_AtomicSuccess`.

## Manejo de errores

Los errores en Go son valores. No se usan excepciones ni bloques try/catch. Los errores del dominio se definen como variables globales exportadas en la capa de dominio:

```go
package domain

import "errors"

// ErrNoteNotFound se lanza cuando una nota requerida no existe en la persistencia.
var ErrNoteNotFound = errors.New("note not found")

// ErrCorruptedStorage se lanza cuando el origen de datos local no puede ser parseado.
var ErrCorruptedStorage = errors.New("storage file is corrupted")

```

Al propagar un error, la capa de infraestructura debe envolverlo para añadir contexto sin perder el tipo original usando `%w`:

```go
if err != nil {
    return fmt.Errorf("failed to load json file: %w", err)
}

```

La capa de entrada (`ports/http`) es la encargada de desencapsular el error con `errors.Is()`, mapearlo a un código de estado HTTP adecuado (ej. `404 Not Found`) y retornar un JSON estructurado seguro al cliente Flutter, ocultando los logs del sistema internos.

## Comentarios

Por defecto **no** se escriben comentarios explicativos dentro del cuerpo de las funciones o métodos. El código debe ser auto-explicativo mediante nombres descriptivos de variables y funciones cortas.

Solo se permiten comentarios internos cuando explican un *por qué* técnico no obvio (workarounds de bajo nivel o control de concurrencia sutil).

**Regla de Oro en Go:** Toda entidad exportada (estructuras, interfaces, funciones o variables que empiecen con Mayúscula) **DEBE** contar con un comentario de documentación en la línea inmediatamente superior que comience con el nombre de la entidad misma.

```go
// Note representa la entidad de dominio inmutable para las lecciones.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

```

