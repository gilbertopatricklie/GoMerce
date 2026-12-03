package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestTimeout(timeout time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        ctx, cancel := context.WithTimeout(
            c.Request.Context(),
            timeout,
        )
        defer cancel()

        c.Request = c.Request.WithContext(ctx)

        c.Next()

        if ctx.Err() == context.DeadlineExceeded {
            c.Abort()

            c.JSON(http.StatusGatewayTimeout, gin.H{
                "success": false,
                "message": "Request timeout",
            })
        }
    }
}