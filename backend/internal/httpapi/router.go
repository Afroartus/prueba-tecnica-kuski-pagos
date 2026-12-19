package httpapi

import (
	"errors"
	"net/http"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
	"github.com/gin-gonic/gin"
)

func NewRouter(service *analysis.Service, limits UploadLimits, files http.FileSystem) *gin.Engine {
	router := gin.New()
	router.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		writeError(c, errors.New("unexpected panic"))
	}))
	router.POST("/api/analyze", analyzeImage(service, limits))
	if files != nil {
		registerStaticRoutes(router, files)
	}
	return router
}
