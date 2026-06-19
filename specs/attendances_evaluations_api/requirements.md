# Requerimientos: attendances_evaluations_api

## R1
El sistema DEBE exponer un endpoint en `/api/v1/sessions/{id}/attendances` para registrar o actualizar el estado de asistencia (`present`, `absent`, `late`) de los participantes a una sesión específica.

## R2
El sistema DEBE exponer un endpoint en `/api/v1/sessions/{id}/evaluations` para registrar evaluaciones, feedback o puntajes derivados de la sesión cursada.

## R3
CUANDO se registre asistencia o evaluación, el sistema DEBE validar de forma implícita que la `session_id` existe, pertenece a un `group_id` válido, y que dicho grupo forma parte del `organization_id` inyectado en el contexto (Aislamiento de Tenant).

## R4
SI el usuario envía estados de asistencia inválidos (por ejemplo, "maybe") o omite el identificador de usuario objetivo, el sistema DEBE retornar `400 Bad Request`.

## R5
Todas las rutas de asistencia y evaluaciones DEBEN contar con su respectiva anotación de Swagger y estar amparadas bajo el marco de pruebas (`httptest`) verificando la seguridad y funcionalidad.
