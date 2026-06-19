# Trazabilidad de Pruebas: auth_login_api

- **R1** (Credenciales válidas / auth backend) → `TestAuthLogin_Success`
- **R2** (Retorna 200 y JWT) → `TestAuthLogin_Success`
- **R3** (Rechaza 400 por campos faltantes) → `TestAuthLogin_MissingFields`
- **R4** (Rechaza 401 credenciales inválidas) → `TestAuthLogin_InvalidCredentials`

Todas las tareas de `specs/auth_login_api/tasks.md` han sido completadas, y los tests unitarios e integración correspondientes están en `internal/api/handlers/auth_handler_test.go`.
