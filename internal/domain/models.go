package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// Organization representa una iglesia o entidad multi-tenant.
type Organization struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	LogoURL   *string   `json:"logo_url" db:"logo_url"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CreateOrganizationRequest DTO para crear una organización
type CreateOrganizationRequest struct {
	Name string `json:"name" binding:"required"`
}

// User representa al usuario autenticado (extiende perfil de auth.users).
type User struct {
	ID             string    `json:"id" db:"id"`
	OrganizationID *string   `json:"organization_id" db:"organization_id"`
	UserName       string    `json:"user_name" db:"user_name"`
	Password       string    `json:"-" db:"password"`
	FullName       string    `json:"full_name" db:"full_name"`
	AvatarURL      *string   `json:"avatar_url" db:"avatar_url"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// CreateUserRequest DTO para crear un usuario.
type CreateUserRequest struct {
	OrganizationID *string `json:"organization_id"`
	UserName       string  `json:"user_name" binding:"required"`
	Password       string  `json:"password" binding:"required"`
	FullName       string  `json:"full_name" binding:"required"`
	AvatarURL      *string `json:"avatar_url"`
}

// CreateUserResponse DTO para la respuesta de creación de un usuario.
type CreateUserResponse struct {
	ID             string  `json:"id"`
	OrganizationID *string `json:"organization_id"`
	UserName       string  `json:"user_name"`
	FullName       string  `json:"full_name"`
}

// UserSummary representa una versión simplificada de un usuario para listados.
type UserSummary struct {
	ID       string `json:"id" db:"id"`
	FullName string `json:"full_name" db:"full_name"`
}

// Group representa el grupo de discipulado.
type Group struct {
	ID                string    `json:"id" db:"id"`
	OrganizationID    string    `json:"organization_id" db:"organization_id"`
	Name              string    `json:"name" db:"name"`
	LEDUserID         string    `json:"led_user_id" db:"led_user_id"`
	ApoyoUserID       *string   `json:"apoyo_user_id" db:"apoyo_user_id"`
	ProgramID         *string   `json:"program_id" db:"program_id"`
	StudyID           *string   `json:"study_id" db:"study_id"`
	CurrentPericopeID *string   `json:"current_pericope_id" db:"current_pericope_id"`
	MeetingAddress    *string   `json:"meeting_address" db:"meeting_address"`
	MeetingDayOfWeek  *int      `json:"meeting_day_of_week" db:"meeting_day_of_week"`
	MeetingTime       *string   `json:"meeting_time" db:"meeting_time"` // time representation
	IsActive          bool      `json:"is_active" db:"is_active"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// Session representa una sesión de aprendizaje activa o programada.
type Session struct {
	ID             string     `json:"id" db:"id"`
	GroupID        string     `json:"group_id" db:"group_id"`
	PericopeID     string     `json:"pericope_id" db:"pericope_id"`
	ScheduledAt    time.Time  `json:"scheduled_at" db:"scheduled_at"`
	StartedAt      *time.Time `json:"started_at" db:"started_at"`
	ClosedAt       *time.Time `json:"closed_at" db:"closed_at"`
	Status         string     `json:"status" db:"status"`
	MeetingAddress *string    `json:"meeting_address" db:"meeting_address"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// Program representa el contenedor principal de un plan de enseñanza.
type Program struct {
	ID             string    `json:"id" db:"id"`
	OrganizationID string    `json:"organization_id" db:"organization_id"`
	Title          string    `json:"title" db:"title"`
	Description    *string   `json:"description" db:"description"`
	OrderIndex     int       `json:"order_index" db:"order_index"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// CreateProgramRequest DTO para crear un programa
type CreateProgramRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
	OrderIndex  int     `json:"order_index"`
}

// Study representa un módulo de aprendizaje dentro de un Programa.
type Study struct {
	ID          string    `json:"id" db:"id"`
	ProgramID   string    `json:"program_id" db:"program_id"`
	Title       string    `json:"title" db:"title"`
	Description *string   `json:"description" db:"description"`
	OrderIndex  int       `json:"order_index" db:"order_index"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type CreateStudyRequest struct {
	ProgramID   string  `json:"program_id" binding:"required"`
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
	OrderIndex  int     `json:"order_index"`
}

// ContextItem representa un elemento estructurado del contexto histórico/religioso
type ContextItem struct {
	Title   string `json:"title"`
	Details string `json:"details"`
}

// PericopeContext es un slice de ContextItem que soporta Scanner/Valuer de base de datos
type PericopeContext []ContextItem

// Value serializa el contexto a JSON para la base de datos
func (pc PericopeContext) Value() (driver.Value, error) {
	if len(pc) == 0 {
		return nil, nil
	}
	return json.Marshal(pc)
}

// Scan deserializa el contexto desde JSON de la base de datos
func (pc *PericopeContext) Scan(value interface{}) error {
	if value == nil {
		*pc = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		str, ok := value.(string)
		if !ok {
			return errors.New("invalid type for PericopeContext")
		}
		bytes = []byte(str)
	}
	return json.Unmarshal(bytes, pc)
}

// Pericope representa una lección específica con versículos base.
type Pericope struct {
	ID         string          `json:"id" db:"id"`
	StudyID    string          `json:"study_id" db:"study_id"`
	Title      string          `json:"title" db:"title"`
	Context    PericopeContext `json:"context" db:"context"`
	OrderIndex int             `json:"order_index" db:"order_index"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

// PericopeDetail representa el detalle completo de una perícopa con todos sus versículos.
type PericopeDetail struct {
	ID         string          `json:"id"`
	StudyID    string          `json:"study_id"`
	Title      string          `json:"title"`
	Context    PericopeContext `json:"context"`
	OrderIndex int             `json:"order_index"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
	Verses     []Verse         `json:"verses"`
}


type CreatePericopeRequest struct {
	StudyID    string          `json:"study_id" binding:"required"`
	Title      string          `json:"title" binding:"required"`
	Context    PericopeContext `json:"context"`
	OrderIndex int             `json:"order_index"`
}

// Verse representa la referencia bíblica de una perícopa.
type Verse struct {
	ID         string    `json:"id" db:"id"`
	PericopeID string    `json:"pericope_id" db:"pericope_id"`
	Reference  string    `json:"reference" db:"reference"`
	Text       string    `json:"text" db:"text"`
	OrderIndex int       `json:"order_index" db:"order_index"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type CreateVerseRequest struct {
	PericopeID string `json:"pericope_id" binding:"required"`
	Reference  string `json:"reference" binding:"required"`
	Text       string `json:"text" binding:"required"`
	OrderIndex int    `json:"order_index"`
}

// CreateGroupRequest DTO para crear un Grupo
type CreateGroupRequest struct {
	Name             string  `json:"name" binding:"required"`
	LEDUserID        string  `json:"led_user_id" binding:"required"`
	ApoyoUserID      *string `json:"apoyo_user_id"`
	ProgramID        *string `json:"program_id"`
	StudyID          *string `json:"study_id"`
	MeetingAddress   *string `json:"meeting_address"`
	MeetingDayOfWeek *int    `json:"meeting_day_of_week"`
	MeetingTime      *string `json:"meeting_time"`
}

// CreateSessionRequest DTO para registrar una sesión
type CreateSessionRequest struct {
	GroupID        string  `json:"group_id" binding:"required"`
	PericopeID     string  `json:"pericope_id" binding:"required"`
	ScheduledAt    string  `json:"scheduled_at" binding:"required"` // ISO860String time.Time
	MeetingAddress *string `json:"meeting_address"`
}

// Attendance representa la asistencia de un usuario a una sesión.
type Attendance struct {
	ID        string    `json:"id" db:"id"`
	SessionID string    `json:"session_id" db:"session_id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Status    string    `json:"status" db:"status"` // present, absent, late
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateAttendanceRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Status string `json:"status" binding:"required"`
}

// Evaluation representa el feedback de un usuario sobre una sesión.
type Evaluation struct {
	ID        string    `json:"id" db:"id"`
	SessionID string    `json:"session_id" db:"session_id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Notes     *string   `json:"notes" db:"notes"`
	Rating    *int      `json:"rating" db:"rating"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateEvaluationRequest struct {
	UserID string  `json:"user_id" binding:"required"`
	Notes  *string `json:"notes"`
	Rating *int    `json:"rating"`
}
