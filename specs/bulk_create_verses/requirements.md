# Requirements - Bulk Create Verses

Este documento especifica los requerimientos para el endpoint de creación masiva de versículos en formato EARS.

## R1
CUANDO un cliente realiza una petición HTTP POST a `/api/v1/verses` con un cuerpo JSON válido que contiene un array de objetos de tipo `CreateVerseRequest`, el sistema DEBE retornar un estado HTTP 200 OK sin contenido en el cuerpo si la carga fue satisfactoria.

## R2
SI el cuerpo JSON recibido no es un array válido o contiene elementos con campos requeridos vacíos (`pericope_id`, `reference`, `text`), ENTONCES el sistema DEBE responder con un estado HTTP 400 Bad Request y un mensaje de error detallado en formato JSON.

## R3
SI la petición HTTP POST no incluye el encabezado obligatorio `X-Organization-ID` o el contexto no contiene una organización válida, ENTONCES el sistema DEBE responder con un estado HTTP 401 Unauthorized.

## R4
El sistema DEBE insertar los versículos en la base de datos de forma atómica utilizando una transacción, asegurando que si ocurre un error en la inserción de cualquiera de los versículos, toda la transacción sea revertida.
