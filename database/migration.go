package database

import (
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
)

// ===========================
// STRUCT & CONSTRUCTOR
// ===========================

// Migration struct สำหรับจัดการ database migration
type Migration struct {
	DB *sqlx.DB
}

// NewMigration สร้าง Migration instance ใหม่
func NewMigration(db *sqlx.DB) *Migration {
	return &Migration{DB: db}
}

// ===========================
// MIGRATION SYSTEM FUNCTIONS
// ===========================

// CreateMigrationsTable สร้างตารางเก็บประวัติ migration
func (m *Migration) CreateMigrationsTable() error {
	query := `
    IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='migrations' AND xtype='U')
    CREATE TABLE migrations (
        id INT IDENTITY(1,1) PRIMARY KEY,
        version NVARCHAR(255) NOT NULL UNIQUE,
        executed_at DATETIME2 DEFAULT GETDATE()
    )`

	_, err := m.DB.Exec(query)
	return err
}

// HasMigrationRun ตรวจสอบว่า migration นี้รันแล้วหรือยัง
func (m *Migration) HasMigrationRun(version string) bool {
	var count int
	err := m.DB.Get(&count, "SELECT COUNT(*) FROM migrations WHERE version = @p1", version)
	return err == nil && count > 0
}

// MarkMigrationAsRun บันทึกว่า migration นี้รันแล้ว
func (m *Migration) MarkMigrationAsRun(version string) error {
	_, err := m.DB.Exec("INSERT INTO migrations (version) VALUES (@p1)", version)
	return err
}

// ===========================
// HELPER FUNCTIONS
// ===========================

// TableExists ตรวจสอบว่าตารางมีอยู่หรือไม่
func (m *Migration) TableExists(tableName string) bool {
	var count int
	query := "SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME = @p1"
	err := m.DB.Get(&count, query, tableName)
	return err == nil && count > 0
}

// ColumnExists ตรวจสอบว่าคอลัมน์มีอยู่ในตารางหรือไม่
func (m *Migration) ColumnExists(tableName, columnName string) bool {
	var count int
	query := `SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
              WHERE TABLE_NAME = @p1 AND COLUMN_NAME = @p2`
	err := m.DB.Get(&count, query, tableName, columnName)
	return err == nil && count > 0
}

// AddColumn เพิ่มคอลัมน์ใหม่ในตาราง
func (m *Migration) AddColumn(tableName, columnName, columnType string) error {
	if m.ColumnExists(tableName, columnName) {
		log.Printf("✅ คอลัมน์ %s.%s มีอยู่แล้ว", tableName, columnName)
		return nil
	}

	query := fmt.Sprintf("ALTER TABLE %s ADD %s %s", tableName, columnName, columnType)
	_, err := m.DB.Exec(query)
	if err == nil {
		log.Printf("✅ เพิ่มคอลัมน์ %s.%s สำเร็จ", tableName, columnName)
	}
	return err
}

// ===========================
// MAIN MIGRATION RUNNER
// ===========================

// RunMigrations รัน migration ทั้งหมดตามลำดับ
func (m *Migration) RunMigrations() error {
	log.Println("🔄 กำลังตรวจสอบและสร้างตารางฐานข้อมูล...")

	// 1. สร้างตาราง migrations ก่อน (เพื่อเก็บประวัติ)
	if err := m.CreateMigrationsTable(); err != nil {
		return fmt.Errorf("ไม่สามารถสร้างตาราง migrations: %v", err)
	}

	// 2. กำหนดลำดับ migration ที่จะรัน
	migrations := []struct {
		version string
		fn      func() error
	}{
		{"001_create_users_table", m.createUsersTable},
		{"002_create_categories_table", m.createCategoriesTable},
		{"003_create_knowledge_base_table", m.createKnowledgeBaseTable},
		{"004_seed_initial_data", m.seedInitialData},
		{"005_add_knowledge_base_columns", m.addKnowledgeBaseColumns},
		{"006_create_knowledge_images_table", m.createKnowledgeImagesTable}, // ใหม่
		{"007_remove_old_image_columns", m.removeOldImageColumns},           // ใหม่
	}

	// 3. รัน migration แต่ละตัวตามลำดับ
	for _, migration := range migrations {
		if !m.HasMigrationRun(migration.version) {
			log.Printf("🔄 รัน migration: %s", migration.version)

			if err := migration.fn(); err != nil {
				return fmt.Errorf("migration %s ล้มเหลว: %v", migration.version, err)
			}

			if err := m.MarkMigrationAsRun(migration.version); err != nil {
				return fmt.Errorf("ไม่สามารถบันทึก migration %s: %v", migration.version, err)
			}

			log.Printf("✅ migration %s สำเร็จ", migration.version)
		} else {
			log.Printf("⏭️  ข้าม migration: %s (รันแล้ว)", migration.version)
		}
	}

	log.Println("🎉 Migration ทั้งหมดเสร็จสิ้น!")
	return nil
}

// ===========================
// TABLE CREATION FUNCTIONS
// ===========================

// createUsersTable สร้างตารางผู้ใช้
func (m *Migration) createUsersTable() error {
	if m.TableExists("users") {
		log.Println("✅ ตาราง users มีอยู่แล้ว")
		return nil
	}

	// สร้างตาราง users
	query := `
    CREATE TABLE users (
        id INT IDENTITY(1,1) PRIMARY KEY,
        username NVARCHAR(50) NOT NULL UNIQUE,
        email NVARCHAR(100) NOT NULL UNIQUE,
        password NVARCHAR(255) NOT NULL,
        role NVARCHAR(20) DEFAULT 'user',
        created_at DATETIME2 DEFAULT GETDATE(),
        updated_at DATETIME2 DEFAULT GETDATE()
    )`

	_, err := m.DB.Exec(query)
	if err != nil {
		return err
	}
	log.Println("✅ สร้างตาราง users สำเร็จ")

	// เพิ่มผู้ใช้ admin เริ่มต้น
	adminQuery := `INSERT INTO users (username, email, password, role) 
                   VALUES (@p1, @p2, @p3, @p4)`

	_, err = m.DB.Exec(adminQuery, "admin", "admin@admin.com",
		"$2a$10$GS1r1Ttsdw.drG2yd9Y63.I4gGy0DvaKW7d2e17WSOU5pUGKTKPRi", "admin")

	if err != nil {
		return fmt.Errorf("ไม่สามารถสร้างผู้ใช้ admin: %v", err)
	}
	log.Println("✅ เพิ่มผู้ใช้ admin เริ่มต้นสำเร็จ")

	return nil
}

// createCategoriesTable สร้างตารางหมวดหมู่
func (m *Migration) createCategoriesTable() error {
	if m.TableExists("categories") {
		log.Println("✅ ตาราง categories มีอยู่แล้ว")
		return nil
	}

	query := `
    CREATE TABLE categories (
        id INT IDENTITY(1,1) PRIMARY KEY,
        name NVARCHAR(100) NOT NULL,
        description NVARCHAR(500),
        created_at DATETIME2 DEFAULT GETDATE(),
        updated_at DATETIME2 DEFAULT GETDATE()
    )`

	_, err := m.DB.Exec(query)
	if err == nil {
		log.Println("✅ สร้างตาราง categories สำเร็จ")
	}
	return err
}

// createKnowledgeBaseTable สร้างตารางฐานความรู้หลัก
func (m *Migration) createKnowledgeBaseTable() error {
	if m.TableExists("knowledge_base") {
		log.Println("✅ ตาราง knowledge_base มีอยู่แล้ว")
		return nil
	}

	query := `
    CREATE TABLE knowledge_base (
        id INT IDENTITY(1,1) PRIMARY KEY,
        title NVARCHAR(200) NOT NULL,
        problem NTEXT NOT NULL,
        solution NTEXT NOT NULL,
        category_id INT NOT NULL,
        problem_image NVARCHAR(MAX),      -- จะลบในภายหลัง
        solution_image NVARCHAR(MAX),     -- จะลบในภายหลัง
        tags NVARCHAR(500),
        created_by INT NOT NULL,
        created_at DATETIME2 DEFAULT GETDATE(),
        updated_at DATETIME2 DEFAULT GETDATE(),
        FOREIGN KEY (category_id) REFERENCES categories(id),
        FOREIGN KEY (created_by) REFERENCES users(id)
    )`

	_, err := m.DB.Exec(query)
	if err == nil {
		log.Println("✅ สร้างตาราง knowledge_base สำเร็จ")
	}
	return err
}

// createKnowledgeImagesTable สร้างตารางเก็บรูปภาพ (ใหม่)
func (m *Migration) createKnowledgeImagesTable() error {
	if m.TableExists("knowledge_images") {
		log.Println("✅ ตาราง knowledge_images มีอยู่แล้ว")
		return nil
	}

	query := `
    CREATE TABLE knowledge_images (
        id INT IDENTITY(1,1) PRIMARY KEY,
        knowledge_base_id INT NOT NULL,
        image_type NVARCHAR(20) NOT NULL,     -- 'problem' หรือ 'solution'
        filename NVARCHAR(255) NOT NULL,
        display_order INT DEFAULT 0,
        upload_date DATETIME2 DEFAULT GETDATE(),
        FOREIGN KEY (knowledge_base_id) REFERENCES knowledge_base(id) ON DELETE CASCADE
    );`

	_, err := m.DB.Exec(query)
	if err == nil {
		log.Println("✅ สร้างตาราง knowledge_images และ indexes สำเร็จ")
	}
	return err
}

// ===========================
// DATA SEEDING FUNCTIONS
// ===========================

// seedInitialData เพิ่มข้อมูลเริ่มต้น
func (m *Migration) seedInitialData() error {
	// ตรวจสอบว่ามีข้อมูลแล้วหรือไม่
	var count int
	err := m.DB.Get(&count, "SELECT COUNT(*) FROM categories")
	if err != nil {
		return err
	}

	if count > 0 {
		log.Println("✅ ข้อมูลเริ่มต้นมีอยู่แล้ว")
		return nil
	}

	// ข้อมูลหมวดหมู่เริ่มต้น
	categories := []struct {
		name        string
		description string
	}{
		{"เทคโนโลยี", "ปัญหาเกี่ยวกับเทคโนโลยีและการพัฒนา"},
		{"ระบบงาน", "ปัญหาเกี่ยวกับระบบงานและกระบวนการ"},
		{"อุปกรณ์", "ปัญหาเกี่ยวกับอุปกรณ์และฮาร์ดแวร์"},
		{"เครือข่าย", "ปัญหาเกี่ยวกับเครือข่ายและการเชื่อมต่อ"},
		{"ซอฟต์แวร์", "ปัญหาเกี่ยวกับซอฟต์แวร์และแอปพลิเคชัน"},
	}

	// Insert ข้อมูลทีละรายการ
	for _, cat := range categories {
		query := "INSERT INTO categories (name, description) VALUES (@p1, @p2)"
		_, err = m.DB.Exec(query, cat.name, cat.description)
		if err != nil {
			return err
		}
	}

	log.Println("✅ เพิ่มข้อมูลเริ่มต้นสำเร็จ")
	return nil
}

// ===========================
// COLUMN MODIFICATION FUNCTIONS
// ===========================

// addKnowledgeBaseColumns เพิ่มคอลัมน์ใหม่ในตาราง knowledge_base
func (m *Migration) addKnowledgeBaseColumns() error {
	// เพิ่มคอลัมน์ priority
	if err := m.AddColumn("knowledge_base", "priority", "NVARCHAR(20) DEFAULT 'medium'"); err != nil {
		return err
	}

	// เพิ่มคอลัมน์ view_count
	if err := m.AddColumn("knowledge_base", "view_count", "INT DEFAULT 0"); err != nil {
		return err
	}

	// เพิ่มคอลัมน์ is_active
	if err := m.AddColumn("knowledge_base", "is_active", "BIT DEFAULT 1"); err != nil {
		return err
	}

	return nil
}

// removeOldImageColumns ลบคอลัมน์รูปภาพเก่า (หลังจากย้ายข้อมูลแล้ว)
func (m *Migration) removeOldImageColumns() error {
	// ลบคอลัมน์ problem_image
	if m.ColumnExists("knowledge_base", "problem_image") {
		query := "ALTER TABLE knowledge_base DROP COLUMN problem_image"
		_, err := m.DB.Exec(query)
		if err != nil {
			return err
		}
		log.Println("✅ ลบคอลัมน์ problem_image สำเร็จ")
	}

	// ลบคอลัมน์ solution_image
	if m.ColumnExists("knowledge_base", "solution_image") {
		query := "ALTER TABLE knowledge_base DROP COLUMN solution_image"
		_, err := m.DB.Exec(query)
		if err != nil {
			return err
		}
		log.Println("✅ ลบคอลัมน์ solution_image สำเร็จ")
	}

	return nil
}
