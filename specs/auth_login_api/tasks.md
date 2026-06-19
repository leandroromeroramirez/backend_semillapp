# Tareas de Implementación

- [x] T1 — Definir structs inmutables `LoginRequest`, `AuthResponse` y la interfaz `AuthService` en `internal/domain/auth.go`. Cubre: R1, R2.
- [x] T2 — Declarar las variables de error `ErrInvalidCredentials` y `ErrMissingFields` en `internal/domain/auth.go`. Cubre: R3, R4.
- [x] T3 — Crear el `AuthHandler` en `internal/ports/http/auth_handler.go` implementando la decodificación del JSON y manejo de validaciones de `Email` y `Password`. Cubre: R3.
- [x] T4 — Conectar la invocación al `AuthService.Login` dentro del handler y mapear los errores a códigos HTTP correspondientes (401 o 400). Cubre: R4.
- [x] T5 — Añadir prueba de integración `TestAuthLogin_Success` en `internal/ports/http/auth_handler_test.go` para una petición válida. Cubre: R1, R2.
- [x] T6 — Añadir prueba unitaria `TestAuthLogin_MissingFields` en `internal/ports/http/auth_handler_test.go` para peticiones con JSON incompleto. Cubre: R3.
- [x] T7 — Añadir prueba unitaria `TestAuthLogin_InvalidCredentials` en `internal/ports/http/auth_handler_test.go` simulando rechazo por el servicio. Cubre: R4.
- [x] T8 — Registrar el endpoint en la capa HTTP del servidor y documentar con Swagger la ruta `/api/v1/auth/login`. Cubre: R1.
