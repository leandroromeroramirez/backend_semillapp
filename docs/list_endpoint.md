# Listado de Endpoints Requeridos - semillApp

Basado en el modelo de datos para la aplicación multi-tenant de discipulado estratégico, a continuación se detallan los endpoints REST sugeridos para administrar todas las entidades. 

*Nota: Se asume que todas las rutas estarán bajo el prefijo `/api/v1` y que los endpoints validarán el token JWT de Supabase, extrayendo el `auth.uid()` para aplicar el filtro de `organization_id` correspondiente según el rol.*

---

## 1. Multi-Tenancy y Usuarios

### Organizaciones (`/organizations`)
- `GET /organizations` - Listar organizaciones (para Super Admin o para que el usuario vea a cuáles pertenece).
- `GET /organizations/{id}` - Obtener detalles de una organización.
- `POST /organizations` - Crear nueva organización (Super Admin).
- `PUT /organizations/{id}` - Actualizar datos de la organización (logo, nombre).
- `DELETE /organizations/{id}` - Desactivar organización (soft delete).

### Usuarios y Miembros (`/users` & `/organizations/{org_id}/members`)
- `GET /users/me` - Obtener el perfil del usuario actual (fusiona datos de Supabase Auth y la tabla `users`).
- `PUT /users/me` - Actualizar perfil propio (nombre completo, avatar).
- `GET /organizations/{org_id}/members` - Listar miembros de una organización.
- `POST /organizations/{org_id}/members` - Invitar/agregar usuario a la organización con un rol específico.
- `PUT /organizations/{org_id}/members/{user_id}` - Modificar el rol de un miembro.
- `DELETE /organizations/{org_id}/members/{user_id}` - Remover usuario de la organización.

---

## 2. Jerarquía de Contenido Bíblico

### Programas (`/programs`)
- `GET /programs` - Listar programas activos de la organización.
- `GET /programs/{id}` - Obtener detalles de un programa.
- `POST /programs` - Crear un programa (Solo Admin).
- `PUT /programs/{id}` - Actualizar programa.
- `DELETE /programs/{id}` - Eliminar/desactivar programa.

### Estudios (`/programs/{program_id}/studies`)
- `GET /programs/{program_id}/studies` - Listar estudios de un programa.
- `GET /studies/{id}` - Obtener detalles de un estudio.
- `POST /programs/{program_id}/studies` - Crear un estudio.
- `PUT /studies/{id}` - Actualizar estudio.
- `DELETE /studies/{id}` - Eliminar/desactivar estudio.

### Perícopas (`/studies/{study_id}/pericopes`)
- `GET /studies/{study_id}/pericopes` - Listar perícopas de un estudio (ordenadas por session_number/sort_order).
- `GET /pericopes/{id}` - Obtener detalle de una perícopa.
- `POST /studies/{study_id}/pericopes` - Crear perícopa.
- `PUT /pericopes/{id}` - Actualizar perícopa.
- `DELETE /pericopes/{id}` - Eliminar perícopa.

### Versículos y Anotaciones (`/pericopes/{pericope_id}/verses`)
- `GET /pericopes/{pericope_id}/verses` - Listar versículos de una perícopa (incluyendo sus anotaciones).
- `POST /pericopes/{pericope_id}/verses` - Agregar versículo.
- `PUT /verses/{id}` - Actualizar versículo.
- `DELETE /verses/{id}` - Eliminar versículo.
- `POST /verses/{verse_id}/annotations` - Agregar anotación a un versículo (hecho histórico, contexto, etc.).
- `PUT /annotations/{id}` - Actualizar anotación.
- `DELETE /annotations/{id}` - Eliminar anotación.

---

## 3. Grupos y Reuniones

### Grupos (`/groups`)
- `GET /groups` - Listar grupos de la organización (Admin ve todos, LED ve solo los suyos, Apoyo ve los asignados).
- `GET /groups/{id}` - Obtener detalle del grupo (incluyendo LED, apoyo, programa/estudio actual).
- `POST /groups` - Crear grupo (Admin).
- `PUT /groups/{id}` - Actualizar grupo.
- `DELETE /groups/{id}` - Desactivar grupo (soft delete).

### Participantes (`/groups/{group_id}/participants`)
- `GET /groups/{group_id}/participants` - Listar participantes del grupo.
- `POST /groups/{group_id}/participants` - Agregar participante (sin cuenta).
- `PUT /participants/{id}` - Actualizar datos del participante.
- `DELETE /participants/{id}` - Desactivar participante (soft delete).

---

## 4. Sesiones Activas

### Sesiones (`/groups/{group_id}/sessions`)
- `GET /groups/{group_id}/sessions` - Historial de sesiones del grupo.
- `GET /sessions/{id}` - Detalle de la sesión.
- `POST /groups/{group_id}/sessions` - Programar o iniciar una nueva sesión.
- `PUT /sessions/{id}/start` - Marcar sesión como iniciada (registra started_at).
- `PUT /sessions/{id}/close` - Finalizar sesión (registra closed_at).
- `DELETE /sessions/{id}` - Cancelar sesión.

### Asistencia y Notas (`/sessions/{session_id}/...`)
- `GET /sessions/{session_id}/attendance` - Obtener registro de asistencia de la sesión.
- `PUT /sessions/{session_id}/attendance` - Guardar/actualizar asistencias masivamente o de forma individual.
- `GET /sessions/{session_id}/notes` - Listar notas generales o de versículos de esa sesión.
- `POST /sessions/{session_id}/notes` - Agregar nota de sesión.
- `PUT /notes/{id}` - Actualizar nota (solo autor).
- `DELETE /notes/{id}` - Eliminar nota.

### Comentarios de Seguimiento (`/sessions/{session_id}/follow-ups`)
- `GET /sessions/{session_id}/follow-ups` - Listar comentarios de seguimiento pastoral de la sesión.
- `POST /sessions/{session_id}/follow-ups` - Agregar comentario sobre un participante.
- `PUT /follow-ups/{id}` - Actualizar comentario (se valida que is_locked sea false y pasen menos de 24h).
- `DELETE /follow-ups/{id}` - Eliminar comentario (si no está bloqueado).

---

## 5. Sincronización Offline

### Outbox (`/sync`)
- `POST /sync/push` - Recibe un array de operaciones del outbox (insert/update/delete) generadas offline en el cliente para aplicarlas en el backend en orden FIFO.
- `GET /sync/pull` - Obtiene entidades creadas/actualizadas/borradas después de un timestamp específico (para sincronización delta del cliente).

---

## 6. Suscripciones y Facturación (Super Admin)

- `GET /subscriptions` - Listar todas las suscripciones de las organizaciones.
- `GET /organizations/{org_id}/subscription` - Ver suscripción activa.
- `PUT /subscriptions/{id}` - Cambiar plan, estado de suscripción.
- `GET /invoices` - Listar facturas.
- `GET /subscriptions/{subscription_id}/invoices` - Historial de facturas de una suscripción.
- `POST /invoices` - Generar factura.
- `PUT /invoices/{id}/status` - Cambiar estado de la factura (ej. 'paid').
