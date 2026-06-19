# Requerimientos: Crear Organización

## R1
CUANDO un cliente realiza una petición HTTP POST a `/api/v1/organizations` con un cuerpo JSON válido que contiene el campo `name`, el sistema DEBE crear una nueva organización en la base de datos.

## R2
CUANDO la organización se crea exitosamente, el sistema DEBE registrar automáticamente al usuario autenticado como miembro de dicha organización con el rol de `super_admin` en la tabla `organization_members`.

## R3
SI el JSON recibido no contiene el campo obligatorio `name` ENTONCES el sistema DEBE responder con un estado HTTP 400 Bad Request y un mensaje de error explícito.

## R4
SI el usuario no está autenticado o su token es inválido ENTONCES el sistema DEBE rechazar la petición con un estado HTTP 401 Unauthorized.
