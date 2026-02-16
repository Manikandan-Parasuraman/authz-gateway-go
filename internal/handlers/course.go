package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCourse(c *gin.Context) {
	courseID := c.Param("course_id")

	// In real app: fetch from DB
	c.JSON(http.StatusOK, gin.H{
		"course_id": courseID,
		"title":     "Math Grade 5",
	})
}
