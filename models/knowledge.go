package models

import (
	"time"
)

// Category โครงสร้างสำหรับหมวดหมู่ของ knowledge base
type Category struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CategoryRequest สำหรับรับข้อมูล category จาก client
type CategoryRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=100"`
	Description string `json:"description"`
}

// KnowledgeBase โครงสร้างหลักสำหรับเก็บข้อมูลปัญหาและวิธีแก้ไข
type KnowledgeBase struct {
	ID           int       `json:"id" db:"id"`
	Title        string    `json:"title" db:"title"`
	Problem      string    `json:"problem" db:"problem"`
	Solution     string    `json:"solution" db:"solution"`
	CategoryID   int       `json:"category_id" db:"category_id"`
	CategoryName string    `json:"category_name,omitempty" db:"category_name"` // Join field
	Tags         *string   `json:"tags" db:"tags"`
	Priority     string    `json:"priority" db:"priority"`
	ViewCount    int       `json:"view_count" db:"view_count"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedBy    int       `json:"created_by" db:"created_by"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`

	// Relations - จะ populate ตอน query (เพิ่มเข้าไป)
	ProblemImages  []KnowledgeImage `json:"problem_images" db:"-"`
	SolutionImages []KnowledgeImage `json:"solution_images" db:"-"`
}

// KnowledgeCreateRequest สำหรับ multipart form-data (มีไฟล์)
type KnowledgeCreateRequest struct {
	Title      string  `json:"title" validate:"required,min=5,max=200"`
	Problem    string  `json:"problem" validate:"required"`
	Solution   string  `json:"solution" validate:"required"`
	CategoryID int     `json:"category_id" validate:"required"`
	Tags       *string `json:"tags"`
	Priority   string  `json:"priority"`
}

// KnowledgeRequest สำหรับ JSON (ไม่มีไฟล์) - ใช้สำหรับ Update
type KnowledgeRequest struct {
	Title      string  `json:"title" validate:"required,min=5,max=200"`
	Problem    string  `json:"problem" validate:"required"`
	Solution   string  `json:"solution" validate:"required"`
	CategoryID int     `json:"category_id" validate:"required"`
	Tags       *string `json:"tags"`
	Priority   string  `json:"priority"`
}

// KnowledgeImage โครงสร้างสำหรับรูปภาพ (เพิ่มใหม่)
type KnowledgeImage struct {
	ID              int       `json:"id" db:"id"`
	KnowledgeBaseID int       `json:"knowledge_base_id" db:"knowledge_base_id"`
	ImageType       string    `json:"image_type" db:"image_type"` // "problem" หรือ "solution"
	Filename        string    `json:"filename" db:"filename"`
	DisplayOrder    int       `json:"display_order" db:"display_order"`
	UploadDate      time.Time `json:"upload_date" db:"upload_date"`
}
