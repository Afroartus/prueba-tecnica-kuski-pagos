package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
	"github.com/gin-gonic/gin"
)

type tagResponse struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
}

func NewRouter(service *analysis.Service, limits UploadLimits) *gin.Engine {
	router := gin.New()
	router.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		writeError(c, errors.New("unexpected panic"))
	}))
	router.POST("/api/analyze", analyzeImage(service, limits))
	return router
}

func analyzeImage(service *analysis.Service, limits UploadLimits) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
		img, err := limits.readImage(c.Writer, c.Request)
		if err != nil {
			writeError(c, err)
			return
		}

		tags, err := service.Analyze(ctx, img)
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
		if err != nil {
			writeError(c, err)
			return
		}

		result := make([]tagResponse, len(tags))
		for i, tag := range tags {
			result[i] = tagResponse{Label: tag.Label, Confidence: tag.Confidence}
		}
		c.JSON(http.StatusOK, gin.H{"tags": result})
	}
}

func writeError(c *gin.Context, err error) {
	status, code := classifyError(err)
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code}})
}

func classifyError(err error) (int, string) {
	switch {
	case errors.Is(err, errInvalidImage):
		return http.StatusBadRequest, "invalid_image"
	case errors.Is(err, errImageTooLarge):
		return http.StatusRequestEntityTooLarge, "image_too_large"
	case errors.Is(err, errUnsupportedMediaType):
		return http.StatusUnsupportedMediaType, "unsupported_media_type"
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout, "provider_timeout"
	case errors.Is(err, analysis.ErrProviderUnavailable):
		return http.StatusServiceUnavailable, "provider_unavailable"
	case errors.Is(err, analysis.ErrProvider):
		return http.StatusBadGateway, "provider_error"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}
