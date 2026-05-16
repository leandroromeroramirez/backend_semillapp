# Requerimientos: groups_sessions_api

## R1
El sistema DEBE exponer endpoints en `/api/v1/groups` para administrar Grupos de discipulado o enseñanza. Un grupo debe estar atado obligatoriamente a un `organization_id` (vía middleware) y asignar roles de liderazgo (`led_user_id` y opcionalmente `apoyo_user_id`).

## R2
El sistema DEBE validar al crear un Grupo que los usuarios asignados como `led_user_id` y `apoyo_user_id` existen y son miembros activos de la organización (`organization_members`).

## R3
El sistema DEBE exponer endpoints en `/api/v1/sessions` para registrar sesiones semanales o encuentros vinculados a un Grupo particular (`group_id`). 

## R4
CUANDO se registre una Sesión, el sistema DEBE permitir referenciar la `pericope_id` que se está estudiando, así como marcar el estado de la sesión (ej. `scheduled`, `started`, `closed`).

## R5
El sistema DEBE rechazar peticiones mal formadas devolviendo `400 Bad Request` y documentar todos los endpoints usando anotaciones de Swagger.
