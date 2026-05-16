# Verificación — Cómo demostrar que el trabajo funciona

> Regla de oro: **el agente no dice "funciona", lo demuestra**.
> Toda funcionalidad (feature) termina con evidencia ejecutable, nunca con afirmaciones conceptuales.

---

## Niveles de Verificación

### Nivel 1 — Tests Unitarios (Obligatorio)
Cualquier función, método o estructura lógica exportada dentro de `internal/` debe contar con su correspondiente suite de pruebas en un archivo `_test.go` que garantice:
1.  **Camino feliz (Happy Path):** El flujo correcto con entradas válidas.
2.  **Caminos de error:** Validación y aserción de cada variable de error (`var Err...`) cuando se inyectan datos corruptos, faltantes o extremos.

Comando estándar de ejecución:
```bash
go test -v -cover ./internal/...

```

### Nivel 2 — Test de Integración HTTP (Obligatorio para Features de Red/API)

Las características que exponen endpoints o modifican la API REST se verifican levantando servidores en memoria utilizando el paquete nativo `net/http/httptest`. Queda prohibido asumir el correcto comportamiento de los Handlers sin un test de integración que emule el ciclo de vida de la petición HTTP.

Ejemplo estructural en Go:

```go
func TestCreateNoteHandler_Integration(t *testing.T) {
	// 1. Configurar entorno aislado (directorio temporal para storage)
	tmpDir := t.TempDir()
	store := storage.NewJSONStorage(tmpDir + "/notes.json")
	handler := ports.NewHTTPHandler(store)

	// 2. Construir la petición HTTP simulada
	body := `{"title": "Nueva sesión"}`
	req := httptest.NewRequest("POST", "/api/v1/notes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	// 3. Ejecutar el Handler real
	handler.CreateNote(rec, req)

	// 4. Aserciones estrictas
	if rec.Code != http.StatusCreated {
		t.Errorf("se esperaba código 201; obtenido %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "id") {
		t.Errorf("el cuerpo de la respuesta no contiene un ID válido")
	}
}

```

### Nivel 3 — Verificación de Contrato y Documentación (Swagger / OpenAPI)

Toda característica que cree, modifique o elimine un endpoint HTTP debe ser documentada de forma obligatoria utilizando anotaciones declarativas de Swagger directamente sobre el código del Handler.

1. **Generación de Spec:** El agente debe ejecutar la herramienta de generación (ej. `swag init` desde la raíz o el comando equivalente del proyecto) para compilar las anotaciones en los archivos estáticos de Swagger (`docs/swagger.json` o `docs/swagger.yaml`).
2. **Validación de Compilación:** Queda estrictamente prohibido modificar los archivos de Swagger manualmente. Toda la documentación de los parámetros de entrada, esquemas de structs, códigos de respuesta (200, 400, 401, 500) y seguridad (JWT) debe derivar de los comentarios estructurados en Go.
3. **Contrato Local:** El endpoint de la interfaz de usuario de Swagger (`/swagger/index.html`) debe levantarse con éxito localmente en el Smoke Test y reflejar fielmente los cambios realizados.

### Nivel 4 — Smoke Test Manual (Recomendado)

Antes de enviar el Pull Request o cerrar la sesión de desarrollo, ejecuta un flujo *end-to-end* real compilando el binario local, atacando el servidor temporal mediante peticiones `curl` y verificando la disponibilidad de la documentación interactiva.

```bash
# 1. Regenerar documentación de Swagger y arrancar el servidor
swag init -g cmd/server/main.go
PORT=8080 STORAGE_PATH=/tmp/notes_smoke.json go run cmd/server/main.go &
SERVER_PID=$!

# 2. Esperar un segundo y validar el contrato Swagger y los endpoints
curl -I http://localhost:8080/swagger/doc.json
curl -X POST -H "Content-Type: application/json" -d '{"title":"Prueba"}' http://localhost:8080/api/v1/notes

# 3. Limpieza automática del entorno de humo
kill $SERVER_PID
rm /tmp/notes_smoke.json

```

### Nivel 5 — Trazabilidad de Requerimientos (Obligatorio para features con `"sdd": true`)

Cada identificador de requerimiento `R<n>` redactado en `specs/<name>/requirements.md` debe mapearse unívocamente a un método de test concreto (`TestX...`) dentro de la suite de pruebas. El subagente `reviewer` rechazará inmediatamente la entrega si existe una sola brecha de cobertura.

El `implementer` documentará el mapa de correspondencia en `progress/impl_<name>.md`:

## Trazabilidad de Pruebas y Contrato (Go)
- R1 → `TestCreateNoteHandler_Success` (internal/ports/http_test.go)
- R2 → `TestCreateNoteHandler_InvalidJSON` (internal/ports/http_test.go)
- Swagger Spec → Validado y compilado mediante `swag init` cubriendo las respuestas 201 y 400.


---

## Anti-patrones (Qué NO hacer)

* **❌ "El endpoint funciona pero agregaré el Swagger después":** La documentación en Swagger forma parte intrínseca de la definición de "Tarea Terminada" (Definition of Done). Código sin Swagger actualizado es código incompleto.
* **❌ Modificar `swagger.json` a mano:** Alterar la especificación directamente rompe la sincronización con el código fuente en Go. Toda documentación debe provenir de las anotaciones de los Handlers.
* **❌ Pruebas superficiales:** Tests que solo verifican que una función no retorne un error (`err != nil`) pero que omiten comprobar que los datos mutados en el struct de respuesta sean los correctos.
* **❌ Ignorar el Race Detector:** Marcar una característica como completada sin haber verificado que el sistema esté libre de condiciones de carrera concurrentes.

---

## Verificación Final Antes del Cierre

Antes de dar por concluida la tarea técnica, ejecuta el script unificado de validación:

```bash
./init.sh

```

El script interno ejecutará la verificación estricta de formato, generación de specs, linter y concurrencia:

```bash
swag init -g cmd/server/main.go # Verifica que las anotaciones de Swagger compilen sin errores
go fmt ./...
go vet ./...
go test -v -race -cover ./...

```

Si cualquiera de estos comandos falla o arroja advertencias críticas, **no** alteres el estado de la característica a `done`. Registra el comportamiento del fallo o bloqueo en `progress/current.md` y marca la feature en `feature_list.json` con el estado `"blocked"`.

