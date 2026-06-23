-- Script de Inicialización de Base de Datos para semillApp (MariaDB / MySQL)

-- 1. Configuración de Charset y Engine por defecto
SET default_storage_engine = InnoDB;
SET NAMES utf8mb4;

-- 2. Tabla: organizations
CREATE TABLE IF NOT EXISTS organizations (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(191) NOT NULL,
    logo_url TEXT NULL,
    is_active TINYINT(1) DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_org_slug (slug)
);

-- 3. Tabla: users
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY, -- Mapeado con el ID de autenticación externa o UUID manual
    user_name VARCHAR(191) NOT NULL,
    password VARCHAR(255) NOT NULL,
    organization_id VARCHAR(36) NULL,
    full_name VARCHAR(255) NOT NULL,
    avatar_url TEXT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_user_name (user_name),
    CONSTRAINT fk_user_organization FOREIGN KEY (organization_id) 
        REFERENCES organizations(id) ON DELETE CASCADE
);

-- 4. Tabla: organization_members
CREATE TABLE IF NOT EXISTS organization_members (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    organization_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    role ENUM('super_admin', 'admin', 'led', 'apoyo') NOT NULL,
    UNIQUE KEY uq_org_user (organization_id, user_id),
    CONSTRAINT fk_member_organization FOREIGN KEY (organization_id) 
        REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_member_user FOREIGN KEY (user_id) 
        REFERENCES users(id) ON DELETE CASCADE
);

-- 5. Tabla: programs
CREATE TABLE IF NOT EXISTS programs (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    organization_id VARCHAR(36) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NULL,
    order_index INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_program_organization FOREIGN KEY (organization_id) 
        REFERENCES organizations(id) ON DELETE CASCADE
);

-- 6. Tabla: studies
CREATE TABLE IF NOT EXISTS studies (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    program_id VARCHAR(36) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NULL,
    order_index INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_study_program FOREIGN KEY (program_id) 
        REFERENCES programs(id) ON DELETE CASCADE
);

-- 7. Tabla: pericopes
CREATE TABLE IF NOT EXISTS pericopes (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    study_id VARCHAR(36) NOT NULL,
    title VARCHAR(255) NOT NULL,
    context JSON NULL,
    order_index INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_pericope_study FOREIGN KEY (study_id) 
        REFERENCES studies(id) ON DELETE CASCADE
);


-- 8. Tabla: verses
CREATE TABLE IF NOT EXISTS verses (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    pericope_id VARCHAR(36) NOT NULL,
    reference VARCHAR(255) NOT NULL,
    text TEXT NOT NULL,
    order_index INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_verse_pericope FOREIGN KEY (pericope_id) 
        REFERENCES pericopes(id) ON DELETE CASCADE
);

-- 9. Tabla: groups
CREATE TABLE IF NOT EXISTS groups (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    organization_id VARCHAR(36) NOT NULL,
    name VARCHAR(255) NOT NULL,
    led_user_id VARCHAR(36) NOT NULL,
    apoyo_user_id VARCHAR(36) NULL,
    program_id VARCHAR(36) NULL,
    study_id VARCHAR(36) NULL,
    current_pericope_id VARCHAR(36) NULL,
    meeting_address VARCHAR(255) NULL,
    meeting_day_of_week INT NULL,
    meeting_time TIME NULL,
    is_active TINYINT(1) DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_group_organization FOREIGN KEY (organization_id) 
        REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_group_led_user FOREIGN KEY (led_user_id) 
        REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT fk_group_apoyo_user FOREIGN KEY (apoyo_user_id) 
        REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT fk_group_program FOREIGN KEY (program_id) 
        REFERENCES programs(id) ON DELETE SET NULL,
    CONSTRAINT fk_group_study FOREIGN KEY (study_id) 
        REFERENCES studies(id) ON DELETE SET NULL,
    CONSTRAINT fk_group_current_pericope FOREIGN KEY (current_pericope_id) 
        REFERENCES pericopes(id) ON DELETE SET NULL
);

-- 10. Tabla: sessions
CREATE TABLE IF NOT EXISTS sessions (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    group_id VARCHAR(36) NOT NULL,
    pericope_id VARCHAR(36) NOT NULL,
    scheduled_at DATETIME NOT NULL,
    started_at DATETIME NULL,
    closed_at DATETIME NULL,
    status VARCHAR(50) DEFAULT 'scheduled',
    meeting_address VARCHAR(255) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_session_group FOREIGN KEY (group_id) 
        REFERENCES groups(id) ON DELETE CASCADE,
    CONSTRAINT fk_session_pericope FOREIGN KEY (pericope_id) 
        REFERENCES pericopes(id) ON DELETE RESTRICT
);

-- 11. Tabla: attendances
CREATE TABLE IF NOT EXISTS attendances (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    session_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    status ENUM('present', 'absent', 'late') NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_session_user_attendance (session_id, user_id),
    CONSTRAINT fk_attendance_session FOREIGN KEY (session_id) 
        REFERENCES sessions(id) ON DELETE CASCADE,
    CONSTRAINT fk_attendance_user FOREIGN KEY (user_id) 
        REFERENCES users(id) ON DELETE CASCADE
);

-- 12. Tabla: evaluations
CREATE TABLE IF NOT EXISTS evaluations (
    id VARCHAR(36) PRIMARY KEY DEFAULT (UUID()),
    session_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    notes TEXT NULL,
    rating INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_session_user_evaluation (session_id, user_id),
    CONSTRAINT fk_evaluation_session FOREIGN KEY (session_id) 
        REFERENCES sessions(id) ON DELETE CASCADE,
    CONSTRAINT fk_evaluation_user FOREIGN KEY (user_id) 
        REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT chk_evaluation_rating CHECK (rating >= 1 AND rating <= 5)
);
