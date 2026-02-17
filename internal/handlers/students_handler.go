package handlers

import (
	"fmt"
	"sno-webapp/internal/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// func (h *HandlerManager) Health(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) }

func (h *HandlerManager) CreateStudent(c *gin.Context) {
	var student models.Student

	if err := c.BindJSON(&student); err != nil {
		c.JSON(400, gin.H{"error": "bad json"})
		return
	}

	student.SetStartBalance()

	// fmt.Println(student)

	_, err := h.studentsService.CreateStudent(c, student)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"tg_id": student.TGID})
}

func (h *HandlerManager) GetStudentByTgID(c *gin.Context) {
	tg_id, _ := strconv.ParseInt(c.Param("tg_id"), 10, 64)
	fmt.Println(tg_id)

	student, err := h.studentsService.GetStudentByTGID(c, tg_id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, student)
}

func (h *HandlerManager) ListStudents(c *gin.Context) {
	var list []models.Student

	list, err := h.studentsService.GetAllStudents(c)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, list)
}

func (h *HandlerManager) UpdateStudent(c *gin.Context) {
	// tg_id, _ := strconv.ParseInt(c.Param("tg_id"), 10, 64)

	var student models.Student // Получаем данные студента из тела запроса
	if err := c.BindJSON(&student); err != nil {
		c.JSON(400, gin.H{"error": "bad json"})
		return
	}

	// Обновляем данные студента в БД
	if err := h.studentsService.UpdateStudent(c, student); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"ok": true})
}

func (h *HandlerManager) DeleteStudent(c *gin.Context) {
	tg_id, _ := strconv.ParseInt(c.Param("tg_id"), 10, 64)

	if err := h.studentsService.DeleteStudent(c, tg_id); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
	}
	c.Status(204)
}

func (h *HandlerManager) Leaderboard(c *gin.Context) {
	list, err := h.studentsService.GetLeaderBoard(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, list)
}
