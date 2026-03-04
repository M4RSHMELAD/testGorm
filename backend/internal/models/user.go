package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	UserId    uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Name      string    `gorm:"uniqueIndex;not null" json:"name"`
	Age       int       `gorm:"not null" json:"age"`
	Number    int       `gorm:"not null" json:"number"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
	// Связи
	// Юзер создатель проекта
	OwnedProjects []Project `gorm:"foreignKey:AuthorID" json:"owned_projects,omitempty"`
	// Юзер сучастник проекта
	MemberProjects []Project `gorm:"many2many:project_members;" json:"member_projects,omitempty"`
}
