package imagga

import (
	"encoding/json"
	"strings"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
)

type tagResponse struct {
	Status struct {
		Type string `json:"type"`
	} `json:"status"`
	Result struct {
		Tags []struct {
			Names      map[string]string `json:"tag"`
			Confidence *float64          `json:"confidence"`
		} `json:"tags"`
	} `json:"result"`
}

func decodeTags(body []byte, language string) ([]analysis.Tag, error) {
	var response tagResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, analysis.ErrProvider
	}
	if response.Status.Type != "success" || response.Result.Tags == nil {
		return nil, analysis.ErrProvider
	}

	tags := make([]analysis.Tag, 0, len(response.Result.Tags))
	for _, item := range response.Result.Tags {
		label := strings.TrimSpace(item.Names[language])
		if label == "" {
			label = strings.TrimSpace(item.Names["en"])
		}
		score := item.Confidence
		if label == "" || score == nil || *score < 0 || *score > 100 {
			return nil, analysis.ErrProvider
		}

		tags = append(tags, analysis.Tag{Label: label, Confidence: *score / 100})
	}
	return tags, nil
}
