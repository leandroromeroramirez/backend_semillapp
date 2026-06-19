-- Migración de Asistencias y Evaluaciones

-- Tipo ENUM para estado de asistencia
CREATE TYPE attendance_status AS ENUM ('present', 'absent', 'late');

-- 1. Tabla attendances
CREATE TABLE IF NOT EXISTS attendances (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status attendance_status NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(session_id, user_id)
);

ALTER TABLE attendances ENABLE ROW LEVEL SECURITY;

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

-- 2. Tabla evaluations
CREATE TABLE IF NOT EXISTS evaluations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notes TEXT,
    rating INTEGER CHECK (rating >= 1 AND rating <= 5),
    created_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(session_id, user_id)
);

ALTER TABLE evaluations ENABLE ROW LEVEL SECURITY;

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
