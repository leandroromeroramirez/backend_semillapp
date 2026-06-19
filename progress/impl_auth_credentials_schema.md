# Trazabilidad de Pruebas: auth_credentials_schema

- **R1, R2, R4** (Modelos y campos agregados) → La inyección del campo en `internal/domain/models.go` compila y pasa todas las pruebas unitarias e integración en los handlers (`go test -v -race`). No existen errores de compatibilidad ya que los mocks anteriores siguen funcionando de forma neutra y DDL (`001_initial_schema.sql`) se ha ampliado.
- **R3** (Script DDL) → Actualizado localmente y probado sin conflictos.

Todas las tareas completadas.
