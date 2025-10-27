package controllers

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Sing254463/knowledge-backend/config"
	"github.com/Sing254463/knowledge-backend/models"
	"github.com/Sing254463/knowledge-backend/utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// KnowledgeController โครงสร้างสำหรับจัดการ Knowledge Base
// ประกอบด้วยการตั้งค่าและตัวตรวจสอบข้อมูล
type KnowledgeController struct {
	Config *config.Config
	// Config การตั้งค่าระบบ (ฐานข้อมูล, JWT, เซิร์ฟเวอร์)
	Validator *validator.Validate
	// Validator ตัวตรวจสอบความถูกต้องของข้อมูล
}

// NewKnowledgeController สร้าง KnowledgeController ใหม่
func NewKnowledgeController(cfg *config.Config) *KnowledgeController {
	// เป็นการ คืนค่า pointer ของ KnowledgeController ที่มีการตั้งค่าและตัวตรวจสอบข้อมูลที่กำหนดไว้
	return &KnowledgeController{
		Config:    cfg,
		Validator: validator.New(),
	}
}

// knowledge create

// CreateKnowledge สร้าง Knowledge Base ใหม่พร้อมอัปโหลดไฟล์รูปภาพ
// @Summary สร้าง Knowledge Base ใหม่
// @Description สร้างความรู้ใหม่พร้อมอัปโหลดรูปภาพปัญหาและรูปภาพวิธีแก้ไข
// @Tags Knowledge
// @Accept multipart/form-data
// @Produce json
// @Security ApiKeyAuth
// @Param title formData string true "ชื่อปัญหา" example("ปัญหาระบบล่ม")
// @Param problem formData string true "รายละเอียดปัญหา" example("ระบบล่มเมื่อมีผู้ใช้เยอะ")
// @Param solution formData string true "วิธีแก้ไขปัญหา" example("เพิ่ม RAM และ optimize database")
// @Param category_id formData int true "รหัสหมวดหมู่" example(1)
// @Param priority formData string true "ระดับความสำคัญ" Enums(low, medium, high, urgent) example("high")
// @Param tags formData string false "แท็ก (คั่นด้วยจุลภาค)" example("server,database,performance")
// @Param problem_images formData []file false "รูปภาพปัญหา (สูงสุด 5 ไฟล์, แต่ละไฟล์ไม่เกิน 5MB)"
// @Param solution_images formData []file false "รูปภาพวิธีแก้ไข (สูงสุด 5 ไฟล์, แต่ละไฟล์ไม่เกิน 5MB)"
// @Success 201 {object} utils.Response{data=object{knowledge_id=int}} "สร้าง Knowledge สำเร็จ"
// @Failure 400 {object} utils.Response "ข้อมูลไม่ถูกต้อง"
// @Failure 401 {object} utils.Response "ไม่ได้รับอนุญาต"
// @Failure 500 {object} utils.Response "เกิดข้อผิดพลาดในระบบ"
// @Router /knowledge [post]
func (kc *KnowledgeController) CreateKnowledge(c *fiber.Ctx) error {
	// CreateKnowledge สร้าง Knowledge Base ใหม่พร้อมอัปโหลดไฟล์รูปภาพ
	// ฟังก์ชันหลักสำหรับการสร้างความรู้ใหม่ในระบบ รวมถึงการอัปโหลดรูปภาพปัญหาและวิธีแก้ไข
	// รองรับการอัปโหลดไฟล์หลายไฟล์พร้อมกัน (สูงสุด 5 ไฟล์ต่อประเภท)
	// ใช้ Database Transaction เพื่อความปลอดภัยของข้อมูล
	// ===== ส่วนที่ 1: การดึงข้อมูลผู้ใช้และรับข้อมูลจากฟอร์ม =====

	// ดึง user ID จาก JWT token
	userID := c.Locals("user_id").(int)

	// สร้าง struct สำหรับเก็บข้อมูลจาก form
	var createReq models.KnowledgeCreateRequest

	// รับข้อมูลจาก multipart form-data และ parse เข้า struct
	createReq.Title = c.FormValue("title")
	createReq.Problem = c.FormValue("problem")
	createReq.Solution = c.FormValue("solution")
	createReq.Priority = c.FormValue("priority")

	// Handle Tags (เป็น *string)
	tagsValue := c.FormValue("tags")
	if tagsValue != "" {
		createReq.Tags = &tagsValue // สร้าง pointer
	} else {
		createReq.Tags = nil // หรือไม่ต้องกำหนดเลย (default เป็น nil)
	}

	// แปลง category_id จาก string เป็น int
	categoryIDStr := c.FormValue("category_id")
	if categoryIDStr == "" {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "category_id จำเป็นต้องมี", nil)
	}

	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "category_id ไม่ถูกต้อง", err)
	}
	createReq.CategoryID = categoryID

	// ===== ส่วนที่ 2: การตรวจสอบความถูกต้องของข้อมูลด้วย Validator =====

	// ใช้ validator ตรวจสอบข้อมูลแทนการตรวจแบบ manual
	if err := kc.Validator.Struct(&createReq); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "ข้อมูลไม่ถูกต้อง", err)
	}

	// ===== ส่วนที่ 3: การเริ่มต้น Database Transaction =====

	tx, err := kc.Config.Database.DB.Beginx()
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to start transaction", err)
	}
	defer tx.Rollback()

	// ===== ส่วนที่ 4: การบันทึกข้อมูลหลักลงฐานข้อมูล =====

	var knowledgeID int
	query := `INSERT INTO knowledge_base 
    (title, problem, solution, category_id, tags, priority, is_active, created_by, created_at, updated_at)
    OUTPUT INSERTED.id
    VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, GETDATE(), GETDATE())`

	// ใช้ข้อมูลจาก struct แทนตัวแปรแยก
	err = tx.Get(&knowledgeID, query,
		createReq.Title,      // @p1
		createReq.Problem,    // @p2
		createReq.Solution,   // @p3
		createReq.CategoryID, // @p4
		&createReq.Tags,      // @p5 (เป็น string ธรรมดา ไม่ใช่ pointer)
		createReq.Priority,   // @p6
		true,                 // @p7 - is_active
		userID,               // @p8 - created_by
	)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create knowledge", err)
	}

	// ===== ส่วนที่ 5: การสร้างโฟลเดอร์สำหรับเก็บไฟล์ =====

	// กำหนด path หลักสำหรับเก็บไฟล์ทั้งหมด
	baseUploadPath := "D:/knowledge_images"
	// สร้าง path สำหรับเก็บรูปปัญหาและรูปวิธีแก้ไข แยกโฟลเดอร์
	problemImagePath := filepath.Join(baseUploadPath, "problem_image")   // D:/knowledge_images/problem_image
	solutionImagePath := filepath.Join(baseUploadPath, "solution_image") // D:/knowledge_images/solution_image

	// สร้างโฟลเดอร์หากยังไม่มี (เรียกใช้ helper function)
	if err := kc.createDirectoryIfNotExists(problemImagePath); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "ไม่สามารถสร้างโฟลเดอร์ problem_image ได้", err)
	}
	if err := kc.createDirectoryIfNotExists(solutionImagePath); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "ไม่สามารถสร้างโฟลเดอร์ solution_image ได้", err)
	}

	// ===== ส่วนที่ 6: การรับและบันทึกไฟล์รูปภาพ =====

	// ดึง multipart form จาก request
	// form.File จะเป็น map[string][]*multipart.FileHeader
	form, err := c.MultipartForm()
	if err == nil { // ถ้าไม่มี error = มีไฟล์ส่งมา

		// ===== ส่วนที่ 6.1: อัปโหลดรูปภาพปัญหา =====

		// ตรวจสอบว่ามีไฟล์ในช่อง "problem_images" หรือไม่
		if problemFiles := form.File["problem_images"]; problemFiles != nil {
			// วนลูปผ่านไฟล์ทั้งหมดที่ส่งมา
			for i, file := range problemFiles {
				// จำกัดจำนวนไฟล์สูงสุด 5 ไฟล์
				if i >= 5 {
					break // หยุดการประมวลผลหากเกิน 5 ไฟล์
				}

				// ตรวจสอบความถูกต้องของไฟล์ (ขนาด, ประเภท)
				if err := kc.validateImageFile(file); err != nil {
					// หากไฟล์ไม่ถูกต้อง จะ rollback transaction และส่ง error
					return utils.ErrorResponse(c, fiber.StatusBadRequest, fmt.Sprintf("ไฟล์ %s ไม่ถูกต้อง: %v", file.Filename, err), err)
				}

				// สร้างชื่อไฟล์ใหม่ที่ไม่ซ้ำกัน (timestamp + UUID)
				newFilename, err := kc.generateUniqueFilename(file.Filename, "problem")
				if err != nil {
					return utils.ErrorResponse(c, fiber.StatusInternalServerError, "ไม่สามารถสร้างชื่อไฟล์ได้", err)
				}

				// สร้าง path แบบเต็มสำหรับบันทึกไฟล์
				fullPath := filepath.Join(problemImagePath, newFilename)
				// บันทึกไฟล์จาก memory ลงในระบบไฟล์
				if err := c.SaveFile(file, fullPath); err != nil {
					return utils.ErrorResponse(c, fiber.StatusInternalServerError, "ไม่สามารถบันทึกไฟล์ปัญหาได้", err)
				}

				// บันทึกข้อมูลไฟล์ลงในตาราง knowledge_images
				imageQuery := `INSERT INTO knowledge_images 
                (knowledge_base_id, image_type, filename, display_order, upload_date)
                VALUES (@p1, @p2, @p3, @p4, GETDATE())`

				// Execute query บันทึกข้อมูลไฟล์
				_, err = tx.Exec(imageQuery,
					knowledgeID, // @p1 - ID ของ knowledge ที่เพิ่งสร้าง
					"problem",   // @p2 - ประเภทของรูปภาพ (problem/solution)
					newFilename, // @p3 - ชื่อไฟล์ใหม่
					i,           // @p4 - ลำดับการแสดงผล (0, 1, 2, ...)
				)
				if err != nil {
					// หากบันทึกฐานข้อมูลไม่ได้ ให้ลบไฟล์ที่เพิ่งบันทึกออก
					os.Remove(fullPath)
					return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to save problem image info", err)
				}

				// แสดงข้อความยืนยันการบันทึกไฟล์สำเร็จ
				fmt.Printf("✅ บันทึกไฟล์ปัญหา: %s -> %s\n", file.Filename, newFilename)
			}
		}

		// ===== ส่วนที่ 6.2: อัปโหลดรูปภาพวิธีแก้ไข =====
		// (ขั้นตอนเหมือนกับรูปปัญหา แต่เก็บใน solution_image folder)

		if solutionFiles := form.File["solution_images"]; solutionFiles != nil {
			for i, file := range solutionFiles {
				// จำกัดจำนวนไฟล์สูงสุด 5 ไฟล์
				if i >= 5 {
					break
				}

				// ตรวจสอบความถูกต้องของไฟล์
				if err := kc.validateImageFile(file); err != nil {
					return utils.ErrorResponse(c, fiber.StatusBadRequest, fmt.Sprintf("ไฟล์ %s ไม่ถูกต้อง: %v", file.Filename, err), err)
				}

				// สร้างชื่อไฟล์ใหม่ที่ไม่ซ้ำกัน
				newFilename, err := kc.generateUniqueFilename(file.Filename, "solution")
				if err != nil {
					return utils.ErrorResponse(c, fiber.StatusInternalServerError, "ไม่สามารถสร้างชื่อไฟล์ได้", err)
				}

				// บันทึกไฟล์ลงในโฟลเดอร์ solution_image
				fullPath := filepath.Join(solutionImagePath, newFilename)
				if err := c.SaveFile(file, fullPath); err != nil {
					return utils.ErrorResponse(c, fiber.StatusInternalServerError, "ไม่สามารถบันทึกไฟล์วิธีแก้ไขได้", err)
				}

				// บันทึกข้อมูลไฟล์ลงฐานข้อมูล
				imageQuery := `INSERT INTO knowledge_images 
                (knowledge_base_id, image_type, filename, display_order, upload_date)
                VALUES (@p1, @p2, @p3, @p4, GETDATE())`

				_, err = tx.Exec(imageQuery,
					knowledgeID, // @p1 - ID ของ knowledge
					"solution",  // @p2 - ประเภทรูปภาพ (solution)
					newFilename, // @p3 - ชื่อไฟล์ใหม่
					i,           // @p4 - ลำดับการแสดงผล
				)
				if err != nil {
					// หากเกิดข้อผิดพลาด ลบไฟล์ที่เพิ่งบันทึก
					os.Remove(fullPath)
					return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to save solution image info", err)
				}

				fmt.Printf("✅ บันทึกไฟล์วิธีแก้ไข: %s -> %s\n", file.Filename, newFilename)
			}
		}
	}

	// ===== ส่วนที่ 7: การ Commit Transaction =====

	// บันทึกการเปลี่ยนแปลงทั้งหมดลงฐานข้อมูล
	// หากขั้นตอนไหนข้างต้นมีปัญหา จะไม่ถึงบรรทัดนี้
	if err = tx.Commit(); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to commit transaction", err)
	}

	// ส่ง response สำเร็จพร้อม knowledge ID ที่เพิ่งสร้าง
	return utils.CreatedResponse(c, "Knowledge created successfully", fiber.Map{
		"knowledge_id": knowledgeID,
	})
}

// createDirectoryIfNotExists ฟังก์ชันช่วยสำหรับสร้างโฟลเดอร์หากยังไม่มี
// รับพารามิเตอร์เป็น path ของโฟลเดอร์ที่ต้องการสร้าง
func (kc *KnowledgeController) createDirectoryIfNotExists(dirPath string) error {
	// ตรวจสอบว่าโฟลเดอร์มีอยู่หรือไม่
	// os.Stat() จะคืนค่า error หากไฟล์/โฟลเดอร์ไม่มีอยู่
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		// หากโฟลเดอร์ไม่มี ให้สร้างโฟลเดอร์ใหม่
		// os.MkdirAll() จะสร้างโฟลเดอร์ทั้งหมดใน path รวมถึง parent directories
		// 0755 คือ permission (rwxr-xr-x: owner ทุกสิทธิ์, group และ others อ่านและ execute ได้)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			// หากสร้างไม่ได้ ส่ง error message กลับ
			return fmt.Errorf("ไม่สามารถสร้างโฟลเดอร์ %s: %v", dirPath, err)
		}
		// แสดงข้อความยืนยันการสร้างโฟลเดอร์สำเร็จ
		fmt.Printf("✅ สร้างโฟลเดอร์ %s สำเร็จ\n", dirPath)
	}
	// หากโฟลเดอร์มีอยู่แล้ว หรือสร้างสำเร็จ จะคืนค่า nil (ไม่มี error)
	return nil
}

// validateImageFile ฟังก์ชันสำหรับตรวจสอบความถูกต้องของไฟล์รูปภาพ
// รับพารามิเตอร์เป็น pointer ของ multipart.FileHeader ที่มาจาก form upload
func (kc *KnowledgeController) validateImageFile(file *multipart.FileHeader) error {
	// ===== การตรวจสอบขนาดไฟล์ =====

	// ตรวจสอบขนาดไฟล์ไม่เกิน 5MB (5 * 1024 * 1024 bytes)
	if file.Size > 5*1024*1024 {
		// คำนวณขนาดไฟล์เป็น MB สำหรับแสดงใน error message
		fileSizeMB := float64(file.Size) / (1024 * 1024)
		return fmt.Errorf("ขนาดไฟล์ใหญ่เกินไป (%.2f MB) จำกัดที่ 5MB", fileSizeMB)
	}

	// ===== การตรวจสอบประเภทไฟล์ =====

	// กำหนดนามสกุลไฟล์ที่อนุญาต
	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}

	// ดึงนามสกุลไฟล์จากชื่อไฟล์และแปลงเป็นตัวพิมพ์เล็ก
	// filepath.Ext() จะคืนค่านามสกุลไฟล์รวมจุด เช่น ".jpg"
	ext := strings.ToLower(filepath.Ext(file.Filename))

	// วนลูปตรวจสอบว่านามสกุลไฟล์ตรงกับรายการที่อนุญาตหรือไม่
	for _, allowedExt := range allowedExts {
		if ext == allowedExt {
			// หากพบนามสกุลที่ตรงกัน ไฟล์ผ่านการตรวจสอบ
			return nil
		}
	}

	// หากไม่พบนามสกุลที่ตรงกัน ส่ง error message
	return fmt.Errorf("ประเภทไฟล์ไม่ถูกต้อง (%s) อนุญาตเฉพาะ: %v", ext, allowedExts)
}

// generateUniqueFilename ฟังก์ชันสำหรับสร้างชื่อไฟล์ใหม่ที่ไม่ซ้ำกัน
// รับพารามิเตอร์ originalFilename (ชื่อไฟล์เดิม) และ imageType (ประเภทรูป: "problem" หรือ "solution")
func (kc *KnowledgeController) generateUniqueFilename(originalFilename, imageType string) (string, error) {
	// ดึงนามสกุลไฟล์จากชื่อไฟล์เดิม เช่น ".jpg", ".png"
	ext := filepath.Ext(originalFilename)

	// สร้าง UUID ใหม่เพื่อความไม่ซ้ำกัน
	// uuid.New() จะสร้าง random UUID เช่น "550e8400-e29b-41d4-a716-446655440000"
	id := uuid.New()

	// สร้าง timestamp ในรูปแบบ YYYYMMDD_HHMMSS
	// "20060102_150405" เป็น reference time ของ Go (Mon Jan 2 15:04:05 MST 2006)
	timestamp := time.Now().Format("20060102_150405")

	// สร้างชื่อไฟล์ใหม่ในรูปแบบ: {imageType}_{timestamp}_{uuid8chars}{extension}
	// ตัวอย่าง: "problem_20241026_143022_550e8400.jpg"
	// id.String()[:8] หมายถึงเอาแค่ 8 ตัวแรกของ UUID
	newFilename := fmt.Sprintf("%s_%s_%s%s", imageType, timestamp, id.String()[:8], ext)

	// คืนค่าชื่อไฟล์ใหม่และ nil error
	return newFilename, nil
}

// GETALL knowledge bases
// GetAllKnowledge ดึงข้อมูล Knowledge Base ทั้งหมด
// @Summary ดึงรายการ Knowledge Base ทั้งหมด
// @Description ดึงข้อมูล Knowledge Base ทั้งหมดที่ active พร้อมข้อมูลพื้นฐาน (ไม่รวมรูปภาพ)
// @Tags Knowledge
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.Response{data=[]models.KnowledgeBase} "ดึงข้อมูลสำเร็จ"
// @Failure 401 {object} utils.Response "ไม่ได้รับอนุญาต"
// @Failure 500 {object} utils.Response "เกิดข้อผิดพลาดในระบบ"
// @Router /knowledge [get]
func (kc *KnowledgeController) GetAllKnowledge(c *fiber.Ctx) error {
	// ดึงข้อมูล Knowledge Base ทั้งหมดจากฐานข้อมูล
	knowledges := []models.KnowledgeBase{}
	query := `SELECT id, title, problem, solution, category_id, tags, priority, is_active, created_by, created_at, updated_at
	FROM knowledge_base
	WHERE is_active = 1
	ORDER BY created_at DESC`
	err := kc.Config.Database.DB.Select(&knowledges, query)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, "ไม่สามารถดึงข้อมูล Knowledge Base ได้", err)
	}
	return utils.SuccessResponse(c, "ดึงข้อมูล Knowledge Base สำเร็จ", knowledges)
}

// GET knowledge by ID
// GetKnowledgeByID ดึงข้อมูล Knowledge Base ตาม ID
// @Summary ดึงข้อมูล Knowledge Base ตาม ID
// @Description ดึงข้อมูล Knowledge Base รายการเดียวตาม ID พร้อมรูปภาพปัญหาและวิธีแก้ไข
// @Tags Knowledge
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "ID ของ Knowledge Base" example(1) minimum(1)
// @Success 200 {object} utils.Response{data=models.KnowledgeBase} "ดึงข้อมูลสำเร็จ"
// @Failure 400 {object} utils.Response "ID ไม่ถูกต้อง"
// @Failure 401 {object} utils.Response "ไม่ได้รับอนุญาต"
// @Failure 404 {object} utils.Response "ไม่พบ Knowledge Base ที่ระบุ"
// @Failure 500 {object} utils.Response "เกิดข้อผิดพลาดในระบบ"
// @Router /knowledge/{id} [get]
func (kc *KnowledgeController) GetKnowledgeByID(c *fiber.Ctx) error {
	// ดึงพารามิเตอร์ ID จาก URL
	knowledgeIDStr := c.Params("id")
	// แปลง ID จาก string เป็น int
	knowledgeID, err := strconv.Atoi(knowledgeIDStr)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "ID ไม่ถูกต้อง", err)
	}

	// ===== ดึงข้อมูล Knowledge Base หลัก =====
	var knowledge models.KnowledgeBase
	query := `SELECT id, title, problem, solution, category_id, tags, priority, view_count, is_active, created_by, created_at, updated_at
    FROM knowledge_base
    WHERE id = @p1 AND is_active = 1`

	err = kc.Config.Database.DB.Get(&knowledge, query, knowledgeID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "ไม่พบ Knowledge Base ที่ระบุ", err)
	}

	// ===== ดึงรูปภาพปัญหา =====
	queryImagesProblem := `SELECT id, knowledge_base_id, image_type, filename, display_order, upload_date
    FROM knowledge_images
    WHERE knowledge_base_id = @p1 AND image_type = 'problem'
    ORDER BY display_order ASC`

	// ประกาศตัวแปรเก็บผลลัพธ์รูปภาพปัญหา ตาม models.KnowledgeImage
	var imagesProblem []models.KnowledgeImage
	err = kc.Config.Database.DB.Select(&imagesProblem, queryImagesProblem, knowledgeID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "มีปัญหาในการดึงรูปภาพปัญหา imagesProblem", err)
	}
	// ตรวจสอบว่าผลลัพธ์เป็น nil หรือไม่
	if imagesProblem == nil {
		// ถ้าเป็น nil ให้กำหนดเป็น slice ว่างแทน
		imagesProblem = []models.KnowledgeImage{}
	}
	// นำตัวแปล imagesProblem ไปเก็บในฟิลด์ KnowledgeBase.ProblemImages ที่เป็น รูปแบบของ models.KnowledgeImage
	knowledge.ProblemImages = imagesProblem

	// ===== ดึงรูปภาพวิธีแก้ไข =====
	queryImagesSolution := `SELECT id, knowledge_base_id, image_type, filename, display_order, upload_date
    FROM knowledge_images
    WHERE knowledge_base_id = @p1 AND image_type = 'solution'
    ORDER BY display_order ASC`
	// ประกาศตัวแปรเก็บผลลัพธ์รูปภาพวิธีแก้ไข ตาม models.KnowledgeImage
	var imagesSolution []models.KnowledgeImage
	err = kc.Config.Database.DB.Select(&imagesSolution, queryImagesSolution, knowledgeID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "มีปัญหาในการดึงรูปภาพวิธีแก้ไข imagesSolution", err)
	}
	// ตรวจสอบว่าผลลัพธ์เป็น nil หรือไม่
	if imagesSolution == nil {
		// ถ้าเป็น nil ให้กำหนดเป็น slice ว่างแทน
		imagesSolution = []models.KnowledgeImage{}
	}
	// นำตัวแปล imagesSolution ไปเก็บในฟิลด์ KnowledgeBase.SolutionImages ที่เป็น รูปแบบของ models.KnowledgeImage
	knowledge.SolutionImages = imagesSolution
	// ส่ง response สำเร็จพร้อมข้อมูล Knowledge Base
	return utils.SuccessResponse(c, "ดึงข้อมูล Knowledge Base สำเร็จ", knowledge)
}
