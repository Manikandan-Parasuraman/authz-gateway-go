package main

import (
	"os"

	"github.com/gin-gonic/gin"

	"project/internal/handlers"
	"project/internal/middleware"
)

func main() {
	r := gin.Default()

	opaURL := os.Getenv("OPA_URL")
	if opaURL == "" {
		opaURL = "http://localhost:8181"
	}

	opa := middleware.NewOPAClient(opaURL)

	// Fake auth injection for demo
	r.Use(func(c *gin.Context) {
		// Normally: parse JWT and set claims
		c.Set("user_id", "u1")
		c.Set("role", "teacher")
		c.Set("school_id", "s1")
		c.Next()
	})

	// Resource loader example
	loadCourseResource := func(c *gin.Context) (map[string]any, error) {
		courseID := c.Param("course_id")

		// In real app: fetch course from DB
		return map[string]any{
			"course_id": courseID,
			"school_id": "s1",
		}, nil
	}

	r.GET(
		"/courses/:course_id",
		middleware.Authorize(opa, "course.read", loadCourseResource),
		handlers.GetCourse,
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
