package models

import (
	"time"
)

type Category struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:100;not null" validate:"required,min=2,max=100"`
	Slug        string    `json:"slug" gorm:"size:120;not null;uniqueIndex" validate:"required"`
	Description string    `json:"description,omitempty" gorm:"type:text"`
	ParentID    *uint     `json:"parent_id,omitempty"`
	Parent      *Category `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CategoryRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Description string `json:"description,omitempty"`
	ParentID    *uint  `json:"parent_id,omitempty"`
	IsActive    bool   `json:"is_active"`
}

type CategoryResponse struct {
	ID          uint              `json:"id"`
	Name        string            `json:"name"`
	Slug        string            `json:"slug"`
	Description string            `json:"description,omitempty"`
	ParentID    *uint             `json:"parent_id,omitempty"`
	Parent      *CategoryResponse `json:"parent,omitempty"`
	IsActive    bool              `json:"is_active"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}
