# Comandos Go para semillApp

A continuación se listan los comandos necesarios para ejecutar el proyecto, recompilar la documentación y lanzar los tests.

## 1. Ejecutar el Servidor Localmente

Para arrancar el backend en modo desarrollo (conectado a Supabase según el archivo `.env`), ejecuta:

```bash
go run ./cmd/server
```

El servidor iniciará por defecto en el puerto `8080` y mostrará: `Starting server on port 8080`.

## 2. Consultar Swagger (Documentación de la API)

Una vez que el servidor esté corriendo, puedes visualizar e interactuar libremente con la documentación de la API visitando la siguiente URL en tu navegador:

👉 **[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**

## 3. Actualizar la Documentación de Swagger

Si modificas o añades nuevos endpoints y necesitas que la documentación de Swagger se regenere, ejecuta el siguiente comando en la raíz del proyecto:

```bash
swag init -g cmd/server/main.go
```
*(Nota: Requiere tener instalado swag globalmente con `go install github.com/swaggo/swag/cmd/swag@latest`)*

## 4. Ejecutar las Pruebas

Para correr todos los tests (con detección de condiciones de carrera) y verificar la salud del proyecto:

```bash
go test -v -race ./...
```

## 5. Limpiar y Descargar Dependencias

Para asegurar que todas las dependencias del `go.mod` están sincronizadas:

```bash
go mod tidy
```
