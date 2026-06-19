-- Migración Inicial para Supabase

-- 1. Habilitar extensión para UUIDs
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 2. Entidad: organizations
CREATE TABLE IF NOT EXISTS organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    logo_url TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS en organizations
ALTER TABLE organizations ENABLE ROW LEVEL SECURITY;

-- 3. Entidad: users (Extiende auth.users)
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY, -- En Supabase debe ser FK a auth.users.id en un entorno real
    user_name TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    full_name TEXT NOT NULL,
    avatar_url TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS en users
ALTER TABLE users ENABLE ROW LEVEL SECURITY;

-- 4. Entidad: organization_members
CREATE TYPE org_role AS ENUM ('super_admin', 'admin', 'led', 'apoyo');

CREATE TABLE IF NOT EXISTS organization_members (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role org_role NOT NULL,
    UNIQUE(organization_id, user_id)
);

-- Habilitar RLS
ALTER TABLE organization_members ENABLE ROW LEVEL SECURITY;

-- 5. Entidad: groups
CREATE TABLE IF NOT EXISTS groups (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    led_user_id UUID NOT NULL REFERENCES users(id),
    apoyo_user_id UUID REFERENCES users(id),
    program_id UUID,
    study_id UUID,
    current_pericope_id UUID,
    meeting_address TEXT,
    meeting_day_of_week INTEGER,
    meeting_time TIME,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS
ALTER TABLE groups ENABLE ROW LEVEL SECURITY;

-- 6. Entidad: group_sessions
CREATE TYPE session_status AS ENUM ('scheduled', 'active', 'closed', 'cancelled');

CREATE TABLE IF NOT EXISTS group_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    pericope_id UUID,
    scheduled_at TIMESTAMPTZ NOT NULL,
    started_at TIMESTAMPTZ,
    closed_at TIMESTAMPTZ,
    status session_status DEFAULT 'scheduled',
    meeting_address TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Habilitar RLS
ALTER TABLE group_sessions ENABLE ROW LEVEL SECURITY;

-- Ejemplos de Políticas RLS para Supabase

-- Los usuarios pueden leer organizaciones a las que pertenecen
CREATE POLICY "Usuarios leen sus orgs" ON organizations
    FOR SELECT USING (
        EXISTS (
            SELECT 1 FROM organization_members
            WHERE organization_members.organization_id = organizations.id
            AND organization_members.user_id = auth.uid()
        )
    );
