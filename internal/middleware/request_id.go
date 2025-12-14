package middleware

import (
	"context"

	"github.com/danyaljs/crypto-portfolio-api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	RequestIDHeader = "X-Request-ID"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {

		requestID := c.GetHeader(RequestIDHeader)

		if requestID == "" {
			requestID = generateUUID()
		}

		c.Header(RequestIDHeader, requestID)

		c.Set(string(logger.RequestIDKey), requestID)

		ctx := context.WithValue(c.Request.Context(), logger.RequestIDKey, requestID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func GetRequestID(c *gin.Context) string {
	if reqID, exists := c.Get(string(logger.RequestIDKey)); exists {
		return reqID.(string)
	}
	return ""
}

func generateUUID() string {
	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	return id.String()
}
