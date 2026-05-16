# Prompt: Modelo Entidad-Relación — semillApp

> Usa este documento como prompt para generar el modelo ER completo del sistema,
> ya sea con una herramienta de diagramas (dbdiagram.io, Mermaid, ERDPlus) o con
> un LLM. El modelo resultante debe reflejarse en las migraciones de PostgreSQL
> vía Supabase.

---

## Contexto del sistema

semillApp es una plataforma **multi-tenant** para discipulado estratégico en grupos
bíblicos. Múltiples organizaciones (iglesias) conviven en la misma base de datos,
completamente aisladas entre sí. Cada organización gestiona su propio contenido,
usuarios y grupos.

**Stack:** PostgreSQL (Supabase), autenticación vía Supabase Auth.
**Convención de IDs:** UUID v4 para todas las entidades.
**Convención de timestamps:** `created_at` y `updated_at` en todas las tablas
(tipo `timestamptz`, valor por defecto `now()`).

---

## Prompt para generar el modelo ER

```
Diseña el modelo entidad-relación completo para una aplicación de discipulado
estratégico multi-tenant llamada semillApp. La base de datos es PostgreSQL.
Sigue estas especificaciones exactas:

────────────────────────────────────────────────────
PARTE 1 — MULTI-TENANCY Y USUARIOS
────────────────────────────────────────────────────

Entidad: organizations
  - id: uuid PK
  - name: text NOT NULL           -- nombre de la iglesia u organización
  - slug: text UNIQUE NOT NULL    -- identificador URL-friendly
  - logo_url: text NULLABLE
  - is_active: boolean DEFAULT true
  - created_at, updated_at: timestamptz

Entidad: users
  -- Corresponde a auth.users de Supabase. Esta tabla extiende el perfil.
  - id: uuid PK (FK → auth.users.id)
  - full_name: text NOT NULL
  - avatar_url: text NULLABLE
  - created_at, updated_at: timestamptz

Entidad: organization_members
  -- Tabla de unión que asocia un usuario a una organización con un rol.
  -- Un mismo usuario puede pertenecer a varias organizaciones con distintos roles.
  - id: uuid PK
  - organization_id: uuid FK → organizations.id ON DELETE CASCADE
  - user_id: uuid FK → users.id ON DELETE CASCADE
  - role: enum('super_admin', 'admin', 'led', 'apoyo') NOT NULL
  - is_active: boolean DEFAULT true
  - created_at, updated_at: timestamptz
  - UNIQUE(organization_id, user_id)

Roles y sus permisos:
  - super_admin: acceso global a todas las organizaciones, suscripciones y
    configuración del sistema. No pertenece a ninguna organización específica.
  - admin: controla todo el contenido y usuarios de su organización.
  - led (Líder): conduce la reunión, registra asistencia y notas.
    Tiene acceso de lectura al contenido asignado a su grupo.
  - apoyo (Acompañante): mismos permisos de lectura/escritura que el LED
    durante una sesión activa, pero siempre sujeto al LED de su grupo.
    No puede crear ni administrar grupos.

────────────────────────────────────────────────────
PARTE 2 — JERARQUÍA DE CONTENIDO BÍBLICO
────────────────────────────────────────────────────

La jerarquía de contenido es: Programa → Estudio → Perícopa → Versículo.
El contenido pertenece a una organización y es creado por sus administradores.

Entidad: programs (Programas)
  -- Agrupador de alto nivel. Ej: "Downline", "Discipulado Doméstico".
  - id: uuid PK
  - organization_id: uuid FK → organizations.id ON DELETE CASCADE
  - name: text NOT NULL
  - description: text NULLABLE
  - cover_image_url: text NULLABLE
  - is_active: boolean DEFAULT true
  - sort_order: integer DEFAULT 0
  - created_at, updated_at: timestamptz

Entidad: studies (Estudios)
  -- Agrupador de perícopas. Ej: "Estudio del Libro de Marcos".
  - id: uuid PK
  - program_id: uuid FK → programs.id ON DELETE CASCADE
  - name: text NOT NULL
  - description: text NULLABLE
  - cover_image_url: text NULLABLE
  - total_sessions: integer GENERATED (calculado del conteo de perícopas)
  - sort_order: integer DEFAULT 0
  - created_at, updated_at: timestamptz

Entidad: pericopes (Perícopas)
  -- Unidad de una sesión de estudio. Contiene entre 8 y 15 versículos.
  -- Define el contenido de una reunión completa.
  - id: uuid PK
  - study_id: uuid FK → studies.id ON DELETE CASCADE
  - title: text NOT NULL           -- Ej: "El bautismo de Jesús"
  - bible_reference: text NOT NULL -- Ej: "Marcos 1:9-11"
  - central_idea: text NULLABLE    -- idea central de la perícopa
  - session_number: integer NOT NULL -- posición dentro del estudio
  - suggested_duration_minutes: integer DEFAULT 60
  - sort_order: integer DEFAULT 0
  - created_at, updated_at: timestamptz

Entidad: verses (Versículos)
  -- Análisis puntual de un versículo dentro de una perícopa.
  - id: uuid PK
  - pericope_id: uuid FK → pericopes.id ON DELETE CASCADE
  - reference: text NOT NULL       -- Ej: "Marcos 1:9"
  - text: text NOT NULL            -- texto completo del versículo
  - sort_order: integer NOT NULL   -- orden dentro de la perícopa
  - created_at, updated_at: timestamptz

Entidad: verse_annotations (Anotaciones de Versículo)
  -- Datos complementarios de un versículo: hechos históricos, contexto,
  -- datos relevantes, preguntas de reflexión. Un versículo puede tener
  -- múltiples anotaciones de distintos tipos.
  - id: uuid PK
  - verse_id: uuid FK → verses.id ON DELETE CASCADE
  - type: enum('historical_fact', 'context', 'key_point', 'reflection_question',
               'relevant_data') NOT NULL
  - content: text NOT NULL
  - sort_order: integer DEFAULT 0
  - created_at, updated_at: timestamptz

────────────────────────────────────────────────────
PARTE 3 — GRUPOS Y REUNIONES
────────────────────────────────────────────────────

Un Grupo es donde se desarrolla el discipulado. Tiene un LED asignado,
opcionalmente un Apoyo, y una lista de participantes (personas sin cuenta).

Entidad: groups (Grupos)
  - id: uuid PK
  - organization_id: uuid FK → organizations.id ON DELETE CASCADE
  - name: text NOT NULL
  - led_user_id: uuid FK → users.id     -- usuario con rol LED
  - apoyo_user_id: uuid FK → users.id NULLABLE -- usuario con rol apoyo
  - program_id: uuid FK → programs.id NULLABLE -- programa activo
  - study_id: uuid FK → studies.id NULLABLE    -- estudio activo
  - current_pericope_id: uuid FK → pericopes.id NULLABLE -- sesión actual
  - meeting_address: text NULLABLE
  - meeting_day_of_week: integer NULLABLE  -- 0=Lunes ... 6=Domingo
  - meeting_time: time NULLABLE
  - is_active: boolean DEFAULT true
  - created_at, updated_at: timestamptz

Entidad: group_participants (Participantes del Grupo)
  -- Personas que asisten al grupo. NO tienen cuenta en el sistema.
  -- Son nombres libres gestionados por el LED.
  - id: uuid PK
  - group_id: uuid FK → groups.id ON DELETE CASCADE
  - name: text NOT NULL
  - is_active: boolean DEFAULT true
  - created_at, updated_at: timestamptz

────────────────────────────────────────────────────
PARTE 4 — SESIONES ACTIVAS
────────────────────────────────────────────────────

Una sesión activa es una instancia de reunión de un grupo sobre una perícopa.

Entidad: group_sessions (Sesiones del Grupo)
  - id: uuid PK
  - group_id: uuid FK → groups.id ON DELETE CASCADE
  - pericope_id: uuid FK → pericopes.id
  - scheduled_at: timestamptz NOT NULL -- fecha y hora programada
  - started_at: timestamptz NULLABLE   -- cuando el LED presionó "Start"
  - closed_at: timestamptz NULLABLE    -- cuando el LED finalizó la sesión
  - status: enum('scheduled', 'active', 'closed', 'cancelled') DEFAULT 'scheduled'
  - meeting_address: text NULLABLE     -- puede diferir del default del grupo
  - created_at, updated_at: timestamptz

Entidad: attendance_records (Registros de Asistencia)
  -- Asistencia de cada participante en cada sesión.
  - id: uuid PK
  - session_id: uuid FK → group_sessions.id ON DELETE CASCADE
  - participant_id: uuid FK → group_participants.id ON DELETE CASCADE
  - status: enum('present', 'absent', 'excused') NOT NULL
  - excuse_note: text NULLABLE        -- nota si status = 'excused' (máx 200 chars)
  - recorded_by: uuid FK → users.id   -- LED o Apoyo que registró
  - created_at, updated_at: timestamptz
  - UNIQUE(session_id, participant_id)

Entidad: session_notes (Notas de Sesión)
  -- Notas que el LED o el Apoyo registran durante o después de la sesión.
  -- Pueden estar asociadas a un versículo específico o ser generales.
  - id: uuid PK
  - session_id: uuid FK → group_sessions.id ON DELETE CASCADE
  - author_id: uuid FK → users.id     -- LED o Apoyo que escribió la nota
  - verse_id: uuid FK → verses.id NULLABLE -- null si es nota general
  - content: text NOT NULL
  - type: enum('text', 'voice') DEFAULT 'text'
  - voice_url: text NULLABLE          -- URL del audio si type='voice'
  - created_at, updated_at: timestamptz

Entidad: follow_up_comments (Comentarios de Seguimiento Pastoral)
  -- Comentarios post-sesión sobre un participante específico.
  -- Solo editables hasta 24h después del cierre de la sesión.
  - id: uuid PK
  - session_id: uuid FK → group_sessions.id ON DELETE CASCADE
  - participant_id: uuid FK → group_participants.id ON DELETE CASCADE
  - author_id: uuid FK → users.id     -- LED o Apoyo que escribió
  - content: text NOT NULL
  - is_locked: boolean DEFAULT false  -- true tras 24h del cierre
  - created_at, updated_at: timestamptz

────────────────────────────────────────────────────
PARTE 5 — SINCRONIZACIÓN OFFLINE (OUTBOX)
────────────────────────────────────────────────────

Para soportar el modo offline-first, todas las escrituras locales pendientes
de sincronización se almacenan en una tabla de outbox.

Entidad: sync_outbox (Cola de Sincronización)
  - id: uuid PK
  - user_id: uuid FK → users.id
  - entity_type: text NOT NULL       -- Ej: 'attendance_record', 'session_note'
  - entity_id: uuid NOT NULL         -- ID local del registro pendiente
  - operation: enum('insert', 'update', 'delete') NOT NULL
  - payload: jsonb NOT NULL          -- snapshot del objeto al momento de la operación
  - status: enum('pending', 'synced', 'sync_error') DEFAULT 'pending'
  - error_message: text NULLABLE
  - created_at: timestamptz          -- orden de procesamiento (FIFO)
  - synced_at: timestamptz NULLABLE

────────────────────────────────────────────────────
PARTE 6 — SUSCRIPCIONES Y FACTURACIÓN (SUPER ADMIN)
────────────────────────────────────────────────────

Entidad: subscriptions (Suscripciones)
  - id: uuid PK
  - organization_id: uuid FK → organizations.id ON DELETE CASCADE
  - plan: enum('trial', 'basic', 'pro', 'enterprise') NOT NULL
  - status: enum('active', 'past_due', 'cancelled', 'paused') NOT NULL
  - started_at: timestamptz NOT NULL
  - expires_at: timestamptz NULLABLE
  - max_leaders: integer NULLABLE     -- null = ilimitado
  - max_groups: integer NULLABLE
  - created_at, updated_at: timestamptz

Entidad: invoices (Facturas)
  - id: uuid PK
  - subscription_id: uuid FK → subscriptions.id
  - amount_cents: integer NOT NULL    -- en centavos para evitar float
  - currency: char(3) DEFAULT 'USD'
  - status: enum('draft', 'sent', 'paid', 'overdue', 'void') DEFAULT 'draft'
  - issued_at: timestamptz
  - due_at: timestamptz
  - paid_at: timestamptz NULLABLE
  - pdf_url: text NULLABLE
  - created_at, updated_at: timestamptz

────────────────────────────────────────────────────
RELACIONES PRINCIPALES (resumen)
────────────────────────────────────────────────────

organizations  1──N  organization_members  N──1  users
organizations  1──N  programs  1──N  studies  1──N  pericopes  1──N  verses
verses         1──N  verse_annotations
organizations  1──N  groups
groups         1──1  users (led_user_id)
groups         1──1? users (apoyo_user_id)
groups         1──N  group_participants
groups         1──N  group_sessions  N──1  pericopes
group_sessions 1──N  attendance_records  N──1  group_participants
group_sessions 1──N  session_notes
group_sessions 1──N  follow_up_comments  N──1  group_participants
users          1──N  sync_outbox
organizations  1──1  subscriptions  1──N  invoices

────────────────────────────────────────────────────
RESTRICCIONES Y REGLAS DE NEGOCIO IMPORTANTES
────────────────────────────────────────────────────

1. AISLAMIENTO MULTI-TENANT: Toda consulta que acceda a datos de contenido
   o grupos debe incluir un filtro por organization_id. Implementar Row-Level
   Security (RLS) en Supabase para garantizarlo a nivel de base de datos.

2. ROL APOYO: Un usuario con rol 'apoyo' solo puede pertenecer a un grupo
   como acompañante. No puede crear grupos ni ser LED.

3. ROL SUPER_ADMIN: No se asocia a ninguna organización específica en
   organization_members. Tiene acceso global mediante políticas RLS separadas.

4. FOLLOW-UP LOCK: El campo is_locked en follow_up_comments debe establecerse
   a true automáticamente 24 horas después del cierre de la sesión
   (group_sessions.closed_at + 24h). Implementar via Supabase Edge Function
   o cron job en el backend.

5. ORDEN DE SESIONES: El campo session_number en pericopes define el orden
   canónico del contenido. El progreso de un grupo se calcula comparando
   current_pericope_id con el total de perícopas del estudio activo.

6. EXCUSE_NOTE: El campo excuse_note en attendance_records tiene un máximo
   de 200 caracteres. Validar en la API antes de persistir.

7. OUTBOX ORDERING: La tabla sync_outbox se procesa en orden FIFO por
   created_at. Si una operación tiene status 'sync_error', no bloquea las
   siguientes — se marca y continúa con la cola.

Genera el diagrama ER con notación crow's foot (pata de cuervo) mostrando
cardinalidad (1:1, 1:N, N:M) y marca los campos PK, FK, NOT NULL y UNIQUE.
Para la implementación, genera también el SQL de CREATE TABLE con las
restricciones y los comentarios de RLS correspondientes para Supabase.
```

---

## Notas de implementación

- **RLS en Supabase:** Cada tabla con `organization_id` debe tener una política
  que restrinja el acceso usando `auth.uid()` y el rol del usuario en
  `organization_members`.
- **Índices mínimos sugeridos:** `organization_id` en todas las tablas, 
  `(session_id, participant_id)` en attendance_records, `(user_id, status)`
  en sync_outbox.
- **Generación de `total_sessions`:** Usar una vista o columna computada en
  PostgreSQL para calcular el conteo de perícopas por estudio.
- **Soft delete:** Las entidades con `is_active` usan soft delete — nunca
  eliminar físicamente un grupo o participante con historial de sesiones.
