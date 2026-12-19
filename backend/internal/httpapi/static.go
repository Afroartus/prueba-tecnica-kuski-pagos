package httpapi

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func registerStaticRoutes(router *gin.Engine, files http.FileSystem) {
	methods := []string{http.MethodGet, http.MethodHead}
	router.StaticFileFS("/ia.svg", "ia.svg", files)
	router.StaticFileFS("/example.jpg", "example.jpg", files)
	router.Match(methods, "/", func(c *gin.Context) {
		serveAsset(c, files, "index.html")
	})
	router.Match(methods, "/analyze", func(c *gin.Context) {
		serveAsset(c, files, "analyze.html")
	})
	router.Match(methods, "/_app/*path", func(c *gin.Context) {
		serveAsset(c, files, "_app/"+strings.TrimPrefix(c.Param("path"), "/"))
	})
}

func serveAsset(c *gin.Context, files http.FileSystem, name string) {
	if !fs.ValidPath(name) {
		c.Status(http.StatusNotFound)
		return
	}
	file, err := files.Open(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		c.Status(http.StatusNotFound)
		return
	}
	http.ServeContent(c.Writer, c.Request, name, info.ModTime(), file)
}
