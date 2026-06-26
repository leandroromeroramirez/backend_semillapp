# Requirements - Get All Data Pericope

Este documento especifica los requerimientos para el endpoint de obtención del detalle completo de una perícopa con sus versículos, usando la sintaxis EARS.

## R1
CUANDO un cliente realiza una petición HTTP GET a `/api/v1/studies/{study_id}/pericopes/{pericope_id}` con credenciales y cabecera `X-Organization-ID` válidas, el sistema DEBE retornar un estado HTTP 200 OK y un JSON que contiene toda la información de la perícopa junto con sus versículos asociados.

## R2
SI el `pericope_id` o el `study_id` especificados en la ruta no existen en la base de datos, o no pertenecen a la organización activa del usuario, ENTONCES el sistema DEBE responder con un estado HTTP 404 Not Found y un mensaje de error detallado.

## R3
SI la petición HTTP GET no incluye el encabezado obligatorio `X-Organization-ID` o el contexto no contiene una organización válida, ENTONCES el sistema DEBE responder con un estado HTTP 401 Unauthorized.
