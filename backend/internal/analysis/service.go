package analysis

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

type Image struct {
	Data        []byte
	ContentType string
}

type Tag struct {
	Label      string
	Confidence float64
}

type Labeler interface {
	Label(ctx context.Context, image Image) ([]Tag, error)
}

type Service struct {
	labeler  Labeler
	tagLimit int
}

func NewService(labeler Labeler, tagLimit int) (*Service, error) {
	if labeler == nil {
		return nil, errors.New("labeler is required")
	}
	if tagLimit <= 0 {
		return nil, errors.New("tag limit must be positive")
	}

	return &Service{labeler: labeler, tagLimit: tagLimit}, nil
}

func (s *Service) Analyze(ctx context.Context, image Image) ([]Tag, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tags, err := s.labeler.Label(ctx, image)
	if err != nil {
		return nil, fmt.Errorf("label image: %w", err)
	}
	if len(tags) == 0 {
		return []Tag{}, nil
	}

	ranked := slices.Clone(tags)
	slices.SortStableFunc(ranked, func(a, b Tag) int {
		return cmp.Compare(b.Confidence, a.Confidence)
	})

	return ranked[:min(len(ranked), s.tagLimit)], nil
}
