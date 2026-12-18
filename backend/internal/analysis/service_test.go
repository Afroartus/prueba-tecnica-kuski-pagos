package analysis

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
)

type labelFunc func(context.Context, Image) ([]Tag, error)

func (f labelFunc) Label(ctx context.Context, image Image) ([]Tag, error) {
	return f(ctx, image)
}

func TestNewServiceRejectsInvalidConfiguration(t *testing.T) {
	if _, err := NewService(nil, 1); err == nil {
		t.Error("expected an error for a missing labeler")
	}

	labeler := labelFunc(func(context.Context, Image) ([]Tag, error) {
		return []Tag{}, nil
	})
	for _, limit := range []int{0, -1} {
		if _, err := NewService(labeler, limit); err == nil {
			t.Errorf("expected an error for tag limit %d", limit)
		}
	}
}

func TestAnalyzeRanksBeforeLimiting(t *testing.T) {
	park := Tag{Label: "park", Confidence: 0.8}
	tree := Tag{Label: "tree", Confidence: 0.8}
	dog := Tag{Label: "dog", Confidence: 0.98}
	tests := []struct {
		name  string
		tags  []Tag
		limit int
		want  []Tag
	}{
		{
			name:  "tie at cutoff preserves provider order",
			tags:  []Tag{tree, park, dog},
			limit: 2,
			want:  []Tag{dog, tree},
		},
		{
			name:  "fewer tags than limit",
			tags:  []Tag{tree, dog},
			limit: 5,
			want:  []Tag{dog, tree},
		},
		{
			name:  "no matches returns a non-nil empty slice",
			tags:  nil,
			limit: 1,
			want:  []Tag{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := slices.Clone(tt.tags)
			labeler := labelFunc(func(context.Context, Image) ([]Tag, error) {
				return tt.tags, nil
			})
			service, err := NewService(labeler, tt.limit)
			if err != nil {
				t.Fatal(err)
			}

			got, err := service.Analyze(t.Context(), Image{})
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
			if !slices.Equal(tt.tags, original) {
				t.Error("provider tags were modified")
			}
		})
	}
}

func TestAnalyzeForwardsInputAndPreservesProviderError(t *testing.T) {
	image := Image{Data: []byte("sample"), ContentType: "image/png"}
	providerErr := errors.New("provider unavailable")
	labeler := labelFunc(func(ctx context.Context, got Image) ([]Tag, error) {
		if ctx != t.Context() {
			t.Error("request context was not forwarded")
		}
		if got.ContentType != image.ContentType || !bytes.Equal(got.Data, image.Data) {
			t.Error("unexpected image")
		}
		return nil, providerErr
	})
	service, err := NewService(labeler, 1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Analyze(t.Context(), image)
	if !errors.Is(err, providerErr) {
		t.Errorf("got %v, want provider error", err)
	}
}

func TestAnalyzeSkipsProviderAfterCancellation(t *testing.T) {
	labeler := labelFunc(func(context.Context, Image) ([]Tag, error) {
		t.Fatal("provider called for a cancelled request")
		return nil, nil
	})
	service, err := NewService(labeler, 1)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = service.Analyze(ctx, Image{})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
