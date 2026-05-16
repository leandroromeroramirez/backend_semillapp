-- Migración de Grupos y Sesiones

-- 1. Tabla groups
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

ALTER TABLE groups ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Usuarios de org leen groups" ON groups
    FOR SELECT USING (
        EXISTS (
            SELECT 1 FROM organization_members
            WHERE organization_members.organization_id = groups.organization_id
            AND organization_members.user_id = auth.uid()
        )
    );

-- 2. Tabla sessions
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

ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;
