# Requerimientos para API de Autenticación

## R1
CUANDO un cliente realiza una petición HTTP POST a `/api/v1/auth/login` con un cuerpo JSON válido que contiene `email` y `password`, el sistema DEBE validar las credenciales contra la base de datos o sistema de identidad subyacente.

## R2
SI las credenciales son válidas ENTONCES el sistema DEBE retornar un estado HTTP 200 OK y el token de acceso JWT (y opcionalmente los datos del usuario) en el cuerpo de la respuesta.

## R3
SI el JSON recibido en el cuerpo de la petición no contiene los campos obligatorios `email` o `password` ENTONCES el sistema DEBE responder con un estado HTTP 400 Bad Request y un mensaje de error explícito indicando los campos faltantes.

## R4
SI las credenciales no son válidas o el usuario no existe ENTONCES el sistema DEBE responder con un estado HTTP 401 Unauthorized y un mensaje de error genérico ("Credenciales inválidas") para evitar exposición de información.
