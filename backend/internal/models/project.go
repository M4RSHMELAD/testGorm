package models

import (
	"time"

	"github.com/google/uuid"
)

type Project struct {
	ProjectId   uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Description string    `gorm:"type:text;not null" json:"description"`
	CreatedAt   time.Time `gorm:"precision:6" json:"created_at"`
	UpdatedAt   time.Time `gorm:"precision:6" json:"updated_at"`
	AuthorId    uuid.UUID `gorm:"type:uuid;not null" json:"author_id"`
	Author      User      `gorm:"foreignkey:AuthorId" json:"author"`
	Members     []User    `gorm:"many2many:project_members;" json:"members,omitempty"`
}
