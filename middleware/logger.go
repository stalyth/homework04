package middleware

import (
	"fmt"
	"io"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger records the method, path, status and duration of each request.
func Logger(output io.Writer) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method := c.Request.Method
		path := c.Request.URL.Path

		c.Next()

		fmt.Fprintf(output, "[%s] %s %d %v\n", method, path, c.Writer.Status(), time.Since(start))
	}
}
