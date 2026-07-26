package itineraries

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Create/ListByCity validate before ever touching the repository, so a nil
// repo is safe here for the invalid-input paths.

func TestCreate_RejectsMissingTitleOrCity(t *testing.T) {
	svc := NewService(nil)
	ctx := context.Background()

	_, err := svc.Create(ctx, CreateItineraryInput{Title: "", City: "Austin"})
	assert.ErrorIs(t, err, ErrInvalidInput)

	_, err = svc.Create(ctx, CreateItineraryInput{Title: "Trip", City: ""})
	assert.ErrorIs(t, err, ErrInvalidInput)
}

func TestListByCity_RejectsEmptyCity(t *testing.T) {
	svc := NewService(nil)

	_, err := svc.ListByCity(context.Background(), "  ")

	assert.ErrorIs(t, err, ErrInvalidInput)
}
