# Requerimientos: orgs_members_api

## R1
El sistema DEBE proveer endpoints RESTful (GET, POST, PUT, DELETE) bajo las rutas `/api/v1/organizations` y `/api/v1/users` para gestionar organizaciones y perfiles de usuario.

## R2
El sistema DEBE validar los tokens JWT (ej. provistos por Supabase) mediante un middleware en todas las rutas protegidas, extrayendo el identificador único del usuario (`user_id`).

## R3
CUANDO un usuario autenticado intenta acceder a recursos restringidos a una organización (tenant), el sistema DEBE verificar si existe un registro en `organization_members` que lo vincule con los permisos necesarios.

## R4
SI la validación de pertenencia al tenant es exitosa, el sistema DEBE inyectar el `organization_id` en el `context.Context` de la petición HTTP para que esté disponible en las capas subyacentes sin pasar en los payloads.

## R5
El sistema DEBE retornar un código HTTP `401 Unauthorized` ante la ausencia o invalidez del token JWT, y un `403 Forbidden` si la validación multi-tenant (R3) falla.

## R6
El sistema DEBE incluir anotaciones Swagger (`swaggo/swag`) en todos los endpoints de la API de organizaciones y miembros para autogenerar la documentación OpenAPI.
