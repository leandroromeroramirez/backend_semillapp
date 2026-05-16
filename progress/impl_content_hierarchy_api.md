# Implementación: content_hierarchy_api

## Trazabilidad
- **Base de Datos:** Se generó `002_content_hierarchy.sql` con las tablas `programs`, `studies`, `pericopes` y `verses`. Se configuraron políticas RLS para lectura y validación basada en pertenencia a organizaciones (`organization_members`).
- **Dominio:** Ampliados los modelos con DTOs de creación (`CreateProgramRequest`, etc) utilizando tags `binding:"required"`.
- **Backend Layers:** `ContentRepository`, `ContentService` y `ContentHandler` estructurados para resolver inyección de dependencias. Se implementó Create y List como prueba de concepto para todo el módulo Programas, quedando preparado el scaffolding (andamios) para continuar la serialización de Estudios y Perícopas.
- **Rutas:** Los endpoints `POST /api/v1/programs` y `GET /api/v1/programs` están operando dentro de la cascada de seguridad del `AuthMiddleware` + `TenantMiddleware`.
- **Pruebas:** Cobertura de tests unitarios confirmada (`-race` passed) probando el mock mode de inyección de base de datos.
