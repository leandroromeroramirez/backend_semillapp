-- Script de Inicialización de Base de Datos para semillApp (Supabase / PostgreSQL)

-- 1. Habilitar extensión para generación de UUIDs
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 2. Crear tipos ENUM si no existen
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'org_role') THEN
        CREATE TYPE org_role AS ENUM ('super_admin', 'admin', 'led', 'apoyo');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'attendance_status') THEN
        CREATE TYPE attendance_status AS ENUM ('present', 'absent', 'late');
    END IF;
END $$;

-- 3. Tabla: organizations
CREATE TABLE IF NOT EXISTS organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    logo_url TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para organizations
ALTER TABLE organizations ENABLE ROW LEVEL SECURITY;

-- 4. Tabla: users
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY, -- Vinculado con auth.users.id en Supabase
    user_name TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    full_name TEXT NOT NULL,
    avatar_url TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para users
ALTER TABLE users ENABLE ROW LEVEL SECURITY;

-- 5. Tabla: organization_members
CREATE TABLE IF NOT EXISTS organization_members (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role org_role NOT NULL,
    UNIQUE(organization_id, user_id)
);

-- Habilitar RLS para organization_members
ALTER TABLE organization_members ENABLE ROW LEVEL SECURITY;

-- 6. Tabla: programs
CREATE TABLE IF NOT EXISTS programs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT,
    order_index INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para programs
ALTER TABLE programs ENABLE ROW LEVEL SECURITY;

-- 7. Tabla: studies
CREATE TABLE IF NOT EXISTS studies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT,
    order_index INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para studies
ALTER TABLE studies ENABLE ROW LEVEL SECURITY;

-- 8. Tabla: pericopes
CREATE TABLE IF NOT EXISTS pericopes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    study_id UUID NOT NULL REFERENCES studies(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    context TEXT,
    order_index INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para pericopes
ALTER TABLE pericopes ENABLE ROW LEVEL SECURITY;

-- 9. Tabla: verses
CREATE TABLE IF NOT EXISTS verses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    pericope_id UUID NOT NULL REFERENCES pericopes(id) ON DELETE CASCADE,
    reference TEXT NOT NULL,
    text TEXT NOT NULL,
    order_index INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para verses
ALTER TABLE verses ENABLE ROW LEVEL SECURITY;

-- 10. Tabla: groups
CREATE TABLE IF NOT EXISTS groups (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    led_user_id UUID NOT NULL REFERENCES users(id),
    apoyo_user_id UUID REFERENCES users(id),
    program_id UUID REFERENCES programs(id),
    study_id UUID REFERENCES studies(id),
    current_pericope_id UUID REFERENCES pericopes(id),
    meeting_address TEXT,
    meeting_day_of_week INTEGER,
    meeting_time TIME,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para groups
ALTER TABLE groups ENABLE ROW LEVEL SECURITY;

-- 11. Tabla: sessions
CREATE TABLE IF NOT EXISTS sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    pericope_id UUID NOT NULL REFERENCES pericopes(id),
    scheduled_at TIMESTAMPTZ NOT NULL,
    started_at TIMESTAMPTZ,
    closed_at TIMESTAMPTZ,
    status TEXT DEFAULT 'scheduled',
    meeting_address TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS para sessions
ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;

-- 12. Tabla: attendances
CREATE TABLE IF NOT EXISTS attendances (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status attendance_status NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(session_id, user_id)
);

-- Habilitar RLS para attendances
ALTER TABLE attendances ENABLE ROW LEVEL SECURITY;

-- 13. Tabla: evaluations
CREATE TABLE IF NOT EXISTS evaluations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notes TEXT,
    rating INTEGER CHECK (rating >= 1 AND rating <= 5),
    created_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(session_id, user_id)
);

-- Habilitar RLS para evaluations
ALTER TABLE evaluations ENABLE ROW LEVEL SECURITY;


-- ==========================================
-- POLÍTICAS DE SEGURIDAD (RLS POLICIES)
-- ==========================================

-- Eliminar políticas previas si ya existen para evitar duplicados
DROP POLICY IF EXISTS "Usuarios leen sus orgs" ON organizations;
DROP POLICY IF EXISTS "Usuarios de org leen programs" ON programs;
DROP POLICY IF EXISTS "Usuarios de org leen groups" ON groups;
DROP POLICY IF EXISTS "Usuarios de org leen attendances" ON attendances;
DROP POLICY IF EXISTS "Usuarios de org leen evaluations" ON evaluations;

-- 1. Organizaciones: Los usuarios pueden leer las organizaciones a las que pertenecen
CREATE POLICY "Usuarios leen sus orgs" ON organizations
    FOR SELECT USING (
        EXISTS (
            SELECT 1 FROM organization_members
            WHERE organization_members.organization_id = organizations.id
            AND organization_members.user_id = auth.uid()
        )
    );

-- 2. Programas: Los miembros de una organización pueden ver sus programas
CREATE POLICY "Usuarios de org leen programs" ON programs
    FOR SELECT USING (
        EXISTS (
            SELECT 1 FROM organization_members
            WHERE organization_members.organization_id = programs.organization_id
            AND organization_members.user_id = auth.uid()
        )
    );

-- 3. Grupos: Los miembros de una organización pueden ver los grupos de la misma
CREATE POLICY "Usuarios de org leen groups" ON groups
    FOR SELECT USING (
        EXISTS (
            SELECT 1 FROM organization_members
            WHERE organization_members.organization_id = groups.organization_id
            AND organization_members.user_id = auth.uid()
        )
    );

-- 4. Asistencias: Los miembros de la organización a la que pertenece la sesión pueden leer asistencias
CREATE POLICY "Usuarios de org leen attendances" ON attendances
    FOR SELECT USING (
        EXISTS (
            SELECT 1 FROM sessions s
            JOIN groups g ON s.group_id = g.id
            JOIN organization_members om ON g.organization_id = om.organization_id
            WHERE s.id = attendances.session_id
            AND om.user_id = auth.uid()
        )
    );

-- 5. Evaluaciones: Los miembros de la organización a la que pertenece la sesión pueden leer evaluaciones
CREATE POLICY "Usuarios de org leen evaluations" ON evaluations
    FOR SELECT USING (
        EXISTS (
            SELECT 1 FROM sessions s
            JOIN groups g ON s.group_id = g.id
            JOIN organization_members om ON g.organization_id = om.organization_id
            WHERE s.id = evaluations.session_id
            AND om.user_id = auth.uid()
        )
    );
