package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ResourceLoader func(*gin.Context) (map[string]any, error)

func Authorize(opa *OPAClient, action string, loadResource ResourceLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		// In real apps, extract from JWT claims
		user := map[string]any{
			"id":        c.GetString("user_id"),
			"role":      c.GetString("role"),
			"school_id": c.GetString("school_id"),
		}

		resource, err := loadResource(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid resource"})
			c.Abort()
			return
		}

		input := map[string]any{
			"user":     user,
			"action":   action,
			"resource": resource,
		}

		allowed, err := opa.Check(c, input)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "authorization service error"})
			c.Abort()
			return
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			c.Abort()
			return
		}

		c.Next()
	}
}
