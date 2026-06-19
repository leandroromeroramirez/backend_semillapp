# Diseño Técnico: API de Autenticación

## Ficheros Afectados
- [NEW] `internal/domain/auth.go`: Definición de structs inmutables para las peticiones de login (`LoginRequest`, `AuthResponse`) e interfaces de servicios o repositorios necesarios.
- [NEW] `internal/ports/http/auth_handler.go`: Implementación del enrutador y handlers para manejar los endpoints POST `/api/v1/auth/login`.
- [NEW] `internal/ports/http/auth_handler_test.go`: Suite de pruebas unitarias y de integración para validar las peticiones de login.
- [MODIFY] `cmd/server/main.go` o donde se definan las rutas: Registro del nuevo endpoint `/api/v1/auth/login` en el enrutador HTTP nativo.

## Contratos y Datos
- **Structs**:
  - `LoginRequest`: Estructura que captura la solicitud JSON que contiene `Email` y `Password`.
  - `AuthResponse`: Estructura que envuelve la respuesta exitosa con el campo `Token` (JWT string) y los posibles roles o id de la organización si aplica.
- **Interfaces**:
  - `AuthService`: Puerto primario que define la firma de la función de validación de credenciales (ej: `Login(ctx context.Context, email, password string) (string, error)`).

## Control de Errores
- `var ErrInvalidCredentials = errors.New("credenciales inválidas")`: Devuelto por el servicio cuando la contraseña o el email no coinciden. Se debe mapear a HTTP 401.
- `var ErrMissingFields = errors.New("campos obligatorios faltantes")`: Para indicar fallos en el parsing HTTP 400.

## Seguridad y Concurrencia
- Se requiere que las contraseñas que transiten no se escriban nunca en logs del servidor en texto plano.
- El handler operará sin mantener estados globales para garantizar seguridad thread-safe por cada goroutine de la petición HTTP nativa de Go.

## Alternativas Descartadas
- Implementar el hash de contraseñas de manera nativa (bcrypt). Si el entorno lo requiere se implementará, pero como plan principal, se buscará una posible integración con el login expuesto de Supabase Auth dado el stack del proyecto (mencionado en `architecture.md`). En cualquier caso, el puerto mantendrá la inmutabilidad de esta decisión separando la capa `domain/` de `storage/`.
