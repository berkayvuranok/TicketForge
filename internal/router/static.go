package router

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// mountStatic serves the built React SPA when STATIC_DIR (or ./web/dist) exists.
// Used for Docker / single-container deployments. No-op when directory is missing.
func mountStatic(engine *gin.Engine) {
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "./web/dist"
	}

	info, err := os.Stat(staticDir)
	if err != nil || !info.IsDir() {
		return
	}

	indexFile := filepath.Join(staticDir, "index.html")
	if _, err := os.Stat(indexFile); err != nil {
		return
	}

	engine.Static("/assets", filepath.Join(staticDir, "assets"))
	engine.StaticFile("/favicon.svg", filepath.Join(staticDir, "favicon.svg"))
	engine.StaticFile("/icons.svg", filepath.Join(staticDir, "icons.svg"))

	engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if isAPIPath(path) {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "not found"})
			return
		}
		c.File(indexFile)
	})
}

func isAPIPath(path string) bool {
	return strings.HasPrefix(path, "/api") ||
		path == "/health" ||
		path == "/metrics" ||
		strings.HasPrefix(path, "/swagger")
}
