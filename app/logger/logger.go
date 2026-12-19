package logger

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/gin-gonic/gin"
	"log/slog"
	"os"
	"time"
)

func Init() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
}

// Never record headers, URLs, GraphQL documents, variables or response bodies.
func Requests(c *gin.Context) {
	start := time.Now()
	var b [16]byte
	_, _ = rand.Read(b[:])
	id := hex.EncodeToString(b[:])
	c.Header("X-Request-ID", id)
	c.Next()
	status := c.Writer.Status()
	level := slog.LevelInfo
	if status >= 500 {
		level = slog.LevelError
	} else if status >= 400 {
		level = slog.LevelWarn
	}
	slog.Log(c.Request.Context(), level, "http_request", "request_id", id, "method", c.Request.Method, "route", c.FullPath(), "status", status, "duration_ms", time.Since(start).Milliseconds())
}
